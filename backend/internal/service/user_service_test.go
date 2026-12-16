package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
)

type fakeUserAdminRepo struct {
	user    *domain.User
	byName  map[string]*domain.User
	created *domain.User
	pwHash  string
}

func (f *fakeUserAdminRepo) Create(_ context.Context, user *domain.User) error {
	if f.byName != nil {
		if _, ok := f.byName[user.Username]; ok {
			return domain.ErrConflict
		}
	}
	user.ID = "new-user"
	f.created = user
	if f.byName == nil {
		f.byName = map[string]*domain.User{}
	}
	f.byName[user.Username] = user
	return nil
}
func (f *fakeUserAdminRepo) List(context.Context, domain.ListOptions) ([]domain.User, error) {
	return nil, nil
}
func (f *fakeUserAdminRepo) Count(context.Context, domain.ListOptions) (int64, error) {
	return 0, nil
}
func (f *fakeUserAdminRepo) FindByID(_ context.Context, id string) (*domain.User, error) {
	if f.user != nil && f.user.ID == id {
		return f.user, nil
	}
	if f.created != nil && f.created.ID == id {
		return f.created, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeUserAdminRepo) FindByUsername(_ context.Context, username string) (*domain.User, error) {
	if f.byName != nil {
		if u, ok := f.byName[username]; ok {
			return u, nil
		}
	}
	if f.user != nil && f.user.Username == username {
		return f.user, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeUserAdminRepo) UpdateStatus(_ context.Context, userID string, status domain.UserStatus, _ time.Time) (*domain.User, error) {
	u, err := f.FindByID(context.Background(), userID)
	if err != nil {
		return nil, err
	}
	u.Status = status
	return u, nil
}
func (f *fakeUserAdminRepo) UpdatePasswordHash(_ context.Context, userID, passwordHash string, _ time.Time) error {
	if _, err := f.FindByID(context.Background(), userID); err != nil {
		return err
	}
	f.pwHash = passwordHash
	return nil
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
	svc := NewUserService(repo, rev, audit, fakeHasher{})
	ctx := context.Background()

	_, err := svc.Disable(ctx, domain.Subject{UserID: "u2"}, "u2")
	if !errors.Is(err, domain.ErrConflict) {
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
	svc := NewUserService(repo, rev, audit, fakeHasher{})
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

func TestUserService_Create(t *testing.T) {
	repo := &fakeUserAdminRepo{byName: map[string]*domain.User{}}
	rev := &fakeSessionRevoker{}
	audit := &fakeUserAudit{}
	svc := NewUserService(repo, rev, audit, fakeHasher{})
	ctx := context.Background()

	_, err := svc.Create(ctx, domain.Subject{UserID: "admin"}, "alice", "Alice", "short")
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("expected invalid arg, got %v", err)
	}

	u, err := svc.Create(ctx, domain.Subject{UserID: "admin"}, "alice", "Alice", "password123")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if u.Username != "alice" || u.Status != domain.UserStatusActive || u.PasswordHash != "hashed:password123" {
		t.Fatalf("unexpected user: %+v", u)
	}
	if len(audit.events) != 1 || string(audit.events[0].Action) != "user.create" {
		t.Fatalf("expected create audit")
	}

	_, err = svc.Create(ctx, domain.Subject{UserID: "admin"}, "alice", "Alice2", "password123")
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
}

func TestUserService_ResetPassword(t *testing.T) {
	repo := &fakeUserAdminRepo{user: &domain.User{ID: "u2", Username: "bob", Status: domain.UserStatusActive}}
	rev := &fakeSessionRevoker{}
	audit := &fakeUserAudit{}
	svc := NewUserService(repo, rev, audit, fakeHasher{})
	ctx := context.Background()

	err := svc.ResetPassword(ctx, domain.Subject{UserID: "admin"}, "u2", "short")
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("expected invalid arg, got %v", err)
	}

	err = svc.ResetPassword(ctx, domain.Subject{UserID: "admin"}, "u2", "new-password-123")
	if err != nil {
		t.Fatalf("reset: %v", err)
	}
	if repo.pwHash != "hashed:new-password-123" {
		t.Fatalf("expected hashed password, got %s", repo.pwHash)
	}
	if rev.revoked != "u2" {
		t.Fatalf("expected sessions revoked")
	}
	if len(audit.events) != 1 || string(audit.events[0].Action) != "user.password_reset" {
		t.Fatalf("expected audit")
	}
}

func TestUserService_ResetPassword_Self(t *testing.T) {
	repo := &fakeUserAdminRepo{user: &domain.User{ID: "admin", Username: "admin", Status: domain.UserStatusActive}}
	rev := &fakeSessionRevoker{}
	audit := &fakeUserAudit{}
	svc := NewUserService(repo, rev, audit, fakeHasher{})
	if err := svc.ResetPassword(context.Background(), domain.Subject{UserID: "admin"}, "admin", "new-password-123"); err != nil {
		t.Fatalf("reset self: %v", err)
	}
	if rev.revoked != "admin" {
		t.Fatalf("expected self sessions revoked")
	}
}
