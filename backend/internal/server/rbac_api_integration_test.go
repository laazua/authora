package server

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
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
