package repository

import (
	"context"
	"errors"
	"time"

	"github.com/authora/backend/internal/domain"
	"gorm.io/gorm"
)

type AppCredentialRepository struct {
	db *gorm.DB
}

func NewAppCredentialRepository(db *gorm.DB) *AppCredentialRepository {
	return &AppCredentialRepository{db: db}
}

func (r *AppCredentialRepository) Create(ctx context.Context, c *domain.ApplicationCredential) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *AppCredentialRepository) FindByID(ctx context.Context, id string) (*domain.ApplicationCredential, error) {
	var c domain.ApplicationCredential
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *AppCredentialRepository) FindByClientID(ctx context.Context, clientID string) (*domain.ApplicationCredential, error) {
	var c domain.ApplicationCredential
	err := r.db.WithContext(ctx).Where("client_id = ?", clientID).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *AppCredentialRepository) ListByApplicationID(ctx context.Context, appID string, opt domain.ListOptions) ([]domain.ApplicationCredential, error) {
	var out []domain.ApplicationCredential
	q := r.db.WithContext(ctx).Model(&domain.ApplicationCredential{}).Where("application_id = ?", appID)
	if opt.Q != "" {
		p := likePattern(opt.Q)
		q = q.Where("name ILIKE ? OR client_id ILIKE ?", p, p)
	}
	if opt.Status != "" {
		q = q.Where("status = ?", opt.Status)
	}
	q = q.Order("created_at desc")
	if opt.Limit > 0 {
		q = q.Limit(opt.Limit)
	}
	if opt.Offset > 0 {
		q = q.Offset(opt.Offset)
	}
	err := q.Find(&out).Error
	return out, err
}

func (r *AppCredentialRepository) CountByApplicationID(ctx context.Context, appID string, opt domain.ListOptions) (int64, error) {
	var n int64
	q := r.db.WithContext(ctx).Model(&domain.ApplicationCredential{}).Where("application_id = ?", appID)
	if opt.Q != "" {
		p := likePattern(opt.Q)
		q = q.Where("name ILIKE ? OR client_id ILIKE ?", p, p)
	}
	if opt.Status != "" {
		q = q.Where("status = ?", opt.Status)
	}
	err := q.Count(&n).Error
	return n, err
}

func (r *AppCredentialRepository) UpdateSecretHash(ctx context.Context, id string, secretHash string, at time.Time) (*domain.ApplicationCredential, error) {
	res := r.db.WithContext(ctx).Model(&domain.ApplicationCredential{}).
		Where("id = ? AND status <> ?", id, domain.AppCredentialRevoked).
		Updates(map[string]any{"secret_hash": secretHash, "updated_at": at, "status": domain.AppCredentialActive, "revoked_at": nil})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return r.FindByID(ctx, id)
	}
	return r.FindByID(ctx, id)
}

func (r *AppCredentialRepository) UpdateStatus(ctx context.Context, id string, status domain.AppCredentialStatus, at time.Time) (*domain.ApplicationCredential, error) {
	updates := map[string]any{"status": status, "updated_at": at}
	if status == domain.AppCredentialRevoked {
		updates["revoked_at"] = at
	}
	res := r.db.WithContext(ctx).Model(&domain.ApplicationCredential{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, domain.ErrNotFound
	}
	return r.FindByID(ctx, id)
}

func (r *AppCredentialRepository) TouchLastUsedAt(ctx context.Context, id string, at time.Time) error {
	return r.db.WithContext(ctx).Model(&domain.ApplicationCredential{}).Where("id = ?", id).Update("last_used_at", at).Error
}
