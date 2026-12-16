package server

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/handler"
	"github.com/authora/backend/internal/infrastructure/security"
	"github.com/authora/backend/internal/repository"
	"github.com/authora/backend/internal/service"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func openDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	sqlDB, _ := db.DB()
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.Exec("TRUNCATE TABLE role_permissions, user_role_assignments, permissions, roles, resources, actions, applications, user_session_tokens, user_sessions, audit_events, users CASCADE").Error; err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return db
}

func TestRBAC_E2E(t *testing.T) {
	db := openDB(t)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	rbacRepo := repository.NewRBACRepository(db)
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 16 * 1024, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	now := time.Now().UTC()
	hash, _ := hasher.Hash("secret123")
	admin := domain.User{Username: "admin", DisplayName: "Admin", PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	plain := domain.User{Username: "plain", DisplayName: "Plain", PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := userRepo.Create(context.Background(), &admin); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	if err := userRepo.Create(context.Background(), &plain); err != nil {
		t.Fatalf("create plain: %v", err)
	}

	// seed rbac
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
	r := NewRouter(Dependencies{DB: db, Redis: nil, AuthHandler: handler.NewAuthHandler(authSvc), AuthN: authSvc.AuthenticateAccessToken, UserRepo: userRepo, RBACHandler: handler.NewRBACHandler(rbacRepo, rbacSvc, auditRepo), Authorizer: rbacSvc.Authorize})

	// login admin
	w := doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin", "password": "secret123"}, "")
	var login struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &login)
	if w.Code != 200 || login.Data.AccessToken == "" {
		t.Fatalf("admin login failed: %d %s", w.Code, w.Body.String())
	}

	// admin can create app
	w = doJSON(r, http.MethodPost, "/api/v1/applications", map[string]string{"code": "demo", "name": "Demo"}, login.Data.AccessToken)
	if w.Code != 200 {
		t.Fatalf("create app: %d %s", w.Code, w.Body.String())
	}
	var appResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &appResp)

	// check allow for admin
	w = doJSON(r, http.MethodPost, "/api/v1/authz/check", map[string]string{"app_code": "authora", "resource_code": "rbac", "action_code": "manage"}, login.Data.AccessToken)
	if w.Code != 200 {
		t.Fatalf("check: %d %s", w.Code, w.Body.String())
	}
	var chk struct {
		Data struct {
			Allowed bool `json:"allowed"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &chk)
	if !chk.Data.Allowed {
		t.Fatalf("expected allow")
	}

	// plain user denied
	w = doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "plain", "password": "secret123"}, "")
	var plainLogin struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &plainLogin)
	w = doJSON(r, http.MethodPost, "/api/v1/applications", map[string]string{"code": "x", "name": "X"}, plainLogin.Data.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 got %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodPost, "/api/v1/authz/check", map[string]string{"app_code": "authora", "resource_code": "rbac", "action_code": "manage"}, plainLogin.Data.AccessToken)
	_ = json.Unmarshal(w.Body.Bytes(), &chk)
	if chk.Data.Allowed {
		t.Fatalf("expected deny")
	}
}

func TestRBAC_ManagementE2E(t *testing.T) {
	db := openDB(t)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	rbacRepo := repository.NewRBACRepository(db)
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 16 * 1024, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	now := time.Now().UTC()
	hash, _ := hasher.Hash("secret123")
	admin := domain.User{Username: "admin2", DisplayName: "Admin2", PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := userRepo.Create(context.Background(), &admin); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	// seed admin permission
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
	r := NewRouter(Dependencies{DB: db, Redis: nil, AuthHandler: handler.NewAuthHandler(authSvc), AuthN: authSvc.AuthenticateAccessToken, UserRepo: userRepo, RBACHandler: handler.NewRBACHandler(rbacRepo, rbacSvc, auditRepo), Authorizer: rbacSvc.Authorize})

	login := func(user, pass string) string {
		w := doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": user, "password": pass}, "")
		var resp struct {
			Data struct {
				AccessToken string `json:"access_token"`
			} `json:"data"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if w.Code != 200 || resp.Data.AccessToken == "" {
			t.Fatalf("login failed: %d %s", w.Code, w.Body.String())
		}
		return resp.Data.AccessToken
	}
	token := login("admin2", "secret123")

	// create app/resource/action/role/permission
	w := doJSON(r, http.MethodPost, "/api/v1/applications", map[string]string{"code": "demo", "name": "Demo"}, token)
	if w.Code != 200 {
		t.Fatalf("create app: %d %s", w.Code, w.Body.String())
	}
	var appResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &appResp)
	appID := appResp.Data.ID

	w = doJSON(r, http.MethodPost, "/api/v1/applications/"+appID+"/resources", map[string]string{"code": "doc", "name": "Doc"}, token)
	if w.Code != 200 {
		t.Fatalf("create res: %d %s", w.Code, w.Body.String())
	}
	var resResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resResp)
	resID := resResp.Data.ID

	w = doJSON(r, http.MethodPost, "/api/v1/actions", map[string]string{"code": "read", "name": "Read"}, token)
	if w.Code != 200 {
		t.Fatalf("create action: %d %s", w.Code, w.Body.String())
	}
	var actResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &actResp)
	actID := actResp.Data.ID

	w = doJSON(r, http.MethodPost, "/api/v1/applications/"+appID+"/permissions", map[string]string{"resource_id": resID, "action_id": actID}, token)
	if w.Code != 200 {
		t.Fatalf("create perm: %d %s", w.Code, w.Body.String())
	}
	var permResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &permResp)
	permID := permResp.Data.ID

	w = doJSON(r, http.MethodPost, "/api/v1/applications/"+appID+"/roles", map[string]string{"code": "viewer", "name": "Viewer"}, token)
	if w.Code != 200 {
		t.Fatalf("create role: %d %s", w.Code, w.Body.String())
	}
	var roleResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &roleResp)
	roleID := roleResp.Data.ID

	// list/get
	w = doJSON(r, http.MethodGet, "/api/v1/applications?limit=10&offset=0", nil, token)
	if w.Code != 200 {
		t.Fatalf("list apps: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodGet, "/api/v1/applications/"+appID, nil, token)
	if w.Code != 200 {
		t.Fatalf("get app: %d %s", w.Code, w.Body.String())
	}

	// update
	w = doJSON(r, http.MethodPatch, "/api/v1/applications/"+appID, map[string]string{"name": "Demo2"}, token)
	if w.Code != 200 {
		t.Fatalf("update app: %d %s", w.Code, w.Body.String())
	}

	// disable/enable idempotent
	w = doJSON(r, http.MethodPost, "/api/v1/applications/"+appID+"/disable", nil, token)
	if w.Code != 200 {
		t.Fatalf("disable app: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodPost, "/api/v1/applications/"+appID+"/disable", nil, token)
	if w.Code != 200 {
		t.Fatalf("disable app idempotent: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodPost, "/api/v1/applications/"+appID+"/enable", nil, token)
	if w.Code != 200 {
		t.Fatalf("enable app: %d %s", w.Code, w.Body.String())
	}

	// bind + idempotent bind
	w = doJSON(r, http.MethodPost, "/api/v1/roles/"+roleID+"/permissions", map[string]string{"permission_id": permID}, token)
	if w.Code != 200 {
		t.Fatalf("bind: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodPost, "/api/v1/roles/"+roleID+"/permissions", map[string]string{"permission_id": permID}, token)
	if w.Code != 200 {
		t.Fatalf("bind idempotent: %d %s", w.Code, w.Body.String())
	}

	// list bindings
	w = doJSON(r, http.MethodGet, "/api/v1/roles/"+roleID+"/permissions", nil, token)
	if w.Code != 200 {
		t.Fatalf("list bindings: %d %s", w.Code, w.Body.String())
	}

	// bound permission delete conflict
	w = doJSON(r, http.MethodDelete, "/api/v1/permissions/"+permID, nil, token)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 got %d %s", w.Code, w.Body.String())
	}

	// revoke binding (idempotent 204)
	w = doJSON(r, http.MethodDelete, "/api/v1/roles/"+roleID+"/permissions/"+permID, nil, token)
	if w.Code != http.StatusNoContent {
		t.Fatalf("revoke bind: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodDelete, "/api/v1/roles/"+roleID+"/permissions/"+permID, nil, token)
	if w.Code != http.StatusNoContent {
		t.Fatalf("revoke bind idempotent: %d %s", w.Code, w.Body.String())
	}

	// delete unbound permission
	w = doJSON(r, http.MethodDelete, "/api/v1/permissions/"+permID, nil, token)
	if w.Code != 200 {
		t.Fatalf("delete perm: %d %s", w.Code, w.Body.String())
	}

	// assign + revoke idempotent
	w = doJSON(r, http.MethodPost, "/api/v1/users/"+admin.ID+"/roles", map[string]string{"role_id": roleID}, token)
	if w.Code != 200 {
		t.Fatalf("assign: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodDelete, "/api/v1/users/"+admin.ID+"/roles/"+roleID, nil, token)
	if w.Code != http.StatusNoContent {
		t.Fatalf("revoke assign: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodDelete, "/api/v1/users/"+admin.ID+"/roles/"+roleID, nil, token)
	if w.Code != http.StatusNoContent {
		t.Fatalf("revoke assign idempotent: %d %s", w.Code, w.Body.String())
	}

	// not found
	w = doJSON(r, http.MethodGet, "/api/v1/applications/00000000-0000-0000-0000-000000000000", nil, token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 got %d %s", w.Code, w.Body.String())
	}

	// audit records for revoke/disable/delete exist
	var count int64
	if err := db.Model(&domain.AuditEvent{}).Where("action IN ?", []string{"application.disable", "permission.delete", "role_permission.revoke", "user_role.revoke"}).Count(&count).Error; err != nil {
		t.Fatalf("count audit: %v", err)
	}
	if count < 4 {
		t.Fatalf("expected audit records >=4 got %d", count)
	}
}

func TestRBAC_MyPermissionsE2E(t *testing.T) {
	db := openDB(t)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	rbacRepo := repository.NewRBACRepository(db)
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 16 * 1024, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	now := time.Now().UTC()
	hash, _ := hasher.Hash("secret123")
	admin := domain.User{Username: "admin3", DisplayName: "Admin3", PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := userRepo.Create(context.Background(), &admin); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	// seed app and grant
	app := &domain.Application{Code: "demo2", Name: "Demo2", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateApplication(context.Background(), app)
	res := &domain.Resource{ApplicationID: app.ID, Code: "doc", Name: "Doc", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateResource(context.Background(), res)
	act := &domain.Action{Code: "read", Name: "Read", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateAction(context.Background(), act)
	perm := &domain.Permission{ApplicationID: app.ID, ResourceID: res.ID, ActionID: act.ID, CreatedAt: now}
	_ = rbacRepo.CreatePermission(context.Background(), perm)
	role := &domain.Role{ApplicationID: app.ID, Code: "viewer", Name: "Viewer", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateRole(context.Background(), role)
	_ = rbacRepo.BindRolePermission(context.Background(), &domain.RolePermission{RoleID: role.ID, PermissionID: perm.ID, ApplicationID: app.ID, CreatedAt: now})
	_ = rbacRepo.AssignUserRole(context.Background(), &domain.UserRoleAssignment{UserID: admin.ID, RoleID: role.ID, CreatedAt: now})

	authSvc := service.NewAuthService(userRepo, sessionRepo, hasher, auditRepo, security.GenerateOpaqueToken, security.HashToken, service.DefaultAuthConfig())
	rbacSvc := service.NewRBACService(rbacRepo)
	r := NewRouter(Dependencies{DB: db, Redis: nil, AuthHandler: handler.NewAuthHandler(authSvc), AuthN: authSvc.AuthenticateAccessToken, UserRepo: userRepo, RBACHandler: handler.NewRBACHandler(rbacRepo, rbacSvc, auditRepo), Authorizer: rbacSvc.Authorize})

	login := doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin3", "password": "secret123"}, "")
	var resp struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(login.Body.Bytes(), &resp)
	token := resp.Data.AccessToken

	// 401
	w := doJSON(r, http.MethodGet, "/api/v1/authz/me/permissions?app_code=demo2", nil, "")
	if w.Code != 401 {
		t.Fatalf("expected 401 got %d %s", w.Code, w.Body.String())
	}
	// 400 missing app_code
	w = doJSON(r, http.MethodGet, "/api/v1/authz/me/permissions", nil, token)
	if w.Code != 400 {
		t.Fatalf("expected 400 got %d %s", w.Code, w.Body.String())
	}
	// populated
	w = doJSON(r, http.MethodGet, "/api/v1/authz/me/permissions?app_code=demo2", nil, token)
	if w.Code != 200 {
		t.Fatalf("expected 200 got %d %s", w.Code, w.Body.String())
	}
	var ok struct {
		Data struct {
			Permissions []domain.PermissionCode `json:"permissions"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &ok)
	if len(ok.Data.Permissions) != 1 || ok.Data.Permissions[0].ResourceCode != "doc" {
		t.Fatalf("unexpected: %s", w.Body.String())
	}
	// unknown app -> empty 200
	w = doJSON(r, http.MethodGet, "/api/v1/authz/me/permissions?app_code=nope", nil, token)
	if w.Code != 200 {
		t.Fatalf("expected 200 got %d %s", w.Code, w.Body.String())
	}
	_ = json.Unmarshal(w.Body.Bytes(), &ok)
	if len(ok.Data.Permissions) != 0 {
		t.Fatalf("expected empty: %s", w.Body.String())
	}
}

func TestUserManagement_E2E(t *testing.T) {
	db := openDB(t)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	rbacRepo := repository.NewRBACRepository(db)
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 16 * 1024, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	now := time.Now().UTC()
	hash, _ := hasher.Hash("secret123")
	admin := domain.User{Username: "admin4", DisplayName: "Admin4", PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	target := domain.User{Username: "target", DisplayName: "Target", PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := userRepo.Create(context.Background(), &admin); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	if err := userRepo.Create(context.Background(), &target); err != nil {
		t.Fatalf("create target: %v", err)
	}

	app := &domain.Application{Code: "authora", Name: "Authora", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateApplication(context.Background(), app)
	res := &domain.Resource{ApplicationID: app.ID, Code: "user", Name: "User", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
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
	userSvc := service.NewUserService(userRepo, sessionRepo, auditRepo, hasher)
	r := NewRouter(Dependencies{DB: db, Redis: nil, AuthHandler: handler.NewAuthHandler(authSvc), AuthN: authSvc.AuthenticateAccessToken, UserRepo: userRepo, RBACHandler: handler.NewRBACHandler(rbacRepo, rbacSvc, auditRepo), UserHandler: handler.NewUserHandler(userSvc), Authorizer: rbacSvc.Authorize})

	// login admin and target
	w := doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin4", "password": "secret123"}, "")
	var loginResp struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &loginResp)
	adminToken := loginResp.Data.AccessToken
	w = doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "target", "password": "secret123"}, "")
	_ = json.Unmarshal(w.Body.Bytes(), &loginResp)
	targetToken := loginResp.Data.AccessToken

	// 401
	w = doJSON(r, http.MethodGet, "/api/v1/users", nil, "")
	if w.Code != 401 {
		t.Fatalf("expected 401 got %d", w.Code)
	}
	// 403
	w = doJSON(r, http.MethodGet, "/api/v1/users", nil, targetToken)
	if w.Code != 403 {
		t.Fatalf("expected 403 got %d %s", w.Code, w.Body.String())
	}

	// list/get
	w = doJSON(r, http.MethodGet, "/api/v1/users?limit=10&offset=0", nil, adminToken)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "admin4") {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "password_hash") {
		t.Fatalf("password hash leaked")
	}
	w = doJSON(r, http.MethodGet, "/api/v1/users/"+target.ID, nil, adminToken)
	if w.Code != 200 {
		t.Fatalf("get: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodGet, "/api/v1/users/00000000-0000-0000-0000-000000000000", nil, adminToken)
	if w.Code != 404 {
		t.Fatalf("expected 404 got %d", w.Code)
	}

	// self disable 409
	w = doJSON(r, http.MethodPost, "/api/v1/users/"+admin.ID+"/disable", nil, adminToken)
	if w.Code != 409 {
		t.Fatalf("expected 409 got %d %s", w.Code, w.Body.String())
	}

	// disable target
	w = doJSON(r, http.MethodPost, "/api/v1/users/"+target.ID+"/disable", nil, adminToken)
	if w.Code != 200 {
		t.Fatalf("disable: %d %s", w.Code, w.Body.String())
	}
	// idempotent
	w = doJSON(r, http.MethodPost, "/api/v1/users/"+target.ID+"/disable", nil, adminToken)
	if w.Code != 200 {
		t.Fatalf("disable idempotent: %d %s", w.Code, w.Body.String())
	}

	// target token should no longer work (session revoked)
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, targetToken)
	if w.Code != 401 {
		t.Fatalf("expected 401 after disable got %d %s", w.Code, w.Body.String())
	}

	// enable
	w = doJSON(r, http.MethodPost, "/api/v1/users/"+target.ID+"/enable", nil, adminToken)
	if w.Code != 200 {
		t.Fatalf("enable: %d %s", w.Code, w.Body.String())
	}
	// re-login target (previous session was revoked on disable)
	w = doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "target", "password": "secret123"}, "")
	if w.Code != 200 {
		t.Fatalf("target relogin: %d %s", w.Code, w.Body.String())
	}
	_ = json.Unmarshal(w.Body.Bytes(), &loginResp)
	targetToken = loginResp.Data.AccessToken

	// create user
	w = doJSON(r, http.MethodPost, "/api/v1/users", map[string]string{"username": "alice", "display_name": "Alice", "password": "password123"}, "")
	if w.Code != 401 {
		t.Fatalf("expected 401 got %d", w.Code)
	}
	w = doJSON(r, http.MethodPost, "/api/v1/users", map[string]string{"username": "alice", "display_name": "Alice", "password": "password123"}, targetToken)
	if w.Code != 403 {
		t.Fatalf("expected 403 got %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodPost, "/api/v1/users", map[string]string{"username": "alice", "display_name": "Alice", "password": "short"}, adminToken)
	if w.Code != 400 {
		t.Fatalf("expected 400 got %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodPost, "/api/v1/users", map[string]string{"username": "alice", "display_name": "Alice", "password": "password123"}, adminToken)
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "password_hash") {
		t.Fatalf("password hash leaked on create")
	}
	w = doJSON(r, http.MethodPost, "/api/v1/users", map[string]string{"username": "alice", "display_name": "Alice2", "password": "password123"}, adminToken)
	if w.Code != 409 {
		t.Fatalf("expected 409 got %d %s", w.Code, w.Body.String())
	}

	// reset password
	w = doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "alice", "password": "password123"}, "")
	_ = json.Unmarshal(w.Body.Bytes(), &loginResp)
	aliceToken := loginResp.Data.AccessToken
	w = doJSON(r, http.MethodPost, "/api/v1/users/"+target.ID+"/reset-password", map[string]string{"password": "newpass123"}, targetToken)
	if w.Code != 403 {
		t.Fatalf("expected 403 got %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodPost, "/api/v1/users/00000000-0000-0000-0000-000000000000/reset-password", map[string]string{"password": "newpass123"}, adminToken)
	if w.Code != 404 {
		t.Fatalf("expected 404 got %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodPost, "/api/v1/users/"+target.ID+"/reset-password", map[string]string{"password": "short"}, adminToken)
	if w.Code != 400 {
		t.Fatalf("expected 400 got %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodPost, "/api/v1/users/"+target.ID+"/reset-password", map[string]string{"password": "newpass123"}, adminToken)
	if w.Code != 200 {
		t.Fatalf("reset: %d %s", w.Code, w.Body.String())
	}
	// alice old token still valid (reset other user)
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, aliceToken)
	if w.Code != 200 {
		t.Fatalf("alice token should still work: %d %s", w.Code, w.Body.String())
	}
	// self reset revokes own session
	w = doJSON(r, http.MethodPost, "/api/v1/users/"+admin.ID+"/reset-password", map[string]string{"password": "newadmin123"}, adminToken)
	if w.Code != 200 {
		t.Fatalf("self reset: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, adminToken)
	if w.Code != 401 {
		t.Fatalf("expected 401 after self reset got %d %s", w.Code, w.Body.String())
	}

	// audit records
	var count int64
	db.Model(&domain.AuditEvent{}).Where("action IN ?", []string{"user.disable", "user.enable"}).Count(&count)
	if count < 2 {
		t.Fatalf("expected audit records >=2 got %d", count)
	}
	var resetCount int64
	db.Model(&domain.AuditEvent{}).Where("action = ?", "user.password_reset").Count(&resetCount)
	if resetCount < 2 {
		t.Fatalf("expected password reset audits >=2 got %d", resetCount)
	}
	var createCount int64
	db.Model(&domain.AuditEvent{}).Where("action = ?", "user.create").Count(&createCount)
	if createCount < 1 {
		t.Fatalf("expected create audit >=1 got %d", createCount)
	}
}

func TestAuditEvents_E2E(t *testing.T) {
	db := openDB(t)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	rbacRepo := repository.NewRBACRepository(db)
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 16 * 1024, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	now := time.Now().UTC()
	hash, _ := hasher.Hash("secret123")
	admin := domain.User{Username: "admin-audit", DisplayName: "Admin", PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	plain := domain.User{Username: "plain", DisplayName: "Plain", PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = userRepo.Create(context.Background(), &admin)
	_ = userRepo.Create(context.Background(), &plain)

	app := &domain.Application{Code: "authora", Name: "Authora", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateApplication(context.Background(), app)
	res := &domain.Resource{ApplicationID: app.ID, Code: "audit", Name: "Audit", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateResource(context.Background(), res)
	act := &domain.Action{Code: "read", Name: "Read", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateAction(context.Background(), act)
	perm := &domain.Permission{ApplicationID: app.ID, ResourceID: res.ID, ActionID: act.ID, CreatedAt: now}
	_ = rbacRepo.CreatePermission(context.Background(), perm)
	role := &domain.Role{ApplicationID: app.ID, Code: "admin", Name: "Admin", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	_ = rbacRepo.CreateRole(context.Background(), role)
	_ = rbacRepo.BindRolePermission(context.Background(), &domain.RolePermission{RoleID: role.ID, PermissionID: perm.ID, ApplicationID: app.ID, CreatedAt: now})
	_ = rbacRepo.AssignUserRole(context.Background(), &domain.UserRoleAssignment{UserID: admin.ID, RoleID: role.ID, CreatedAt: now})

	authSvc := service.NewAuthService(userRepo, sessionRepo, hasher, auditRepo, security.GenerateOpaqueToken, security.HashToken, service.DefaultAuthConfig())
	rbacSvc := service.NewRBACService(rbacRepo)
	r := NewRouter(Dependencies{DB: db, Redis: nil, AuthHandler: handler.NewAuthHandler(authSvc), AuthN: authSvc.AuthenticateAccessToken, UserRepo: userRepo, RBACHandler: handler.NewRBACHandler(rbacRepo, rbacSvc, auditRepo), AuditHandler: handler.NewAuditHandler(auditRepo), Authorizer: rbacSvc.Authorize})

	// generate some audit events by logging in
	w := doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin-audit", "password": "secret123"}, "")
	var loginResp struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &loginResp)
	adminToken := loginResp.Data.AccessToken
	w = doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "plain", "password": "secret123"}, "")
	_ = json.Unmarshal(w.Body.Bytes(), &loginResp)
	plainToken := loginResp.Data.AccessToken

	w = doJSON(r, http.MethodGet, "/api/v1/audit-events", nil, "")
	if w.Code != 401 {
		t.Fatalf("expected 401 got %d", w.Code)
	}
	w = doJSON(r, http.MethodGet, "/api/v1/audit-events", nil, plainToken)
	if w.Code != 403 {
		t.Fatalf("expected 403 got %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodGet, "/api/v1/audit-events?limit=10&offset=0", nil, adminToken)
	if w.Code != 200 {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "login") {
		t.Fatalf("expected login event in %s", w.Body.String())
	}
	w = doJSON(r, http.MethodGet, "/api/v1/audit-events?action=login&outcome=success&limit=10", nil, adminToken)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "login") {
		t.Fatalf("filtered: %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "refresh_token") || strings.Contains(w.Body.String(), "password_hash") {
		t.Fatalf("secret leaked: %s", w.Body.String())
	}
}
