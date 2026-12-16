package repository

import (
	"context"
	"errors"
	"time"

	"github.com/authora/backend/internal/domain"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return domain.ErrConflict
		}
		return err
	}
	return nil
}

func (r *UserRepository) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) UpdateLastLoginAt(ctx context.Context, userID string, at time.Time) error {
	return r.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", userID).Updates(map[string]any{
		"last_login_at": at,
		"updated_at":    at,
	}).Error
}

func (r *UserRepository) List(ctx context.Context, opt domain.ListOptions) ([]domain.User, error) {
	var users []domain.User
	q := r.db.WithContext(ctx).Model(&domain.User{})
	if opt.Q != "" {
		p := likePattern(opt.Q)
		q = q.Where("username ILIKE ? OR display_name ILIKE ?", p, p)
	}
	if opt.Status != "" {
		q = q.Where("status = ?", opt.Status)
	}
	err := q.Order("created_at asc").Limit(opt.Limit).Offset(opt.Offset).Find(&users).Error
	return users, err
}

func (r *UserRepository) Count(ctx context.Context, opt domain.ListOptions) (int64, error) {
	var n int64
	q := r.db.WithContext(ctx).Model(&domain.User{})
	if opt.Q != "" {
		p := likePattern(opt.Q)
		q = q.Where("username ILIKE ? OR display_name ILIKE ?", p, p)
	}
	if opt.Status != "" {
		q = q.Where("status = ?", opt.Status)
	}
	return n, q.Count(&n).Error
}

func (r *UserRepository) UpdateStatus(ctx context.Context, userID string, status domain.UserStatus, at time.Time) (*domain.User, error) {
	tx := r.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", userID).Updates(map[string]any{"status": status, "updated_at": at})
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, domain.ErrNotFound
	}
	return r.FindByID(ctx, userID)
}

func (r *UserRepository) UpdatePasswordHash(ctx context.Context, userID, passwordHash string, at time.Time) error {
	tx := r.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", userID).Updates(map[string]any{"password_hash": passwordHash, "updated_at": at})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
