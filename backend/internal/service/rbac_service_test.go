package service

import (
	"context"
	"testing"

	"github.com/authora/backend/internal/domain"
)

type fakeRBACRepo struct {
	allow map[string]bool
	perms []domain.PermissionCode
}

func (f *fakeRBACRepo) HasPermission(_ context.Context, userID, appCode, resourceCode, actionCode string) (bool, error) {
	return f.allow[userID+"|"+appCode+"|"+resourceCode+"|"+actionCode], nil
}
func (f *fakeRBACRepo) ListEffectivePermissions(_ context.Context, userID, appCode string) ([]domain.PermissionCode, error) {
	if userID == "u1" && appCode == "app1" {
		return f.perms, nil
	}
	return []domain.PermissionCode{}, nil
}

func TestRBACService_Authorize(t *testing.T) {
	repo := &fakeRBACRepo{allow: map[string]bool{"u1|app1|doc|read": true}}
	svc := NewRBACService(repo)
	ctx := context.Background()
	sub := domain.Subject{UserID: "u1", Username: "alice"}

	ok, err := svc.Authorize(ctx, sub, "app1", "doc", "read")
	if err != nil || !ok {
		t.Fatalf("expected allow, ok=%v err=%v", ok, err)
	}

	ok, err = svc.Authorize(ctx, sub, "app1", "doc", "write")
	if err != nil || ok {
		t.Fatalf("expected deny no grant, ok=%v err=%v", ok, err)
	}

	ok, err = svc.Authorize(ctx, sub, "app2", "doc", "read")
	if err != nil || ok {
		t.Fatalf("expected deny cross-app, ok=%v err=%v", ok, err)
	}

	ok, err = svc.Authorize(ctx, domain.Subject{}, "app1", "doc", "read")
	if err != nil || ok {
		t.Fatalf("expected deny missing subject, ok=%v err=%v", ok, err)
	}
}

func TestRBACService_ListMyPermissions(t *testing.T) {
	repo := &fakeRBACRepo{perms: []domain.PermissionCode{{ResourceCode: "doc", ActionCode: "read"}}}
	svc := NewRBACService(repo)
	ctx := context.Background()
	sub := domain.Subject{UserID: "u1"}

	got, err := svc.ListMyPermissions(ctx, sub, "app1")
	if err != nil || len(got) != 1 || got[0].ResourceCode != "doc" {
		t.Fatalf("unexpected: %v %+v", err, got)
	}
	got, err = svc.ListMyPermissions(ctx, sub, "app2")
	if err != nil || len(got) != 0 {
		t.Fatalf("expected empty: %v %+v", err, got)
	}
	_, err = svc.ListMyPermissions(ctx, domain.Subject{}, "app1")
	if err != domain.ErrInvalidArgument {
		t.Fatalf("expected invalid arg, got %v", err)
	}
	_, err = svc.ListMyPermissions(ctx, sub, "")
	if err != domain.ErrInvalidArgument {
		t.Fatalf("expected invalid arg, got %v", err)
	}
}
