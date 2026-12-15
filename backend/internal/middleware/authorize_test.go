package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/authora/backend/internal/domain"
	"github.com/gin-gonic/gin"
)

func TestRequirePermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authz := func(_ context.Context, subject domain.Subject, appCode, resourceCode, actionCode string) (bool, error) {
		return subject.UserID == "u1" && appCode == "authora" && resourceCode == "role" && actionCode == "manage", nil
	}

	r := gin.New()
	r.GET("/protected", func(c *gin.Context) {
		// simulate auth middleware setting subject
		if u := c.GetHeader("X-User"); u != "" {
			c.Set(string(subjectContextKey), &domain.Subject{UserID: u, Username: "user-" + u})
		}
		c.Next()
	}, RequirePermission(authz, "authora", "role", "manage"), func(c *gin.Context) { c.Status(http.StatusOK) })

	// unauthenticated
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", w.Code)
	}

	// forbidden
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("X-User", "u2")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 got %d", w.Code)
	}

	// allowed
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("X-User", "u1")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", w.Code)
	}
}
