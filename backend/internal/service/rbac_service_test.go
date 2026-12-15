package service

import (
	"context"
	"testing"

	"github.com/authora/backend/internal/domain"
)

type fakeRBACRepo struct {
	allow map[string]bool
}

func (f *fakeRBACRepo) HasPermission(_ context.Context, userID, appCode, resourceCode, actionCode string) (bool, error) {
	return f.allow[userID+"|"+appCode+"|"+resourceCode+"|"+actionCode], nil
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
