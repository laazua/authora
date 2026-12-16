package service

import (
	"context"
	"errors"
	"time"

	"github.com/authora/backend/internal/domain"
)

type TokenPair struct {
	AccessToken           string
	RefreshToken          string
	AccessTokenExpiresAt  time.Time
	RefreshTokenExpiresAt time.Time
}

type AuthConfig struct {
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	TokenBytes      int
}

func DefaultAuthConfig() AuthConfig {
	return AuthConfig{
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 7 * 24 * time.Hour,
		TokenBytes:      32,
	}
}

type TokenGenerator func(nBytes int) (string, error)
type TokenHasher func(token string) string

type AuthService struct {
	users    domain.UserRepository
	sessions domain.SessionRepository
	hasher   domain.PasswordHasher
	audit    domain.AuditRecorder
	generate TokenGenerator
	hash     TokenHasher
	cfg      AuthConfig
	now      func() time.Time
}

func NewAuthService(
	users domain.UserRepository,
	sessions domain.SessionRepository,
	hasher domain.PasswordHasher,
	audit domain.AuditRecorder,
	generate TokenGenerator,
	hash TokenHasher,
	cfg AuthConfig,
) *AuthService {
	if cfg.AccessTokenTTL <= 0 {
		cfg.AccessTokenTTL = 15 * time.Minute
	}
	if cfg.RefreshTokenTTL <= 0 {
		cfg.RefreshTokenTTL = 7 * 24 * time.Hour
	}
	if cfg.TokenBytes <= 0 {
		cfg.TokenBytes = 32
	}
	return &AuthService{
		users:    users,
		sessions: sessions,
		hasher:   hasher,
		audit:    audit,
		generate: generate,
		hash:     hash,
		cfg:      cfg,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (*TokenPair, error) {
	now := s.now()
	user, err := s.users.FindByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditActionLogin, Outcome: domain.AuditOutcomeFailure, Detail: "invalid_credentials", OccurredAt: now})
			return nil, domain.ErrUnauthenticated
		}
		return nil, err
	}
	if !user.IsActive() {
		_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditActionLogin, Outcome: domain.AuditOutcomeFailure, SubjectUserID: user.ID, TargetUserID: user.ID, Detail: "invalid_credentials", OccurredAt: now})
		return nil, domain.ErrUnauthenticated
	}
	ok, err := s.hasher.Verify(password, user.PasswordHash)
	if err != nil {
		return nil, err
	}
	if !ok {
		_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditActionLogin, Outcome: domain.AuditOutcomeFailure, SubjectUserID: user.ID, TargetUserID: user.ID, Detail: "invalid_credentials", OccurredAt: now})
		return nil, domain.ErrUnauthenticated
	}

	session := &domain.UserSession{UserID: user.ID, CreatedAt: now}
	if err := s.sessions.CreateSession(ctx, session); err != nil {
		return nil, err
	}
	pair, err := s.issueTokenPair(ctx, session.ID, now)
	if err != nil {
		return nil, err
	}
	if err := s.users.UpdateLastLoginAt(ctx, user.ID, now); err != nil {
		return nil, err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditActionLogin, Outcome: domain.AuditOutcomeSuccess, SubjectUserID: user.ID, TargetUserID: user.ID, SessionID: session.ID, OccurredAt: now})
	return pair, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	now := s.now()
	token, err := s.sessions.FindTokenByRefreshHash(ctx, s.hash(refreshToken))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrUnauthenticated
		}
		return nil, err
	}

	if token.IsRevoked() || token.IsRefreshRotated() {
		_ = s.sessions.RevokeSessionByID(ctx, token.SessionID, now)
		_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditActionRefreshReuseDetected, Outcome: domain.AuditOutcomeFailure, SessionID: token.SessionID, TargetUserID: "", OccurredAt: now})
		return nil, domain.ErrUnauthenticated
	}
	if token.IsRefreshExpired(now) {
		return nil, domain.ErrUnauthenticated
	}

	session, err := s.sessions.FindSessionByID(ctx, token.SessionID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrUnauthenticated
		}
		return nil, err
	}
	if session.IsRevoked() {
		return nil, domain.ErrUnauthenticated
	}

	user, err := s.users.FindByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrUnauthenticated
		}
		return nil, err
	}
	if !user.IsActive() {
		_ = s.sessions.RevokeAllSessionsByUserID(ctx, user.ID, now)
		_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditActionSessionRevoked, Outcome: domain.AuditOutcomeSuccess, SubjectUserID: user.ID, TargetUserID: user.ID, Detail: "user_disabled", OccurredAt: now})
		return nil, domain.ErrUnauthenticated
	}

	newPair, err := s.newTokenPair(now)
	if err != nil {
		return nil, err
	}
	newToken := &domain.UserSessionToken{
		SessionID:        session.ID,
		AccessTokenHash:  s.hash(newPair.AccessToken),
		RefreshTokenHash: s.hash(newPair.RefreshToken),
		AccessExpiresAt:  newPair.AccessTokenExpiresAt,
		RefreshExpiresAt: newPair.RefreshTokenExpiresAt,
		CreatedAt:        now,
	}
	if err := s.sessions.RotateRefreshToken(ctx, token.ID, now, newToken); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			_ = s.sessions.RevokeSessionByID(ctx, token.SessionID, now)
			_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditActionRefreshReuseDetected, Outcome: domain.AuditOutcomeFailure, SessionID: token.SessionID, OccurredAt: now})
			return nil, domain.ErrUnauthenticated
		}
		return nil, err
	}
	_ = s.sessions.TouchSession(ctx, session.ID, now)
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditActionRefresh, Outcome: domain.AuditOutcomeSuccess, SubjectUserID: user.ID, TargetUserID: user.ID, SessionID: session.ID, OccurredAt: now})
	return newPair, nil
}

func (s *AuthService) Logout(ctx context.Context, subject domain.Subject) error {
	now := s.now()
	if subject.SessionID == "" {
		return domain.ErrUnauthenticated
	}
	if err := s.sessions.RevokeSessionByID(ctx, subject.SessionID, now); err != nil {
		return err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditActionLogout, Outcome: domain.AuditOutcomeSuccess, SubjectUserID: subject.UserID, TargetUserID: subject.UserID, SessionID: subject.SessionID, OccurredAt: now})
	return nil
}

func (s *AuthService) AuthenticateAccessToken(ctx context.Context, accessToken string) (*domain.Subject, error) {
	now := s.now()
	token, err := s.sessions.FindTokenByAccessHash(ctx, s.hash(accessToken))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrUnauthenticated
		}
		return nil, err
	}
	if token.IsRevoked() || token.IsAccessExpired(now) {
		return nil, domain.ErrUnauthenticated
	}
	session, err := s.sessions.FindSessionByID(ctx, token.SessionID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrUnauthenticated
		}
		return nil, err
	}
	if session.IsRevoked() {
		return nil, domain.ErrUnauthenticated
	}
	user, err := s.users.FindByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrUnauthenticated
		}
		return nil, err
	}
	if !user.IsActive() {
		return nil, domain.ErrUnauthenticated
	}
	return &domain.Subject{UserID: user.ID, Username: user.Username, SessionID: session.ID}, nil
}

type SessionView struct {
	ID         string     `json:"id"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	IsCurrent  bool       `json:"is_current"`
}

func (s *AuthService) ListMySessions(ctx context.Context, subject domain.Subject) ([]SessionView, error) {
	sessions, err := s.sessions.ListActiveByUserID(ctx, subject.UserID)
	if err != nil {
		return nil, err
	}
	out := make([]SessionView, 0, len(sessions))
	for _, sess := range sessions {
		out = append(out, SessionView{ID: sess.ID, CreatedAt: sess.CreatedAt, LastUsedAt: sess.LastUsedAt, IsCurrent: sess.ID == subject.SessionID})
	}
	return out, nil
}

func (s *AuthService) RevokeMySession(ctx context.Context, subject domain.Subject, sessionID string) error {
	if sessionID == "" {
		return domain.ErrInvalidArgument
	}
	sess, err := s.sessions.FindSessionByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrNotFound
		}
		return err
	}
	if sess.UserID != subject.UserID || sess.IsRevoked() {
		return domain.ErrNotFound
	}
	now := s.now()
	if err := s.sessions.RevokeSessionByID(ctx, sessionID, now); err != nil {
		return err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditAction("session.revoked"), Outcome: domain.AuditOutcomeSuccess, SubjectUserID: subject.UserID, TargetUserID: subject.UserID, SessionID: sessionID, Detail: "self_revoked", OccurredAt: now})
	return nil
}

func (s *AuthService) RevokeOtherSessions(ctx context.Context, subject domain.Subject) (int64, error) {
	if subject.SessionID == "" {
		return 0, domain.ErrUnauthenticated
	}
	now := s.now()
	n, err := s.sessions.RevokeOtherActiveSessionsByUserID(ctx, subject.UserID, subject.SessionID, now)
	if err != nil {
		return 0, err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditAction("session.revoke_others"), Outcome: domain.AuditOutcomeSuccess, SubjectUserID: subject.UserID, TargetUserID: subject.UserID, SessionID: subject.SessionID, Detail: "revoke_others", OccurredAt: now})
	return n, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, subject domain.Subject, currentPassword, newPassword string) error {
	if len(newPassword) < 8 {
		return domain.ErrInvalidArgument
	}
	now := s.now()
	user, err := s.users.FindByID(ctx, subject.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrUnauthenticated
		}
		return err
	}
	ok, err := s.hasher.Verify(currentPassword, user.PasswordHash)
	if err != nil {
		return err
	}
	if !ok {
		_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditAction("user.password_change"), Outcome: domain.AuditOutcomeFailure, SubjectUserID: user.ID, TargetUserID: user.ID, Detail: "invalid_current_password", OccurredAt: now})
		return domain.ErrInvalidArgument
	}
	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	if err := s.users.UpdatePasswordHash(ctx, user.ID, hash, now); err != nil {
		return err
	}
	if err := s.sessions.RevokeAllSessionsByUserID(ctx, user.ID, now); err != nil {
		return err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditAction("user.password_change"), Outcome: domain.AuditOutcomeSuccess, SubjectUserID: user.ID, TargetUserID: user.ID, Detail: "password_changed", OccurredAt: now})
	return nil
}

func (s *AuthService) issueTokenPair(ctx context.Context, sessionID string, now time.Time) (*TokenPair, error) {
	pair, err := s.newTokenPair(now)
	if err != nil {
		return nil, err
	}
	token := &domain.UserSessionToken{
		SessionID:        sessionID,
		AccessTokenHash:  s.hash(pair.AccessToken),
		RefreshTokenHash: s.hash(pair.RefreshToken),
		AccessExpiresAt:  pair.AccessTokenExpiresAt,
		RefreshExpiresAt: pair.RefreshTokenExpiresAt,
		CreatedAt:        now,
	}
	if err := s.sessions.CreateToken(ctx, token); err != nil {
		return nil, err
	}
	return pair, nil
}

func (s *AuthService) newTokenPair(now time.Time) (*TokenPair, error) {
	access, err := s.generate(s.cfg.TokenBytes)
	if err != nil {
		return nil, err
	}
	refresh, err := s.generate(s.cfg.TokenBytes)
	if err != nil {
		return nil, err
	}
	return &TokenPair{
		AccessToken:           access,
		RefreshToken:          refresh,
		AccessTokenExpiresAt:  now.Add(s.cfg.AccessTokenTTL),
		RefreshTokenExpiresAt: now.Add(s.cfg.RefreshTokenTTL),
	}, nil
}
