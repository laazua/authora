package repository

import (
	"context"
	"errors"
	"time"

	"github.com/authora/backend/internal/domain"
	"gorm.io/gorm"
)

type SessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) CreateSession(ctx context.Context, session *domain.UserSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *SessionRepository) FindSessionByID(ctx context.Context, sessionID string) (*domain.UserSession, error) {
	var s domain.UserSession
	err := r.db.WithContext(ctx).Where("id = ?", sessionID).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SessionRepository) RevokeSessionByID(ctx context.Context, sessionID string, at time.Time) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.UserSession{}).
			Where("id = ? AND revoked_at IS NULL", sessionID).
			Update("revoked_at", at).Error; err != nil {
			return err
		}
		return tx.Model(&domain.UserSessionToken{}).
			Where("session_id = ? AND revoked_at IS NULL", sessionID).
			Update("revoked_at", at).Error
	})
}

func (r *SessionRepository) ListActiveByUserID(ctx context.Context, userID string) ([]domain.UserSession, error) {
	var out []domain.UserSession
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Order("created_at desc").
		Find(&out).Error
	return out, err
}

func (r *SessionRepository) RevokeAllSessionsByUserID(ctx context.Context, userID string, at time.Time) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ids []string
		if err := tx.Model(&domain.UserSession{}).
			Where("user_id = ? AND revoked_at IS NULL", userID).
			Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		if err := tx.Model(&domain.UserSession{}).
			Where("id IN ?", ids).
			Update("revoked_at", at).Error; err != nil {
			return err
		}
		return tx.Model(&domain.UserSessionToken{}).
			Where("session_id IN ? AND revoked_at IS NULL", ids).
			Update("revoked_at", at).Error
	})
}

func (r *SessionRepository) RevokeOtherActiveSessionsByUserID(ctx context.Context, userID, exceptSessionID string, at time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ids []string
		q := tx.Model(&domain.UserSession{}).
			Where("user_id = ? AND revoked_at IS NULL", userID)
		if exceptSessionID != "" {
			q = q.Where("id <> ?", exceptSessionID)
		}
		if err := q.Pluck("id", &ids).Error; err != nil {
			return err
		}
		count = int64(len(ids))
		if len(ids) == 0 {
			return nil
		}
		if err := tx.Model(&domain.UserSession{}).
			Where("id IN ?", ids).
			Update("revoked_at", at).Error; err != nil {
			return err
		}
		return tx.Model(&domain.UserSessionToken{}).
			Where("session_id IN ? AND revoked_at IS NULL", ids).
			Update("revoked_at", at).Error
	})
	return count, err
}

func (r *SessionRepository) TouchSession(ctx context.Context, sessionID string, at time.Time) error {
	return r.db.WithContext(ctx).Model(&domain.UserSession{}).
		Where("id = ?", sessionID).
		Update("last_used_at", at).Error
}

func (r *SessionRepository) CreateToken(ctx context.Context, token *domain.UserSessionToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}

func (r *SessionRepository) FindTokenByAccessHash(ctx context.Context, hash string) (*domain.UserSessionToken, error) {
	var t domain.UserSessionToken
	err := r.db.WithContext(ctx).Where("access_token_hash = ?", hash).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *SessionRepository) FindTokenByRefreshHash(ctx context.Context, hash string) (*domain.UserSessionToken, error) {
	var t domain.UserSessionToken
	err := r.db.WithContext(ctx).Where("refresh_token_hash = ?", hash).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *SessionRepository) RevokeTokensBySessionID(ctx context.Context, sessionID string, at time.Time) error {
	return r.db.WithContext(ctx).Model(&domain.UserSessionToken{}).
		Where("session_id = ? AND revoked_at IS NULL", sessionID).
		Update("revoked_at", at).Error
}

func (r *SessionRepository) RotateRefreshToken(ctx context.Context, oldTokenID string, rotatedAt time.Time, newToken *domain.UserSessionToken) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&domain.UserSessionToken{}).
			Where("id = ? AND revoked_at IS NULL AND refresh_rotated_at IS NULL", oldTokenID).
			Update("refresh_rotated_at", rotatedAt)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.ErrConflict
		}
		return tx.Create(newToken).Error
	})
}
