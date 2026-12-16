package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/authora/backend/internal/domain"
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
