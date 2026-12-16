package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/authora/backend/internal/domain"
)

type UserAdminRepository interface {
	Create(ctx context.Context, user *domain.User) error
	List(ctx context.Context, opt domain.ListOptions) ([]domain.User, error)
	Count(ctx context.Context, opt domain.ListOptions) (int64, error)
	FindByID(ctx context.Context, id string) (*domain.User, error)
	FindByUsername(ctx context.Context, username string) (*domain.User, error)
	UpdateStatus(ctx context.Context, userID string, status domain.UserStatus, at time.Time) (*domain.User, error)
	UpdatePasswordHash(ctx context.Context, userID, passwordHash string, at time.Time) error
}

type SessionRevoker interface {
	RevokeAllSessionsByUserID(ctx context.Context, userID string, at time.Time) error
}

type UserService struct {
	users    UserAdminRepository
	sessions SessionRevoker
	audit    domain.AuditRecorder
	hasher   domain.PasswordHasher
	now      func() time.Time
}

func NewUserService(users UserAdminRepository, sessions SessionRevoker, audit domain.AuditRecorder, hasher domain.PasswordHasher) *UserService {
	return &UserService{users: users, sessions: sessions, audit: audit, hasher: hasher, now: func() time.Time { return time.Now().UTC() }}
}

func (s *UserService) List(ctx context.Context, opt domain.ListOptions) ([]domain.User, int64, error) {
	users, err := s.users.List(ctx, opt)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.users.Count(ctx, opt)
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (s *UserService) Get(ctx context.Context, id string) (*domain.User, error) {
	return s.users.FindByID(ctx, id)
}

func (s *UserService) Create(ctx context.Context, actor domain.Subject, username, displayName, password string) (*domain.User, error) {
	username = strings.TrimSpace(username)
	displayName = strings.TrimSpace(displayName)
	if username == "" || displayName == "" || len(password) < 8 {
		return nil, domain.ErrInvalidArgument
	}
	if _, err := s.users.FindByUsername(ctx, username); err == nil {
		return nil, domain.ErrConflict
	} else if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return nil, err
	}
	now := s.now()
	user := &domain.User{Username: username, DisplayName: displayName, PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: "user.create", Outcome: domain.AuditOutcomeSuccess, SubjectUserID: actor.UserID, TargetUserID: user.ID, Detail: "user_created", OccurredAt: now})
	return user, nil
}

func (s *UserService) ResetPassword(ctx context.Context, actor domain.Subject, targetID, password string) error {
	if len(password) < 8 {
		return domain.ErrInvalidArgument
	}
	if _, err := s.users.FindByID(ctx, targetID); err != nil {
		return err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return err
	}
	now := s.now()
	if err := s.users.UpdatePasswordHash(ctx, targetID, hash, now); err != nil {
		return err
	}
	if err := s.sessions.RevokeAllSessionsByUserID(ctx, targetID, now); err != nil {
		return err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: "user.password_reset", Outcome: domain.AuditOutcomeSuccess, SubjectUserID: actor.UserID, TargetUserID: targetID, Detail: "password_reset", OccurredAt: now})
	return nil
}

func (s *UserService) Disable(ctx context.Context, actor domain.Subject, targetID string) (*domain.User, error) {
	if actor.UserID != "" && actor.UserID == targetID {
		return nil, domain.ErrConflict
	}
	now := s.now()
	user, err := s.users.UpdateStatus(ctx, targetID, domain.UserStatusDisabled, now)
	if err != nil {
		return nil, err
	}
	if err := s.sessions.RevokeAllSessionsByUserID(ctx, targetID, now); err != nil {
		return nil, err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: "user.disable", Outcome: domain.AuditOutcomeSuccess, SubjectUserID: actor.UserID, TargetUserID: targetID, Detail: "user_disabled", OccurredAt: now})
	return user, nil
}

func (s *UserService) Enable(ctx context.Context, actor domain.Subject, targetID string) (*domain.User, error) {
	now := s.now()
	user, err := s.users.UpdateStatus(ctx, targetID, domain.UserStatusActive, now)
	if err != nil {
		return nil, err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: "user.enable", Outcome: domain.AuditOutcomeSuccess, SubjectUserID: actor.UserID, TargetUserID: targetID, Detail: "user_enabled", OccurredAt: now})
	return user, nil
}
