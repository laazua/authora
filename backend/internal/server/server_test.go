package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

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
