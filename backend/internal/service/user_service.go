package service

import (
	"context"
	"time"

	"github.com/authora/backend/internal/domain"
)

type UserAdminRepository interface {
	List(ctx context.Context, opt domain.ListOptions) ([]domain.User, error)
	FindByID(ctx context.Context, id string) (*domain.User, error)
	UpdateStatus(ctx context.Context, userID string, status domain.UserStatus, at time.Time) (*domain.User, error)
}

type SessionRevoker interface {
	RevokeAllSessionsByUserID(ctx context.Context, userID string, at time.Time) error
}

type UserService struct {
	users    UserAdminRepository
	sessions SessionRevoker
	audit    domain.AuditRecorder
	now      func() time.Time
}

func NewUserService(users UserAdminRepository, sessions SessionRevoker, audit domain.AuditRecorder) *UserService {
	return &UserService{users: users, sessions: sessions, audit: audit, now: func() time.Time { return time.Now().UTC() }}
}

func (s *UserService) List(ctx context.Context, opt domain.ListOptions) ([]domain.User, error) {
	return s.users.List(ctx, opt)
}

func (s *UserService) Get(ctx context.Context, id string) (*domain.User, error) {
	return s.users.FindByID(ctx, id)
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
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: "user.enable", Outcome: domain.AuditOutcomeSuccess, SubjectUserID: actor.UserID, TargetUserID: targetID, OccurredAt: now})
	return user, nil
}
