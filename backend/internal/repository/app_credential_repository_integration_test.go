package repository

import (
	"context"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
)

func TestAppCredentialRepository_Integration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	appRepo := NewRBACRepository(db)
	credRepo := NewAppCredentialRepository(db)

	app := &domain.Application{Code: "demo", Name: "Demo", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := appRepo.CreateApplication(ctx, app); err != nil {
		t.Fatalf("create app: %v", err)
	}

	cred := &domain.ApplicationCredential{ApplicationID: app.ID, ClientID: "cid-1", SecretHash: "hash1", Status: domain.AppCredentialActive, CreatedAt: now, UpdatedAt: now}
	if err := credRepo.Create(ctx, cred); err != nil {
		t.Fatalf("create cred: %v", err)
	}
	if cred.ID == "" {
		t.Fatalf("expected id")
	}

	got, err := credRepo.FindByClientID(ctx, "cid-1")
	if err != nil || got.ID != cred.ID {
		t.Fatalf("find by client id: %v %+v", err, got)
	}

	list, err := credRepo.ListByApplicationID(ctx, app.ID, domain.ListOptions{Limit: 20, Offset: 0})
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %d", err, len(list))
	}
	n, err := credRepo.CountByApplicationID(ctx, app.ID, domain.ListOptions{})
	if err != nil || n != 1 {
		t.Fatalf("count: %v %d", err, n)
	}

	name2 := "billing"
	cred2 := &domain.ApplicationCredential{ApplicationID: app.ID, ClientID: "cid-2", Name: &name2, SecretHash: "hashx", Status: domain.AppCredentialActive, CreatedAt: now, UpdatedAt: now}
	if err := credRepo.Create(ctx, cred2); err != nil {
		t.Fatalf("create cred2: %v", err)
	}
	list, err = credRepo.ListByApplicationID(ctx, app.ID, domain.ListOptions{Limit: 20, Q: "bill"})
	if err != nil || len(list) != 1 || list[0].ClientID != "cid-2" {
		t.Fatalf("filter q: %v %d", err, len(list))
	}
	n, err = credRepo.CountByApplicationID(ctx, app.ID, domain.ListOptions{Q: "bill"})
	if err != nil || n != 1 {
		t.Fatalf("count q: %v %d", err, n)
	}
	// disable cred1 so status filter distinguishes them
	if _, err := credRepo.UpdateStatus(ctx, cred.ID, domain.AppCredentialDisabled, now.Add(30*time.Second)); err != nil {
		t.Fatalf("disable for filter: %v", err)
	}
	list, err = credRepo.ListByApplicationID(ctx, app.ID, domain.ListOptions{Limit: 20, Status: "active"})
	if err != nil || len(list) != 1 || list[0].ClientID != "cid-2" {
		t.Fatalf("filter status: %v %d", err, len(list))
	}
	n, err = credRepo.CountByApplicationID(ctx, app.ID, domain.ListOptions{Status: "active"})
	if err != nil || n != 1 {
		t.Fatalf("count status: %v %d", err, n)
	}

	// rotate (reactivates)
	rotated, err := credRepo.UpdateSecretHash(ctx, cred.ID, "hash2", now.Add(time.Minute))
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if rotated.SecretHash != "hash2" || rotated.Status != domain.AppCredentialActive {
		t.Fatalf("unexpected rotated: %+v", rotated)
	}

	// disable
	disabled, err := credRepo.UpdateStatus(ctx, cred.ID, domain.AppCredentialDisabled, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("disable: %v", err)
	}
	if disabled.Status != domain.AppCredentialDisabled {
		t.Fatalf("expected disabled: %+v", disabled)
	}

	// revoke
	revoked, err := credRepo.UpdateStatus(ctx, cred.ID, domain.AppCredentialRevoked, now.Add(3*time.Minute))
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if revoked.Status != domain.AppCredentialRevoked || revoked.RevokedAt == nil {
		t.Fatalf("expected revoked: %+v", revoked)
	}
}
