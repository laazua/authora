package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/handler"
	"github.com/authora/backend/internal/infrastructure/security"
	"github.com/authora/backend/internal/repository"
	"github.com/authora/backend/internal/service"
)

func TestAppCredentials_E2E(t *testing.T) {
	db := openDB(t)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	rbacRepo := repository.NewRBACRepository(db)
	credRepo := repository.NewAppCredentialRepository(db)
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 16 * 1024, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	now := time.Now().UTC()
	hash, _ := hasher.Hash("secret123")
	admin := domain.User{Username: "admin-cred", DisplayName: "Admin", PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	plain := domain.User{Username: "plain-cred", DisplayName: "Plain", PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = userRepo.Create(context.Background(), &admin)
	_ = userRepo.Create(context.Background(), &plain)

	app := &domain.Application{Code: "authora", Name: "Authora", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateApplication(context.Background(), app)
	res := &domain.Resource{ApplicationID: app.ID, Code: "rbac", Name: "RBAC", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateResource(context.Background(), res)
	act := &domain.Action{Code: "manage", Name: "Manage", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateAction(context.Background(), act)
	perm := &domain.Permission{ApplicationID: app.ID, ResourceID: res.ID, ActionID: act.ID, CreatedAt: now}
	_ = rbacRepo.CreatePermission(context.Background(), perm)
	role := &domain.Role{ApplicationID: app.ID, Code: "admin", Name: "Admin", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateRole(context.Background(), role)
	_ = rbacRepo.BindRolePermission(context.Background(), &domain.RolePermission{RoleID: role.ID, PermissionID: perm.ID, ApplicationID: app.ID, CreatedAt: now})
	_ = rbacRepo.AssignUserRole(context.Background(), &domain.UserRoleAssignment{UserID: admin.ID, RoleID: role.ID, CreatedAt: now})

	authSvc := service.NewAuthService(userRepo, sessionRepo, hasher, auditRepo, security.GenerateOpaqueToken, security.HashToken, service.DefaultAuthConfig())
	rbacSvc := service.NewRBACService(rbacRepo)
	credSvc := service.NewAppCredentialService(credRepo, rbacRepo, hasher, auditRepo, security.GenerateOpaqueToken)
	r := NewRouter(Dependencies{DB: db, Redis: nil, AuthHandler: handler.NewAuthHandler(authSvc), AuthN: authSvc.AuthenticateAccessToken, UserRepo: userRepo, RBACHandler: handler.NewRBACHandler(rbacRepo, rbacSvc, auditRepo), AppCredentialHandler: handler.NewAppCredentialHandler(credSvc), Authorizer: rbacSvc.Authorize})

	login := func(u, p string) string {
		w := doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": u, "password": p}, "")
		var resp struct {
			Data struct {
				AccessToken string `json:"access_token"`
			} `json:"data"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		return resp.Data.AccessToken
	}
	adminToken := login("admin-cred", "secret123")
	plainToken := login("plain-cred", "secret123")

	// forbidden
	w := doJSON(r, http.MethodGet, "/api/v1/applications/"+app.ID+"/credentials", nil, plainToken)
	if w.Code != 403 {
		t.Fatalf("expected 403 got %d %s", w.Code, w.Body.String())
	}

	// create (one-time secret)
	w = doJSON(r, http.MethodPost, "/api/v1/applications/"+app.ID+"/credentials", map[string]any{"name": "CI Key", "description": "for ci"}, adminToken)
	if w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var createResp struct {
		Data struct {
			Credential struct {
				ID       string `json:"id"`
				ClientID string `json:"client_id"`
			} `json:"credential"`
			ClientSecret string `json:"client_secret"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &createResp)
	if createResp.Data.ClientSecret == "" || createResp.Data.Credential.ClientID == "" {
		t.Fatalf("missing secret: %s", w.Body.String())
	}

	// list (no secret)
	w = doJSON(r, http.MethodGet, "/api/v1/applications/"+app.ID+"/credentials", nil, adminToken)
	if w.Code != 200 {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), createResp.Data.ClientSecret) {
		t.Fatalf("secret leaked in list: %s", w.Body.String())
	}

	// rotate invalidates old secret by changing hash (verified via service behavior) and returns new secret
	w = doJSON(r, http.MethodPost, "/api/v1/applications/"+app.ID+"/credentials/"+createResp.Data.Credential.ID+"/rotate", nil, adminToken)
	if w.Code != 200 {
		t.Fatalf("rotate: %d %s", w.Code, w.Body.String())
	}
	var rotResp struct {
		Data struct {
			ClientSecret string `json:"client_secret"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &rotResp)
	if rotResp.Data.ClientSecret == "" || rotResp.Data.ClientSecret == createResp.Data.ClientSecret {
		t.Fatalf("expected new secret: %s", w.Body.String())
	}
}

func doBasicJSON(r http.Handler, method, path, clientID, secret string, body any) *httptest.ResponseRecorder {
	var req *http.Request
	if body != nil {
		b, _ := json.Marshal(body)
		req = httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	req.SetBasicAuth(clientID, secret)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestTokenIntrospection_E2E(t *testing.T) {
	db := openDB(t)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	rbacRepo := repository.NewRBACRepository(db)
	credRepo := repository.NewAppCredentialRepository(db)
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 16 * 1024, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	now := time.Now().UTC()
	h, _ := hasher.Hash("secret123")
	admin := domain.User{Username: "admin-intro", DisplayName: "Admin", PasswordHash: h, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	plain := domain.User{Username: "plain-intro", DisplayName: "Plain", PasswordHash: h, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = userRepo.Create(context.Background(), &admin)
	_ = userRepo.Create(context.Background(), &plain)

	app := &domain.Application{Code: "authora", Name: "Authora", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateApplication(context.Background(), app)
	res := &domain.Resource{ApplicationID: app.ID, Code: "rbac", Name: "RBAC", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateResource(context.Background(), res)
	act := &domain.Action{Code: "manage", Name: "Manage", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateAction(context.Background(), act)
	perm := &domain.Permission{ApplicationID: app.ID, ResourceID: res.ID, ActionID: act.ID, CreatedAt: now}
	_ = rbacRepo.CreatePermission(context.Background(), perm)
	role := &domain.Role{ApplicationID: app.ID, Code: "admin", Name: "Admin", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateRole(context.Background(), role)
	_ = rbacRepo.BindRolePermission(context.Background(), &domain.RolePermission{RoleID: role.ID, PermissionID: perm.ID, ApplicationID: app.ID, CreatedAt: now})
	_ = rbacRepo.AssignUserRole(context.Background(), &domain.UserRoleAssignment{UserID: admin.ID, RoleID: role.ID, CreatedAt: now})

	authSvc := service.NewAuthService(userRepo, sessionRepo, hasher, auditRepo, security.GenerateOpaqueToken, security.HashToken, service.DefaultAuthConfig())
	rbacSvc := service.NewRBACService(rbacRepo)
	credSvc := service.NewAppCredentialService(credRepo, rbacRepo, hasher, auditRepo, security.GenerateOpaqueToken)
	r := NewRouter(Dependencies{DB: db, Redis: nil, AuthHandler: handler.NewAuthHandler(authSvc), AuthN: authSvc.AuthenticateAccessToken, UserRepo: userRepo, RBACHandler: handler.NewRBACHandler(rbacRepo, rbacSvc, auditRepo), AppCredentialHandler: handler.NewAppCredentialHandler(credSvc), IntrospectionHandler: handler.NewIntrospectionHandler(credSvc, authSvc), Authorizer: rbacSvc.Authorize})

	login := func(u, p string) string {
		w := doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": u, "password": p}, "")
		var resp struct {
			Data struct {
				AccessToken string `json:"access_token"`
			} `json:"data"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		return resp.Data.AccessToken
	}
	adminToken := login("admin-intro", "secret123")
	userToken := login("plain-intro", "secret123")

	w := doJSON(r, http.MethodPost, "/api/v1/applications/"+app.ID+"/credentials", map[string]any{"name": "Intro Key"}, adminToken)
	var createResp struct {
		Data struct {
			Credential struct {
				ClientID string `json:"client_id"`
			} `json:"credential"`
			ClientSecret string `json:"client_secret"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &createResp)
	cid := createResp.Data.Credential.ClientID
	csecret := createResp.Data.ClientSecret

	// active token
	w = doBasicJSON(r, http.MethodPost, "/api/v1/auth/introspect", cid, csecret, map[string]string{"token": userToken})
	if w.Code != 200 {
		t.Fatalf("introspect active: %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"active":true`) || !strings.Contains(w.Body.String(), "plain-intro") {
		t.Fatalf("unexpected active response: %s", w.Body.String())
	}

	// inactive token
	w = doBasicJSON(r, http.MethodPost, "/api/v1/auth/introspect", cid, csecret, map[string]string{"token": "bad-token"})
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"active":false`) {
		t.Fatalf("expected inactive: %d %s", w.Code, w.Body.String())
	}

	// bad credential
	w = doBasicJSON(r, http.MethodPost, "/api/v1/auth/introspect", cid, "wrong", map[string]string{"token": userToken})
	if w.Code != 401 {
		t.Fatalf("expected 401 got %d %s", w.Code, w.Body.String())
	}

	// bad request
	w = doBasicJSON(r, http.MethodPost, "/api/v1/auth/introspect", cid, csecret, map[string]string{})
	if w.Code != 400 {
		t.Fatalf("expected 400 got %d %s", w.Code, w.Body.String())
	}
}
