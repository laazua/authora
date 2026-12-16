package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
)

type fakeUserRepo struct {
	byName map[string]*domain.User
	byID   map[string]*domain.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{byName: map[string]*domain.User{}, byID: map[string]*domain.User{}}
}
func (r *fakeUserRepo) Create(_ context.Context, u *domain.User) error {
	if u.ID == "" {
		u.ID = "u-" + u.Username
	}
	c := *u
	r.byName[u.Username] = &c
	r.byID[u.ID] = &c
	return nil
}
func (r *fakeUserRepo) FindByUsername(_ context.Context, username string) (*domain.User, error) {
	u, ok := r.byName[username]
	if !ok {
		return nil, domain.ErrNotFound
	}
	c := *u
	return &c, nil
}
func (r *fakeUserRepo) FindByID(_ context.Context, id string) (*domain.User, error) {
	u, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	c := *u
	return &c, nil
}
func (r *fakeUserRepo) UpdateLastLoginAt(_ context.Context, userID string, at time.Time) error {
	u, ok := r.byID[userID]
	if !ok {
		return domain.ErrNotFound
	}
	u.LastLoginAt = &at
	r.byName[u.Username] = u
	return nil
}

func (r *fakeUserRepo) List(_ context.Context, _ domain.ListOptions) ([]domain.User, error) {
	out := make([]domain.User, 0, len(r.byID))
	for _, u := range r.byID {
		c := *u
		out = append(out, c)
	}
	return out, nil
}
func (r *fakeUserRepo) UpdateStatus(_ context.Context, userID string, status domain.UserStatus, at time.Time) (*domain.User, error) {
	u, ok := r.byID[userID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	u.Status = status
	u.UpdatedAt = at
	r.byName[u.Username] = u
	c := *u
	return &c, nil
}
func (r *fakeUserRepo) UpdatePasswordHash(_ context.Context, userID, passwordHash string, at time.Time) error {
	u, ok := r.byID[userID]
	if !ok {
		return domain.ErrNotFound
	}
	u.PasswordHash = passwordHash
	r.byName[u.Username] = u
	return nil
}

type fakeSessionRepo struct {
	sessions  map[string]*domain.UserSession
	tokens    map[string]*domain.UserSessionToken
	byAccess  map[string]string
	byRefresh map[string]string
	nextID    int
}

func newFakeSessionRepo() *fakeSessionRepo {
	return &fakeSessionRepo{sessions: map[string]*domain.UserSession{}, tokens: map[string]*domain.UserSessionToken{}, byAccess: map[string]string{}, byRefresh: map[string]string{}}
}
func (r *fakeSessionRepo) CreateSession(_ context.Context, s *domain.UserSession) error {
	r.nextID++
	if s.ID == "" {
		s.ID = "s-" + string(rune('0'+r.nextID))
	}
	c := *s
	r.sessions[s.ID] = &c
	return nil
}
func (r *fakeSessionRepo) FindSessionByID(_ context.Context, id string) (*domain.UserSession, error) {
	s, ok := r.sessions[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	c := *s
	return &c, nil
}
func (r *fakeSessionRepo) RevokeSessionByID(_ context.Context, id string, at time.Time) error {
	s, ok := r.sessions[id]
	if ok && s.RevokedAt == nil {
		s.RevokedAt = &at
	}
	for _, t := range r.tokens {
		if t.SessionID == id && t.RevokedAt == nil {
			t.RevokedAt = &at
		}
	}
	return nil
}
func (r *fakeSessionRepo) RevokeAllSessionsByUserID(_ context.Context, userID string, at time.Time) error {
	for _, s := range r.sessions {
		if s.UserID == userID && s.RevokedAt == nil {
			s.RevokedAt = &at
			for _, t := range r.tokens {
				if t.SessionID == s.ID && t.RevokedAt == nil {
					t.RevokedAt = &at
				}
			}
		}
	}
	return nil
}
func (r *fakeSessionRepo) ListActiveByUserID(_ context.Context, userID string) ([]domain.UserSession, error) {
	var out []domain.UserSession
	for _, sess := range r.sessions {
		if sess.UserID == userID && sess.RevokedAt == nil {
			out = append(out, *sess)
		}
	}
	return out, nil
}
func (r *fakeSessionRepo) RevokeOtherActiveSessionsByUserID(_ context.Context, userID, exceptSessionID string, at time.Time) (int64, error) {
	var n int64
	for _, sess := range r.sessions {
		if sess.UserID == userID && sess.RevokedAt == nil && sess.ID != exceptSessionID {
			sess.RevokedAt = &at
			for _, t := range r.tokens {
				if t.SessionID == sess.ID && t.RevokedAt == nil {
					t.RevokedAt = &at
				}
			}
			n++
		}
	}
	return n, nil
}
func (r *fakeSessionRepo) TouchSession(_ context.Context, id string, at time.Time) error {
	s, ok := r.sessions[id]
	if ok {
		s.LastUsedAt = &at
	}
	return nil
}
func (r *fakeSessionRepo) CreateToken(_ context.Context, t *domain.UserSessionToken) error {
	r.nextID++
	if t.ID == "" {
		t.ID = "t-" + string(rune('0'+r.nextID))
	}
	c := *t
	r.tokens[t.ID] = &c
	r.byAccess[t.AccessTokenHash] = t.ID
	r.byRefresh[t.RefreshTokenHash] = t.ID
	return nil
}
func (r *fakeSessionRepo) FindTokenByAccessHash(_ context.Context, hash string) (*domain.UserSessionToken, error) {
	id, ok := r.byAccess[hash]
	if !ok {
		return nil, domain.ErrNotFound
	}
	c := *r.tokens[id]
	return &c, nil
}
func (r *fakeSessionRepo) FindTokenByRefreshHash(_ context.Context, hash string) (*domain.UserSessionToken, error) {
	id, ok := r.byRefresh[hash]
	if !ok {
		return nil, domain.ErrNotFound
	}
	c := *r.tokens[id]
	return &c, nil
}
func (r *fakeSessionRepo) RevokeTokensBySessionID(_ context.Context, sessionID string, at time.Time) error {
	for _, t := range r.tokens {
		if t.SessionID == sessionID && t.RevokedAt == nil {
			t.RevokedAt = &at
		}
	}
	return nil
}
func (r *fakeSessionRepo) RotateRefreshToken(_ context.Context, oldTokenID string, rotatedAt time.Time, newToken *domain.UserSessionToken) error {
	old, ok := r.tokens[oldTokenID]
	if !ok || old.RevokedAt != nil || old.RefreshRotatedAt != nil {
		return domain.ErrConflict
	}
	old.RefreshRotatedAt = &rotatedAt
	r.nextID++
	if newToken.ID == "" {
		newToken.ID = "t-" + string(rune('0'+r.nextID))
	}
	c := *newToken
	r.tokens[newToken.ID] = &c
	r.byAccess[newToken.AccessTokenHash] = newToken.ID
	r.byRefresh[newToken.RefreshTokenHash] = newToken.ID
	return nil
}

type fakeHasher struct{}

func (fakeHasher) Hash(password string) (string, error) { return "hashed:" + password, nil }
func (fakeHasher) Verify(password, encodedHash string) (bool, error) {
	return encodedHash == "hashed:"+password, nil
}

type fakeAudit struct{ events []domain.AuditEvent }

func (a *fakeAudit) Record(_ context.Context, e domain.AuditEvent) error {
	a.events = append(a.events, e)
	return nil
}

func fixedNow() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }

func newTestAuthService() (*AuthService, *fakeUserRepo, *fakeSessionRepo, *fakeAudit) {
	users := newFakeUserRepo()
	sessions := newFakeSessionRepo()
	audit := &fakeAudit{}
	seq := 0
	svc := NewAuthService(users, sessions, fakeHasher{}, audit, func(int) (string, error) {
		seq++
		return "tok-" + string(rune('a'+seq-1)), nil
	}, func(t string) string { return "hash:" + t }, DefaultAuthConfig())
	svc.now = fixedNow
	return svc, users, sessions, audit
}

func seedActiveUser(t *testing.T, users *fakeUserRepo) *domain.User {
	t.Helper()
	u := &domain.User{ID: "u1", Username: "alice", DisplayName: "Alice", PasswordHash: "hashed:secret", Status: domain.UserStatusActive}
	if err := users.Create(context.Background(), u); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return u
}

func TestAuthService_LoginSuccess(t *testing.T) {
	svc, users, _, audit := newTestAuthService()
	seedActiveUser(t, users)
	pair, err := svc.Login(context.Background(), "alice", "secret")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatalf("expected tokens")
	}
	if len(audit.events) == 0 || audit.events[len(audit.events)-1].Action != domain.AuditActionLogin || audit.events[len(audit.events)-1].Outcome != domain.AuditOutcomeSuccess {
		t.Fatalf("expected login success audit: %+v", audit.events)
	}
}

func TestAuthService_LoginFailureWrongPassword(t *testing.T) {
	svc, users, _, _ := newTestAuthService()
	seedActiveUser(t, users)
	_, err := svc.Login(context.Background(), "alice", "wrong")
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated, got %v", err)
	}
}

func TestAuthService_LoginFailureUnknownUser(t *testing.T) {
	svc, _, _, _ := newTestAuthService()
	_, err := svc.Login(context.Background(), "nobody", "secret")
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated, got %v", err)
	}
}

func TestAuthService_LoginDisabledUser(t *testing.T) {
	svc, users, _, _ := newTestAuthService()
	u := &domain.User{ID: "u2", Username: "bob", PasswordHash: "hashed:secret", Status: domain.UserStatusDisabled}
	_ = users.Create(context.Background(), u)
	_, err := svc.Login(context.Background(), "bob", "secret")
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated, got %v", err)
	}
}

func TestAuthService_RefreshRotation(t *testing.T) {
	svc, users, sessions, _ := newTestAuthService()
	seedActiveUser(t, users)
	pair, err := svc.Login(context.Background(), "alice", "secret")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	newPair, err := svc.Refresh(context.Background(), pair.RefreshToken)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if newPair.AccessToken == pair.AccessToken || newPair.RefreshToken == pair.RefreshToken {
		t.Fatalf("expected rotated tokens")
	}
	// old refresh should now be marked rotated
	oldTok, err := sessions.FindTokenByRefreshHash(context.Background(), "hash:"+pair.RefreshToken)
	if err != nil {
		t.Fatalf("find old token: %v", err)
	}
	if oldTok.RefreshRotatedAt == nil {
		t.Fatalf("expected old refresh rotated")
	}
}

func TestAuthService_RefreshReuseRevokesSession(t *testing.T) {
	svc, users, sessions, audit := newTestAuthService()
	seedActiveUser(t, users)
	pair, err := svc.Login(context.Background(), "alice", "secret")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	_, err = svc.Refresh(context.Background(), pair.RefreshToken)
	if err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	_, err = svc.Refresh(context.Background(), pair.RefreshToken) // reuse
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated on reuse, got %v", err)
	}
	// session should be revoked
	// find the session id from the rotated token
	oldTok, _ := sessions.FindTokenByRefreshHash(context.Background(), "hash:"+pair.RefreshToken)
	sess, _ := sessions.FindSessionByID(context.Background(), oldTok.SessionID)
	if sess.RevokedAt == nil {
		t.Fatalf("expected session revoked after reuse")
	}
	found := false
	for _, e := range audit.events {
		if e.Action == domain.AuditActionRefreshReuseDetected {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected reuse audit event: %+v", audit.events)
	}
}

func TestAuthService_LogoutRevokesSession(t *testing.T) {
	svc, users, sessions, _ := newTestAuthService()
	seedActiveUser(t, users)
	pair, err := svc.Login(context.Background(), "alice", "secret")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	// authenticate to get subject
	subject, err := svc.AuthenticateAccessToken(context.Background(), pair.AccessToken)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if err := svc.Logout(context.Background(), *subject); err != nil {
		t.Fatalf("logout: %v", err)
	}
	// access token should no longer work
	_, err = svc.AuthenticateAccessToken(context.Background(), pair.AccessToken)
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated after logout, got %v", err)
	}
	// session revoked
	sess, _ := sessions.FindSessionByID(context.Background(), subject.SessionID)
	if sess.RevokedAt == nil {
		t.Fatalf("expected session revoked")
	}
}

func TestAuthService_DisabledUserSessionsRevokedOnRefresh(t *testing.T) {
	svc, users, _, audit := newTestAuthService()
	u := seedActiveUser(t, users)
	pair, err := svc.Login(context.Background(), "alice", "secret")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	// disable user
	u.Status = domain.UserStatusDisabled
	_ = users.Create(context.Background(), u) // overwrite in fake
	_, err = svc.Refresh(context.Background(), pair.RefreshToken)
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated, got %v", err)
	}
	found := false
	for _, e := range audit.events {
		if e.Action == domain.AuditActionSessionRevoked {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected session revoked audit: %+v", audit.events)
	}
}

func TestAuthService_ChangePassword_SuccessRevokesSessions(t *testing.T) {
	svc, users, _, audit := newTestAuthService()
	seedActiveUser(t, users)
	pair, err := svc.Login(context.Background(), "alice", "secret")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	sub, err := svc.AuthenticateAccessToken(context.Background(), pair.AccessToken)
	if err != nil {
		t.Fatalf("auth: %v", err)
	}
	if err := svc.ChangePassword(context.Background(), *sub, "secret", "newsecret123"); err != nil {
		t.Fatalf("change: %v", err)
	}
	if users.byID["u1"].PasswordHash != "hashed:newsecret123" {
		t.Fatalf("password not updated")
	}
	if _, err := svc.AuthenticateAccessToken(context.Background(), pair.AccessToken); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("expected revoked session, got %v", err)
	}
	found := false
	for _, e := range audit.events {
		if string(e.Action) == "user.password_change" && e.Outcome == domain.AuditOutcomeSuccess {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected password change audit: %+v", audit.events)
	}
}

func TestAuthService_ChangePassword_WrongCurrentPassword(t *testing.T) {
	svc, users, _, audit := newTestAuthService()
	seedActiveUser(t, users)
	err := svc.ChangePassword(context.Background(), domain.Subject{UserID: "u1"}, "wrongpass", "newsecret123")
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("expected invalid arg, got %v", err)
	}
	if users.byID["u1"].PasswordHash != "hashed:secret" {
		t.Fatalf("password should not change")
	}
	found := false
	for _, e := range audit.events {
		if string(e.Action) == "user.password_change" && e.Outcome == domain.AuditOutcomeFailure {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected failure audit")
	}
}

func TestAuthService_ChangePassword_InvalidNewPassword(t *testing.T) {
	svc, users, _, _ := newTestAuthService()
	seedActiveUser(t, users)
	err := svc.ChangePassword(context.Background(), domain.Subject{UserID: "u1"}, "secret", "short")
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("expected invalid arg, got %v", err)
	}
}

func TestAuthService_ListMySessions(t *testing.T) {
	svc, users, _, _ := newTestAuthService()
	seedActiveUser(t, users)
	p1, _ := svc.Login(context.Background(), "alice", "secret")
	p2, _ := svc.Login(context.Background(), "alice", "secret")
	sub, err := svc.AuthenticateAccessToken(context.Background(), p2.AccessToken)
	if err != nil {
		t.Fatalf("auth: %v", err)
	}
	_ = p1
	list, err := svc.ListMySessions(context.Background(), *sub)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 sessions got %d", len(list))
	}
	current := 0
	for _, s := range list {
		if s.IsCurrent {
			current++
		}
	}
	if current != 1 {
		t.Fatalf("expected 1 current got %d", current)
	}
}

func TestAuthService_RevokeMySession_NotOwned(t *testing.T) {
	svc, users, _, _ := newTestAuthService()
	seedActiveUser(t, users)
	_ = users.Create(context.Background(), &domain.User{ID: "u2", Username: "bob", PasswordHash: "hashed:secret", Status: domain.UserStatusActive})
	p1, _ := svc.Login(context.Background(), "alice", "secret")
	p2, _ := svc.Login(context.Background(), "bob", "secret")
	subAlice, _ := svc.AuthenticateAccessToken(context.Background(), p1.AccessToken)
	subBob, _ := svc.AuthenticateAccessToken(context.Background(), p2.AccessToken)
	err := svc.RevokeMySession(context.Background(), *subAlice, subBob.SessionID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected not found got %v", err)
	}
}

func TestAuthService_RevokeMySession_Current(t *testing.T) {
	svc, users, _, _ := newTestAuthService()
	seedActiveUser(t, users)
	p, _ := svc.Login(context.Background(), "alice", "secret")
	sub, _ := svc.AuthenticateAccessToken(context.Background(), p.AccessToken)
	if err := svc.RevokeMySession(context.Background(), *sub, sub.SessionID); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := svc.AuthenticateAccessToken(context.Background(), p.AccessToken); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated got %v", err)
	}
}

func TestAuthService_RevokeOtherSessions(t *testing.T) {
	svc, users, _, _ := newTestAuthService()
	seedActiveUser(t, users)
	p1, _ := svc.Login(context.Background(), "alice", "secret")
	p2, _ := svc.Login(context.Background(), "alice", "secret")
	sub, _ := svc.AuthenticateAccessToken(context.Background(), p2.AccessToken)
	n, err := svc.RevokeOtherSessions(context.Background(), *sub)
	if err != nil {
		t.Fatalf("revoke others: %v", err)
	}
	if n != 1 {
		t.Fatalf("expected 1 revoked got %d", n)
	}
	if _, err := svc.AuthenticateAccessToken(context.Background(), p1.AccessToken); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("other session should be revoked")
	}
	if _, err := svc.AuthenticateAccessToken(context.Background(), p2.AccessToken); err != nil {
		t.Fatalf("current session should remain: %v", err)
	}
}
