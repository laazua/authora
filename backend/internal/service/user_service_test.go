package service

import (
	"context"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
)

type fakeUserAdminRepo struct{ user *domain.User }

func (f *fakeUserAdminRepo) List(context.Context, domain.ListOptions) ([]domain.User, error) {
	return nil, nil
}
func (f *fakeUserAdminRepo) FindByID(_ context.Context, id string) (*domain.User, error) {
	if f.user != nil && f.user.ID == id {
		return f.user, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeUserAdminRepo) UpdateStatus(_ context.Context, userID string, status domain.UserStatus, _ time.Time) (*domain.User, error) {
	if f.user == nil || f.user.ID != userID {
		return nil, domain.ErrNotFound
	}
	f.user.Status = status
	return f.user, nil
}

type fakeSessionRevoker struct{ revoked string }

func (f *fakeSessionRevoker) RevokeAllSessionsByUserID(_ context.Context, userID string, _ time.Time) error {
	f.revoked = userID
	return nil
}

type fakeUserAudit struct{ events []domain.AuditEvent }

func (f *fakeUserAudit) Record(_ context.Context, ev domain.AuditEvent) error {
	f.events = append(f.events, ev)
	return nil
}

func TestUserService_Disable(t *testing.T) {
	repo := &fakeUserAdminRepo{user: &domain.User{ID: "u2", Username: "bob", Status: domain.UserStatusActive}}
	rev := &fakeSessionRevoker{}
	audit := &fakeUserAudit{}
	svc := NewUserService(repo, rev, audit)
	ctx := context.Background()

	_, err := svc.Disable(ctx, domain.Subject{UserID: "u2"}, "u2")
	if err != domain.ErrConflict {
		t.Fatalf("expected conflict, got %v", err)
	}
	if rev.revoked != "" {
		t.Fatalf("should not revoke on self-disable")
	}

	u, err := svc.Disable(ctx, domain.Subject{UserID: "admin"}, "u2")
	if err != nil {
		t.Fatalf("disable: %v", err)
	}
	if u.Status != domain.UserStatusDisabled {
		t.Fatalf("expected disabled")
	}
	if rev.revoked != "u2" {
		t.Fatalf("expected revoke")
	}
	if len(audit.events) != 1 || string(audit.events[0].Action) != "user.disable" {
		t.Fatalf("expected audit")
	}
}

func TestUserService_Enable(t *testing.T) {
	repo := &fakeUserAdminRepo{user: &domain.User{ID: "u2", Username: "bob", Status: domain.UserStatusDisabled}}
	rev := &fakeSessionRevoker{}
	audit := &fakeUserAudit{}
	svc := NewUserService(repo, rev, audit)
	u, err := svc.Enable(context.Background(), domain.Subject{UserID: "admin"}, "u2")
	if err != nil {
		t.Fatalf("enable: %v", err)
	}
	if u.Status != domain.UserStatusActive {
		t.Fatalf("expected active")
	}
	if len(audit.events) != 1 || string(audit.events[0].Action) != "user.enable" {
		t.Fatalf("expected audit")
	}
}
