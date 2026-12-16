package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

type apiResp struct {
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("sql db: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.Exec("TRUNCATE TABLE audit_events, user_session_tokens, user_sessions, users CASCADE").Error; err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return db
}

func doJSON(r http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func domainUser(username, displayName, passwordHash string, now time.Time) domain.User {
	return domain.User{Username: username, DisplayName: displayName, PasswordHash: passwordHash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
}
func TestAuthAPI_EndToEnd(t *testing.T) {
	db := openTestDB(t)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 16 * 1024, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})

	// seed user
	hash, err := hasher.Hash("secret123")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	now := time.Now().UTC()
	u := domainUser("admin", "Admin", hash, now)
	if err := userRepo.Create(context.Background(), &u); err != nil {
		t.Fatalf("create user: %v", err)
	}

	svc := service.NewAuthService(userRepo, sessionRepo, hasher, auditRepo, security.GenerateOpaqueToken, security.HashToken, service.DefaultAuthConfig())
	r := NewRouter(Dependencies{DB: db, Redis: nil, AuthHandler: handler.NewAuthHandler(svc), AuthN: svc.AuthenticateAccessToken, UserRepo: userRepo})

	// login success
	w := doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin", "password": "secret123"}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", w.Code, w.Body.String())
	}
	var loginResp struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			TokenType    string `json:"token_type"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("unmarshal login: %v", err)
	}
	if loginResp.Data.AccessToken == "" || loginResp.Data.RefreshToken == "" || loginResp.Data.TokenType != "Bearer" {
		t.Fatalf("bad login resp: %s", w.Body.String())
	}

	// login wrong password - generic 401
	w = doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin", "password": "wrong"}, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("wrong pwd status=%d body=%s", w.Code, w.Body.String())
	}
	var badPwd apiResp
	_ = json.Unmarshal(w.Body.Bytes(), &badPwd)
	// unknown user same message/code shape (no enumeration)
	w2 := doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "nope", "password": "wrong"}, "")
	var badUser apiResp
	_ = json.Unmarshal(w2.Body.Bytes(), &badUser)
	if w2.Code != http.StatusUnauthorized || badPwd.Code != badUser.Code || badPwd.Message != badUser.Message {
		t.Fatalf("enumeration leak: pwd=%+v user=%+v", badPwd, badUser)
	}

	// me with valid token
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, loginResp.Data.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("me status=%d body=%s", w.Code, w.Body.String())
	}

	// missing token
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status=%d", w.Code)
	}
	// invalid token
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, "bad-token")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token status=%d", w.Code)
	}

	// refresh success
	w = doJSON(r, http.MethodPost, "/api/v1/auth/refresh", map[string]string{"refresh_token": loginResp.Data.RefreshToken}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("refresh status=%d body=%s", w.Code, w.Body.String())
	}
	var refreshResp struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &refreshResp)
	if refreshResp.Data.RefreshToken == "" || refreshResp.Data.RefreshToken == loginResp.Data.RefreshToken {
		t.Fatalf("expected rotated refresh token")
	}

	// old refresh reuse -> 401 and session revoked
	w = doJSON(r, http.MethodPost, "/api/v1/auth/refresh", map[string]string{"refresh_token": loginResp.Data.RefreshToken}, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("reuse status=%d body=%s", w.Code, w.Body.String())
	}

	// revoked-session token should fail (use old access token from before refresh/reuse flow; session was revoked)
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, loginResp.Data.AccessToken)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session access status=%d body=%s", w.Code, w.Body.String())
	}

	// login again, logout, then access fails
	w = doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin", "password": "secret123"}, "")
	var login2 struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &login2)
	w = doJSON(r, http.MethodPost, "/api/v1/auth/logout", nil, login2.Data.AccessToken)
	if w.Code != http.StatusNoContent {
		t.Fatalf("logout status=%d body=%s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, login2.Data.AccessToken)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("post-logout me status=%d body=%s", w.Code, w.Body.String())
	}

	// audit events recorded
	var count int64
	if err := db.Table("audit_events").Count(&count).Error; err != nil {
		t.Fatalf("count audit: %v", err)
	}
	if count < 4 {
		t.Fatalf("expected audit events, got %d", count)
	}
	var actions []string
	if err := db.Table("audit_events").Pluck("action", &actions).Error; err != nil {
		t.Fatalf("pluck actions: %v", err)
	}
	want := map[string]bool{"login": false, "refresh": false, "refresh_reuse_detected": false, "logout": false}
	for _, a := range actions {
		if _, ok := want[a]; ok {
			want[a] = true
		}
	}
	for k, v := range want {
		if !v {
			t.Fatalf("missing audit action %s in %v", k, actions)
		}
	}
}

func TestAuthAPI_ChangePassword(t *testing.T) {
	db := openTestDB(t)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 16 * 1024, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	hash, err := hasher.Hash("secret123")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	now := time.Now().UTC()
	u := domainUser("alice", "Alice", hash, now)
	if err := userRepo.Create(context.Background(), &u); err != nil {
		t.Fatalf("create: %v", err)
	}
	svc := service.NewAuthService(userRepo, sessionRepo, hasher, auditRepo, security.GenerateOpaqueToken, security.HashToken, service.DefaultAuthConfig())
	r := NewRouter(Dependencies{DB: db, Redis: nil, AuthHandler: handler.NewAuthHandler(svc), AuthN: svc.AuthenticateAccessToken, UserRepo: userRepo})

	w := doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "alice", "password": "secret123"}, "")
	if w.Code != 200 {
		t.Fatalf("login: %d %s", w.Code, w.Body.String())
	}
	var login struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &login)
	token := login.Data.AccessToken

	// wrong current password -> 400
	w = doJSON(r, http.MethodPost, "/api/v1/auth/change-password", map[string]string{"current_password": "wrong", "new_password": "newsecret123"}, token)
	if w.Code != 400 {
		t.Fatalf("expected 400 got %d %s", w.Code, w.Body.String())
	}

	// unauthenticated -> 401
	w = doJSON(r, http.MethodPost, "/api/v1/auth/change-password", map[string]string{"current_password": "secret123", "new_password": "newsecret123"}, "")
	if w.Code != 401 {
		t.Fatalf("expected 401 got %d %s", w.Code, w.Body.String())
	}

	// success -> 204, sessions revoked
	w = doJSON(r, http.MethodPost, "/api/v1/auth/change-password", map[string]string{"current_password": "secret123", "new_password": "newsecret123"}, token)
	if w.Code != 204 {
		t.Fatalf("expected 204 got %d %s", w.Code, w.Body.String())
	}

	// old token no longer works
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, token)
	if w.Code != 401 {
		t.Fatalf("expected 401 after revoke got %d %s", w.Code, w.Body.String())
	}

	// can login with new password
	w = doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "alice", "password": "newsecret123"}, "")
	if w.Code != 200 {
		t.Fatalf("login new password: %d %s", w.Code, w.Body.String())
	}
}

func TestAuthAPI_Sessions(t *testing.T) {
	db := openTestDB(t)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 16 * 1024, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	hash, err := hasher.Hash("secret123")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	now := time.Now().UTC()
	u := domainUser("alice", "Alice", hash, now)
	if err := userRepo.Create(context.Background(), &u); err != nil {
		t.Fatalf("create: %v", err)
	}
	u2 := domainUser("bob", "Bob", hash, now)
	if err := userRepo.Create(context.Background(), &u2); err != nil {
		t.Fatalf("create2: %v", err)
	}

	svc := service.NewAuthService(userRepo, sessionRepo, hasher, auditRepo, security.GenerateOpaqueToken, security.HashToken, service.DefaultAuthConfig())
	r := NewRouter(Dependencies{DB: db, Redis: nil, AuthHandler: handler.NewAuthHandler(svc), AuthN: svc.AuthenticateAccessToken, UserRepo: userRepo})

	login := func(user, pass string) string {
		w := doJSON(r, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": user, "password": pass}, "")
		if w.Code != 200 {
			t.Fatalf("login %s: %d %s", user, w.Code, w.Body.String())
		}
		var resp struct {
			Data struct {
				AccessToken string `json:"access_token"`
			} `json:"data"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		return resp.Data.AccessToken
	}

	tokA1 := login("alice", "secret123")
	tokA2 := login("alice", "secret123")
	tokB := login("bob", "secret123")

	// list own sessions
	w := doJSON(r, http.MethodGet, "/api/v1/auth/sessions", nil, tokA2)
	if w.Code != 200 {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}
	var listResp struct {
		Data []struct {
			ID        string `json:"id"`
			IsCurrent bool   `json:"is_current"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(listResp.Data) != 2 {
		t.Fatalf("expected 2 sessions got %d", len(listResp.Data))
	}
	var currentID, otherID string
	for _, s := range listResp.Data {
		if s.IsCurrent {
			currentID = s.ID
		} else {
			otherID = s.ID
		}
	}
	if currentID == "" || otherID == "" {
		t.Fatalf("expected current and other session ids: %+v", listResp.Data)
	}

	// cannot revoke other's session
	w = doJSON(r, http.MethodGet, "/api/v1/auth/sessions", nil, tokB)
	var listB struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &listB)
	if len(listB.Data) == 0 {
		t.Fatalf("bob should have session")
	}
	w = doJSON(r, http.MethodDelete, "/api/v1/auth/sessions/"+listB.Data[0].ID, nil, tokA2)
	if w.Code != 404 {
		t.Fatalf("expected 404 got %d %s", w.Code, w.Body.String())
	}

	// revoke other own session
	w = doJSON(r, http.MethodDelete, "/api/v1/auth/sessions/"+otherID, nil, tokA2)
	if w.Code != 204 {
		t.Fatalf("revoke other: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, tokA1)
	if w.Code != 401 {
		t.Fatalf("revoked session should be unauthorized got %d", w.Code)
	}

	// revoke-others
	tokA3 := login("alice", "secret123")
	w = doJSON(r, http.MethodPost, "/api/v1/auth/sessions/revoke-others", nil, tokA2)
	if w.Code != 200 {
		t.Fatalf("revoke-others: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, tokA3)
	if w.Code != 401 {
		t.Fatalf("other session should be revoked got %d", w.Code)
	}
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, tokA2)
	if w.Code != 200 {
		t.Fatalf("current should remain got %d", w.Code)
	}

	// revoke current session via API
	w = doJSON(r, http.MethodDelete, "/api/v1/auth/sessions/"+currentID, nil, tokA2)
	if w.Code != 204 {
		t.Fatalf("revoke current: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, http.MethodGet, "/api/v1/auth/me", nil, tokA2)
	if w.Code != 401 {
		t.Fatalf("current should be unauthorized got %d", w.Code)
	}

	// unauthenticated
	w = doJSON(r, http.MethodGet, "/api/v1/auth/sessions", nil, "")
	if w.Code != 401 {
		t.Fatalf("expected 401 got %d", w.Code)
	}
}
