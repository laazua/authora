package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	// Clean tables for isolation.
	if err := db.Exec("TRUNCATE TABLE application_credentials, role_permissions, user_role_assignments, permissions, roles, resources, actions, applications, user_session_tokens, user_sessions, audit_events, users CASCADE").Error; err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return db
}

func TestUserRepository_Integration(t *testing.T) {
	db := openTestDB(t)
	repo := NewUserRepository(db)
	ctx := context.Background()

	user := &domain.User{
		Username:     "alice",
		DisplayName:  "Alice",
		PasswordHash: "hashed",
		Status:       domain.UserStatusActive,
	}
	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if user.ID == "" {
		t.Fatalf("expected user id")
	}

	got, err := repo.FindByUsername(ctx, "alice")
	if err != nil {
		t.Fatalf("find by username: %v", err)
	}
	if got.ID != user.ID || got.Username != "alice" {
		t.Fatalf("unexpected user: %+v", got)
	}

	_, err = repo.FindByUsername(ctx, "missing")
	if err != domain.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestSessionRepository_Integration(t *testing.T) {
	db := openTestDB(t)
	userRepo := NewUserRepository(db)
	sessRepo := NewSessionRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	user := &domain.User{Username: "bob", DisplayName: "Bob", PasswordHash: "h", Status: domain.UserStatusActive}
	if err := userRepo.Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	session := &domain.UserSession{UserID: user.ID, CreatedAt: now}
	if err := sessRepo.CreateSession(ctx, session); err != nil {
		t.Fatalf("create session: %v", err)
	}
	if session.ID == "" {
		t.Fatalf("expected session id")
	}

	token := &domain.UserSessionToken{
		SessionID:        session.ID,
		AccessTokenHash:  "access-hash-1",
		RefreshTokenHash: "refresh-hash-1",
		AccessExpiresAt:  now.Add(15 * time.Minute),
		RefreshExpiresAt: now.Add(7 * 24 * time.Hour),
		CreatedAt:        now,
	}
	if err := sessRepo.CreateToken(ctx, token); err != nil {
		t.Fatalf("create token: %v", err)
	}

	found, err := sessRepo.FindTokenByAccessHash(ctx, "access-hash-1")
	if err != nil || found.SessionID != session.ID {
		t.Fatalf("find token by access hash: %v %+v", err, found)
	}

	// revoke session
	if err := sessRepo.RevokeSessionByID(ctx, session.ID, now.Add(time.Minute)); err != nil {
		t.Fatalf("revoke session: %v", err)
	}
	revokedSession, err := sessRepo.FindSessionByID(ctx, session.ID)
	if err != nil {
		t.Fatalf("find session: %v", err)
	}
	if revokedSession.RevokedAt == nil {
		t.Fatalf("expected session revoked")
	}

	// revoke all by user
	s2 := &domain.UserSession{UserID: user.ID, CreatedAt: now}
	s3 := &domain.UserSession{UserID: user.ID, CreatedAt: now}
	if err := sessRepo.CreateSession(ctx, s2); err != nil {
		t.Fatalf("create s2: %v", err)
	}
	if err := sessRepo.CreateSession(ctx, s3); err != nil {
		t.Fatalf("create s3: %v", err)
	}
	for i, s := range []*domain.UserSession{s2, s3} {
		tok := &domain.UserSessionToken{
			SessionID:        s.ID,
			AccessTokenHash:  "a" + string(rune('2'+i)),
			RefreshTokenHash: "r" + string(rune('2'+i)),
			AccessExpiresAt:  now.Add(15 * time.Minute),
			RefreshExpiresAt: now.Add(7 * 24 * time.Hour),
			CreatedAt:        now,
		}
		if err := sessRepo.CreateToken(ctx, tok); err != nil {
			t.Fatalf("create token %d: %v", i, err)
		}
	}
	if err := sessRepo.RevokeAllSessionsByUserID(ctx, user.ID, now.Add(2*time.Minute)); err != nil {
		t.Fatalf("revoke all: %v", err)
	}
	got2, _ := sessRepo.FindSessionByID(ctx, s2.ID)
	got3, _ := sessRepo.FindSessionByID(ctx, s3.ID)
	if got2.RevokedAt == nil || got3.RevokedAt == nil {
		t.Fatalf("expected all sessions revoked")
	}
}

func TestUserRepository_ListCount_Filter_Integration(t *testing.T) {
	db := openTestDB(t)
	repo := NewUserRepository(db)
	ctx := context.Background()
	for _, u := range []*domain.User{
		{Username: "alice", DisplayName: "Alice A", PasswordHash: "h", Status: domain.UserStatusActive},
		{Username: "bob", DisplayName: "Bob B", PasswordHash: "h", Status: domain.UserStatusDisabled},
		{Username: "alina", DisplayName: "Alina C", PasswordHash: "h", Status: domain.UserStatusActive},
	} {
		if err := repo.Create(ctx, u); err != nil {
			t.Fatalf("create %s: %v", u.Username, err)
		}
	}
	users, err := repo.List(ctx, domain.ListOptions{Limit: 20, Offset: 0, Q: "ali"})
	if err != nil {
		t.Fatalf("list q: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2, got %d", len(users))
	}
	n, err := repo.Count(ctx, domain.ListOptions{Q: "ali"})
	if err != nil || n != 2 {
		t.Fatalf("count q: %v %d", err, n)
	}
	activeOnly, err := repo.List(ctx, domain.ListOptions{Limit: 20, Offset: 0, Status: string(domain.UserStatusActive)})
	if err != nil || len(activeOnly) != 2 {
		t.Fatalf("list active: %v %d", err, len(activeOnly))
	}
	n, err = repo.Count(ctx, domain.ListOptions{Status: string(domain.UserStatusDisabled)})
	if err != nil || n != 1 {
		t.Fatalf("count disabled: %v %d", err, n)
	}
	users, err = repo.List(ctx, domain.ListOptions{Limit: 20, Offset: 0, Q: "ali", Status: string(domain.UserStatusDisabled)})
	if err != nil || len(users) != 0 {
		t.Fatalf("combined: %v %d", err, len(users))
	}
	n, err = repo.Count(ctx, domain.ListOptions{Q: "ali", Status: string(domain.UserStatusDisabled)})
	if err != nil || n != 0 {
		t.Fatalf("count combined: %v %d", err, n)
	}
}
