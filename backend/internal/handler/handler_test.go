package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/service"
	"github.com/gin-gonic/gin"
)

type fakeAuditQuery struct{}

func (fakeAuditQuery) List(context.Context, domain.AuditEventFilter) ([]domain.AuditEventRecord, error) {
	return []domain.AuditEventRecord{{ID: "e1", Action: "login"}}, nil
}
func (fakeAuditQuery) Count(context.Context, domain.AuditEventFilter) (int64, error) {
	return 7, nil
}

func TestListUsers_InvalidStatus_Returns400(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewUserHandler(nil)
	r := gin.New()
	r.GET("/users", h.List)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/users?status=oops", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestListApplications_InvalidStatus_Returns400(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewRBACHandler(nil, nil, nil)
	r := gin.New()
	r.GET("/applications", h.ListApplications)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/applications?status=oops", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestListAuditEvents_ReturnsMetaTotal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewAuditHandler(fakeAuditQuery{})
	r := gin.New()
	r.GET("/audit-events", h.List)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/audit-events?limit=20&offset=0", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Data []domain.AuditEventRecord `json:"data"`
		Meta struct {
			Total int64 `json:"total"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v body=%s", err, w.Body.String())
	}
	if body.Meta.Total != 7 || len(body.Data) != 1 {
		t.Fatalf("unexpected: total=%d len=%d", body.Meta.Total, len(body.Data))
	}
}

func strPtr(s string) *string { return &s }

type fakeAppLookup struct{ app *domain.Application }

func (f fakeAppLookup) FindApplicationByID(context.Context, string) (*domain.Application, error) {
	return f.app, nil
}

type fakeCredRepo struct {
	items []domain.ApplicationCredential
}

func (f *fakeCredRepo) Create(context.Context, *domain.ApplicationCredential) error { return nil }
func (f *fakeCredRepo) FindByID(context.Context, string) (*domain.ApplicationCredential, error) {
	return nil, domain.ErrNotFound
}
func (f *fakeCredRepo) FindByClientID(context.Context, string) (*domain.ApplicationCredential, error) {
	return nil, domain.ErrNotFound
}
func (f *fakeCredRepo) ListByApplicationID(_ context.Context, _ string, opt domain.ListOptions) ([]domain.ApplicationCredential, error) {
	out := f.items
	if opt.Offset > len(out) {
		out = nil
	} else {
		out = out[opt.Offset:]
	}
	if opt.Limit > 0 && len(out) > opt.Limit {
		out = out[:opt.Limit]
	}
	return out, nil
}
func (f *fakeCredRepo) CountByApplicationID(context.Context, string, domain.ListOptions) (int64, error) {
	return int64(len(f.items)), nil
}
func (f *fakeCredRepo) UpdateSecretHash(context.Context, string, string, time.Time) (*domain.ApplicationCredential, error) {
	return nil, domain.ErrNotFound
}
func (f *fakeCredRepo) UpdateStatus(context.Context, string, domain.AppCredentialStatus, time.Time) (*domain.ApplicationCredential, error) {
	return nil, domain.ErrNotFound
}
func (f *fakeCredRepo) TouchLastUsedAt(context.Context, string, time.Time) error { return nil }

func TestListAppCredentials_ReturnsMetaTotal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &fakeCredRepo{items: []domain.ApplicationCredential{{ID: "c1", ApplicationID: "app1", ClientID: "cid1", Name: strPtr("n1"), Status: domain.AppCredentialActive}}}
	svc := service.NewAppCredentialService(repo, fakeAppLookup{app: &domain.Application{ID: "app1"}}, nil, nil, nil)
	h := NewAppCredentialHandler(svc)
	r := gin.New()
	r.GET("/applications/:appId/credentials", h.List)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/applications/app1/credentials?limit=20&offset=0", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Data []map[string]any `json:"data"`
		Meta struct {
			Total int64 `json:"total"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Meta.Total != 1 || len(body.Data) != 1 {
		t.Fatalf("total=%d len=%d", body.Meta.Total, len(body.Data))
	}
}

func TestUserHandlers_MissingSubject_Returns401(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewUserHandler(nil)
	r := gin.New()
	r.POST("/users", h.Create)
	r.POST("/users/:userId/disable", h.Disable)
	r.POST("/users/:userId/enable", h.Enable)
	r.POST("/users/:userId/reset-password", h.ResetPassword)
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/users"},
		{http.MethodPost, "/users/u1/disable"},
		{http.MethodPost, "/users/u1/enable"},
		{http.MethodPost, "/users/u1/reset-password"},
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s status=%d body=%s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
}

func TestAppCredentialHandlers_MissingSubject_Returns401(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewAppCredentialHandler(nil)
	r := gin.New()
	r.POST("/apps/:appId/credentials", h.Create)
	r.POST("/apps/:appId/credentials/:credId/disable", h.Disable)
	r.POST("/apps/:appId/credentials/:credId/revoke", h.Revoke)
	r.POST("/apps/:appId/credentials/:credId/rotate", h.Rotate)
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/apps/a1/credentials"},
		{http.MethodPost, "/apps/a1/credentials/c1/disable"},
		{http.MethodPost, "/apps/a1/credentials/c1/revoke"},
		{http.MethodPost, "/apps/a1/credentials/c1/rotate"},
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s status=%d body=%s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
}
