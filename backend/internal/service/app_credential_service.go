package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/authora/backend/internal/domain"
)

type AppCredentialService struct {
	repo     domain.AppCredentialRepository
	apps     ApplicationLookup
	hasher   domain.PasswordHasher
	audit    domain.AuditRecorder
	generate TokenGenerator
	now      func() time.Time
}

type ApplicationLookup interface {
	FindApplicationByID(ctx context.Context, id string) (*domain.Application, error)
}

func NewAppCredentialService(repo domain.AppCredentialRepository, apps ApplicationLookup, hasher domain.PasswordHasher, audit domain.AuditRecorder, generate TokenGenerator) *AppCredentialService {
	return &AppCredentialService{repo: repo, apps: apps, hasher: hasher, audit: audit, generate: generate, now: func() time.Time { return time.Now().UTC() }}
}

func (s *AppCredentialService) Create(ctx context.Context, subject domain.Subject, appID string, name string, description *string) (*domain.ApplicationCredential, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, "", domain.ErrInvalidArgument
	}
	if _, err := s.apps.FindApplicationByID(ctx, appID); err != nil {
		return nil, "", err
	}
	now := s.now()
	clientID, err := s.generate(16)
	if err != nil {
		return nil, "", err
	}
	secret, err := s.generate(32)
	if err != nil {
		return nil, "", err
	}
	hash, err := s.hasher.Hash(secret)
	if err != nil {
		return nil, "", err
	}
	cred := &domain.ApplicationCredential{ApplicationID: appID, ClientID: clientID, Name: &name, Description: description, SecretHash: hash, Status: domain.AppCredentialActive, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.Create(ctx, cred); err != nil {
		return nil, "", err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditAction("app_credential.create"), Outcome: domain.AuditOutcomeSuccess, SubjectUserID: subject.UserID, Detail: appID, OccurredAt: now})
	return cred, secret, nil
}

func (s *AppCredentialService) List(ctx context.Context, appID string, limit, offset int) ([]domain.ApplicationCredential, int64, error) {
	if _, err := s.apps.FindApplicationByID(ctx, appID); err != nil {
		return nil, 0, err
	}
	items, err := s.repo.ListByApplicationID(ctx, appID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.CountByApplicationID(ctx, appID)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *AppCredentialService) Disable(ctx context.Context, subject domain.Subject, appID, credID string) (*domain.ApplicationCredential, error) {
	cred, err := s.owned(ctx, appID, credID)
	if err != nil {
		return nil, err
	}
	if cred.Status == domain.AppCredentialDisabled {
		return cred, nil
	}
	now := s.now()
	updated, err := s.repo.UpdateStatus(ctx, cred.ID, domain.AppCredentialDisabled, now)
	if err != nil {
		return nil, err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditAction("app_credential.disable"), Outcome: domain.AuditOutcomeSuccess, SubjectUserID: subject.UserID, Detail: cred.ID, OccurredAt: now})
	return updated, nil
}

func (s *AppCredentialService) Revoke(ctx context.Context, subject domain.Subject, appID, credID string) (*domain.ApplicationCredential, error) {
	cred, err := s.owned(ctx, appID, credID)
	if err != nil {
		return nil, err
	}
	if cred.Status == domain.AppCredentialRevoked {
		return cred, nil
	}
	now := s.now()
	updated, err := s.repo.UpdateStatus(ctx, cred.ID, domain.AppCredentialRevoked, now)
	if err != nil {
		return nil, err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditAction("app_credential.revoke"), Outcome: domain.AuditOutcomeSuccess, SubjectUserID: subject.UserID, Detail: cred.ID, OccurredAt: now})
	return updated, nil
}

func (s *AppCredentialService) Rotate(ctx context.Context, subject domain.Subject, appID, credID string) (*domain.ApplicationCredential, string, error) {
	cred, err := s.owned(ctx, appID, credID)
	if err != nil {
		return nil, "", err
	}
	if cred.Status == domain.AppCredentialRevoked {
		return nil, "", domain.ErrInvalidArgument
	}
	secret, err := s.generate(32)
	if err != nil {
		return nil, "", err
	}
	hash, err := s.hasher.Hash(secret)
	if err != nil {
		return nil, "", err
	}
	now := s.now()
	updated, err := s.repo.UpdateSecretHash(ctx, cred.ID, hash, now)
	if err != nil {
		return nil, "", err
	}
	_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditAction("app_credential.rotate"), Outcome: domain.AuditOutcomeSuccess, SubjectUserID: subject.UserID, Detail: cred.ID, OccurredAt: now})
	return updated, secret, nil
}

func (s *AppCredentialService) AuthenticateClient(ctx context.Context, clientID, secret string) (*domain.ApplicationCredential, error) {
	cred, err := s.repo.FindByClientID(ctx, clientID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrUnauthenticated
		}
		return nil, err
	}
	if !cred.IsActive() {
		return nil, domain.ErrUnauthenticated
	}
	ok, err := s.hasher.Verify(secret, cred.SecretHash)
	if err != nil {
		return nil, err
	}
	if !ok {
		_ = s.audit.Record(ctx, domain.AuditEvent{Action: domain.AuditAction("app_credential.auth"), Outcome: domain.AuditOutcomeFailure, Detail: cred.ClientID, OccurredAt: s.now()})
		return nil, domain.ErrUnauthenticated
	}
	now := s.now()
	if err := s.repo.TouchLastUsedAt(ctx, cred.ID, now); err != nil {
		return nil, err
	}
	cred.LastUsedAt = &now
	return cred, nil
}

func (s *AppCredentialService) owned(ctx context.Context, appID, credID string) (*domain.ApplicationCredential, error) {
	cred, err := s.repo.FindByID(ctx, credID)
	if err != nil {
		return nil, err
	}
	if cred.ApplicationID != appID {
		return nil, domain.ErrNotFound
	}
	// ensure app exists
	if _, err := s.apps.FindApplicationByID(ctx, appID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return cred, nil
}
