package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/handler"
	"github.com/authora/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

type fakeIntroCredAuth struct{}

func (fakeIntroCredAuth) AuthenticateClient(_ context.Context, clientID, secret string) (*domain.ApplicationCredential, error) {
	if clientID == "cid" && secret == "sec" {
		return &domain.ApplicationCredential{ID: "c1", ClientID: clientID, Status: domain.AppCredentialActive}, nil
	}
	return nil, domain.ErrUnauthenticated
}

type fakeIntroTokenAuth struct{}

func (fakeIntroTokenAuth) AuthenticateAccessToken(_ context.Context, token string) (*domain.Subject, error) {
	if token == "good" {
		return &domain.Subject{UserID: "u1", Username: "alice", SessionID: "s1"}, nil
	}
	return nil, domain.ErrUnauthenticated
}

func TestIntrospection_RateLimited(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewRouter(Dependencies{
		IntrospectionHandler: handler.NewIntrospectionHandler(fakeIntroCredAuth{}, fakeIntroTokenAuth{}),
		IntrospectLimiter:    middleware.RateLimit(1, time.Minute),
	})

	do := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/introspect", strings.NewReader(`{"token":"good"}`))
		req.Header.Set("Content-Type", "application/json")
		req.SetBasicAuth("cid", "sec")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	w1 := do()
	if w1.Code != 200 {
		t.Fatalf("first expected 200 got %d: %s", w1.Code, w1.Body.String())
	}
	w2 := do()
	if w2.Code != 429 {
		t.Fatalf("second expected 429 got %d: %s", w2.Code, w2.Body.String())
	}
}
