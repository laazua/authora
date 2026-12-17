package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/handler"
	"github.com/authora/backend/internal/service"
	"github.com/gin-gonic/gin"
)

var errUnauthorized = errors.New("unauthorized")

type fakeAuthService struct{}

func (fakeAuthService) Login(context.Context, string, string) (*service.TokenPair, error) {
	return nil, nil
}
func (fakeAuthService) Refresh(context.Context, string) (*service.TokenPair, error) { return nil, nil }
func (fakeAuthService) Logout(context.Context, domain.Subject) error                { return nil }
func (fakeAuthService) ChangePassword(context.Context, domain.Subject, string, string) error {
	return nil
}
func (fakeAuthService) ListMySessions(context.Context, domain.Subject) ([]service.SessionView, error) {
	return nil, nil
}
func (fakeAuthService) RevokeMySession(context.Context, domain.Subject, string) error { return nil }
func (fakeAuthService) RevokeOtherSessions(context.Context, domain.Subject) (int64, error) {
	return 0, nil
}

type fakeUserLookup struct{}

func (fakeUserLookup) FindByID(context.Context, string) (*domain.User, error) {
	return &domain.User{ID: "u1", Username: "alice", DisplayName: "Alice", Status: domain.UserStatusActive}, nil
}

type fakeAuditQuery struct{}

func (fakeAuditQuery) List(context.Context, domain.AuditEventFilter) ([]domain.AuditEventRecord, error) {
	return []domain.AuditEventRecord{}, nil
}
func (fakeAuditQuery) Count(context.Context, domain.AuditEventFilter) (int64, error) { return 0, nil }

func TestRouter_ProtectedRoutes_AuthzWiring(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authN := func(_ context.Context, token string) (*domain.Subject, error) {
		if token == "good" {
			return &domain.Subject{UserID: "u1", Username: "alice"}, nil
		}
		return nil, errUnauthorized
	}
	authorizer := func(_ context.Context, subject domain.Subject, appCode, resourceCode, actionCode string) (bool, error) {
		return subject.UserID == "u1" && appCode == "authora" && resourceCode == "audit" && actionCode == "read", nil
	}

	r := NewRouter(Dependencies{
		AuthHandler:  handler.NewAuthHandler(fakeAuthService{}),
		AuthN:        authN,
		UserRepo:     fakeUserLookup{},
		AuditHandler: handler.NewAuditHandler(fakeAuditQuery{}),
		Authorizer:   authorizer,
	})

	// 401: missing token
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/audit-events", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d body=%s", w.Code, w.Body.String())
	}

	// 403: authenticated but no permission
	authN2 := func(_ context.Context, token string) (*domain.Subject, error) {
		if token == "good" {
			return &domain.Subject{UserID: "u2", Username: "bob"}, nil
		}
		return nil, errUnauthorized
	}
	r2 := NewRouter(Dependencies{
		AuthHandler:  handler.NewAuthHandler(fakeAuthService{}),
		AuthN:        authN2,
		UserRepo:     fakeUserLookup{},
		AuditHandler: handler.NewAuditHandler(fakeAuditQuery{}),
		Authorizer:   authorizer,
	})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/audit-events", nil)
	req.Header.Set("Authorization", "Bearer good")
	r2.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", w.Code, w.Body.String())
	}

	// 200: authenticated and authorized
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/audit-events", nil)
	req.Header.Set("Authorization", "Bearer good")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Meta struct {
			Total int64 `json:"total"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
}

type fakeRBACRepo struct{}

func (fakeRBACRepo) CreateApplication(context.Context, *domain.Application) error { return nil }
func (fakeRBACRepo) FindApplicationByID(context.Context, string) (*domain.Application, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) ListApplications(context.Context, domain.ListOptions) ([]domain.Application, error) {
	return []domain.Application{}, nil
}
func (fakeRBACRepo) CountApplications(context.Context, domain.ListOptions) (int64, error) {
	return 0, nil
}
func (fakeRBACRepo) UpdateApplicationName(context.Context, string, string, time.Time) (*domain.Application, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) SetApplicationStatus(context.Context, string, domain.AppStatus, time.Time) (*domain.Application, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) CreateResource(context.Context, *domain.Resource) error { return nil }
func (fakeRBACRepo) FindResourceByID(context.Context, string) (*domain.Resource, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) ListResources(context.Context, string, domain.ListOptions) ([]domain.Resource, error) {
	return nil, nil
}
func (fakeRBACRepo) CountResources(context.Context, string, domain.ListOptions) (int64, error) {
	return 0, nil
}
func (fakeRBACRepo) UpdateResourceName(context.Context, string, string, time.Time) (*domain.Resource, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) SetResourceStatus(context.Context, string, domain.ResourceStatus, time.Time) (*domain.Resource, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) CreateAction(context.Context, *domain.Action) error { return nil }
func (fakeRBACRepo) FindActionByID(context.Context, string) (*domain.Action, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) ListActions(context.Context, domain.ListOptions) ([]domain.Action, error) {
	return []domain.Action{}, nil
}
func (fakeRBACRepo) CountActions(context.Context, domain.ListOptions) (int64, error) { return 0, nil }
func (fakeRBACRepo) UpdateActionName(context.Context, string, string, time.Time) (*domain.Action, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) SetActionStatus(context.Context, string, domain.ActionStatus, time.Time) (*domain.Action, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) CreatePermission(context.Context, *domain.Permission) error { return nil }
func (fakeRBACRepo) FindPermissionByID(context.Context, string) (*domain.Permission, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) FindPermissionByAppResourceAction(context.Context, string, string, string) (*domain.Permission, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) ListPermissions(context.Context, string, domain.ListOptions) ([]domain.Permission, error) {
	return nil, nil
}
func (fakeRBACRepo) CountPermissions(context.Context, string, domain.ListOptions) (int64, error) {
	return 0, nil
}
func (fakeRBACRepo) DeletePermission(context.Context, string) error { return nil }
func (fakeRBACRepo) CreateRole(context.Context, *domain.Role) error { return nil }
func (fakeRBACRepo) FindRoleByID(context.Context, string) (*domain.Role, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) ListRoles(context.Context, string, domain.ListOptions) ([]domain.Role, error) {
	return nil, nil
}
func (fakeRBACRepo) CountRoles(context.Context, string, domain.ListOptions) (int64, error) {
	return 0, nil
}
func (fakeRBACRepo) UpdateRoleName(context.Context, string, string, time.Time) (*domain.Role, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) SetRoleStatus(context.Context, string, domain.RoleStatus, time.Time) (*domain.Role, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) BindRolePermission(context.Context, *domain.RolePermission) error { return nil }
func (fakeRBACRepo) FindRolePermission(context.Context, string, string) (*domain.RolePermission, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) ListRolePermissions(context.Context, string, domain.ListOptions) ([]domain.RolePermission, error) {
	return nil, nil
}
func (fakeRBACRepo) CountRolePermissions(context.Context, string) (int64, error)      { return 0, nil }
func (fakeRBACRepo) RevokeRolePermission(context.Context, string, string) error       { return nil }
func (fakeRBACRepo) AssignUserRole(context.Context, *domain.UserRoleAssignment) error { return nil }
func (fakeRBACRepo) FindUserRoleAssignment(context.Context, string, string) (*domain.UserRoleAssignment, error) {
	return nil, errUnauthorized
}
func (fakeRBACRepo) ListUserRoleAssignments(context.Context, string, domain.ListOptions) ([]domain.UserRoleAssignment, error) {
	return nil, nil
}
func (fakeRBACRepo) CountUserRoleAssignments(context.Context, string) (int64, error) { return 0, nil }
func (fakeRBACRepo) RevokeUserRole(context.Context, string, string) error            { return nil }

type fakeUserAdminRepo struct{}

func (fakeUserAdminRepo) Create(context.Context, *domain.User) error { return nil }
func (fakeUserAdminRepo) List(context.Context, domain.ListOptions) ([]domain.User, error) {
	return []domain.User{}, nil
}
func (fakeUserAdminRepo) Count(context.Context, domain.ListOptions) (int64, error) { return 0, nil }
func (fakeUserAdminRepo) FindByID(context.Context, string) (*domain.User, error) {
	return &domain.User{ID: "u1", Username: "alice", DisplayName: "Alice", Status: domain.UserStatusActive}, nil
}
func (fakeUserAdminRepo) FindByUsername(context.Context, string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (fakeUserAdminRepo) UpdateStatus(context.Context, string, domain.UserStatus, time.Time) (*domain.User, error) {
	return nil, nil
}
func (fakeUserAdminRepo) UpdatePasswordHash(context.Context, string, string, time.Time) error {
	return nil
}

type fakeSessionRevoker struct{}

func (fakeSessionRevoker) RevokeAllSessionsByUserID(context.Context, string, time.Time) error {
	return nil
}

type fakeHasher struct{}

func (fakeHasher) Hash(string) (string, error)         { return "h", nil }
func (fakeHasher) Verify(string, string) (bool, error) { return true, nil }

type fakeAudit struct{}

func (fakeAudit) Record(context.Context, domain.AuditEvent) error { return nil }

func TestRouter_AuthOnlyMe_Wiring(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authN := func(_ context.Context, token string) (*domain.Subject, error) {
		if token == "good" {
			return &domain.Subject{UserID: "u1", Username: "alice"}, nil
		}
		return nil, errUnauthorized
	}
	r := NewRouter(Dependencies{
		AuthHandler: handler.NewAuthHandler(fakeAuthService{}),
		AuthN:       authN,
		UserRepo:    fakeUserLookup{},
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", w.Code)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer good")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d body=%s", w.Code, w.Body.String())
	}
}

func TestRouter_UserManage_Wiring(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authN := func(_ context.Context, token string) (*domain.Subject, error) {
		switch token {
		case "admin":
			return &domain.Subject{UserID: "u1", Username: "admin"}, nil
		case "plain":
			return &domain.Subject{UserID: "u2", Username: "plain"}, nil
		}
		return nil, errUnauthorized
	}
	authorizer := func(_ context.Context, subject domain.Subject, appCode, resourceCode, actionCode string) (bool, error) {
		return subject.UserID == "u1" && appCode == "authora" && resourceCode == "user" && actionCode == "manage", nil
	}
	userSvc := service.NewUserService(fakeUserAdminRepo{}, fakeSessionRevoker{}, fakeAudit{}, fakeHasher{})
	r := NewRouter(Dependencies{
		AuthHandler: handler.NewAuthHandler(fakeAuthService{}),
		AuthN:       authN,
		UserRepo:    fakeUserLookup{},
		UserHandler: handler.NewUserHandler(userSvc),
		Authorizer:  authorizer,
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", w.Code)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.Header.Set("Authorization", "Bearer plain")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 got %d body=%s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.Header.Set("Authorization", "Bearer admin")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d body=%s", w.Code, w.Body.String())
	}
}

func TestRouter_RBACManage_Wiring(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authN := func(_ context.Context, token string) (*domain.Subject, error) {
		switch token {
		case "admin":
			return &domain.Subject{UserID: "u1", Username: "admin"}, nil
		case "plain":
			return &domain.Subject{UserID: "u2", Username: "plain"}, nil
		}
		return nil, errUnauthorized
	}
	authorizer := func(_ context.Context, subject domain.Subject, appCode, resourceCode, actionCode string) (bool, error) {
		return subject.UserID == "u1" && appCode == "authora" && resourceCode == "rbac" && actionCode == "manage", nil
	}
	rbacHandler := handler.NewRBACHandler(fakeRBACRepo{}, nil, fakeAudit{})
	r := NewRouter(Dependencies{
		AuthHandler: handler.NewAuthHandler(fakeAuthService{}),
		AuthN:       authN,
		UserRepo:    fakeUserLookup{},
		RBACHandler: rbacHandler,
		Authorizer:  authorizer,
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/applications", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", w.Code)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/applications", nil)
	req.Header.Set("Authorization", "Bearer plain")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 got %d body=%s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/applications", nil)
	req.Header.Set("Authorization", "Bearer admin")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d body=%s", w.Code, w.Body.String())
	}
}

func TestRouter_RBACManage_ListResourcesRoles_InvalidStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authN := func(_ context.Context, token string) (*domain.Subject, error) {
		return &domain.Subject{UserID: "u1", Username: "admin"}, nil
	}
	authorizer := func(_ context.Context, _ domain.Subject, appCode, resourceCode, actionCode string) (bool, error) {
		return appCode == "authora" && resourceCode == "rbac" && actionCode == "manage", nil
	}
	r := NewRouter(Dependencies{
		AuthHandler: handler.NewAuthHandler(fakeAuthService{}),
		AuthN:       authN, UserRepo: fakeUserLookup{},
		RBACHandler: handler.NewRBACHandler(fakeRBACRepo{}, nil, fakeAudit{}),
		Authorizer:  authorizer,
	})
	for _, path := range []string{"/api/v1/applications/app1/resources?status=bad", "/api/v1/applications/app1/roles?status=bad"} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer good")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("%s expected 400 got %d body=%s", path, w.Code, w.Body.String())
		}
	}
}

func TestRouter_RBACManage_ListActions_InvalidStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authN := func(_ context.Context, token string) (*domain.Subject, error) {
		return &domain.Subject{UserID: "u1", Username: "admin"}, nil
	}
	authorizer := func(_ context.Context, _ domain.Subject, appCode, resourceCode, actionCode string) (bool, error) {
		return appCode == "authora" && resourceCode == "rbac" && actionCode == "manage", nil
	}
	r := NewRouter(Dependencies{
		AuthHandler: handler.NewAuthHandler(fakeAuthService{}),
		AuthN:       authN, UserRepo: fakeUserLookup{},
		RBACHandler: handler.NewRBACHandler(fakeRBACRepo{}, nil, fakeAudit{}),
		Authorizer:  authorizer,
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/actions?status=bad", nil)
	req.Header.Set("Authorization", "Bearer good")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 got %d body=%s", w.Code, w.Body.String())
	}
}
