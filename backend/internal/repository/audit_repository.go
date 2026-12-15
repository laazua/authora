package repository

import (
	"context"

	"github.com/authora/backend/internal/domain"
	"gorm.io/gorm"
)

type AuditRepository struct {
	db *gorm.DB
}

func NewAuditRepository(db *gorm.DB) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) Record(ctx context.Context, event domain.AuditEvent) error {
	row := map[string]any{
		"action":      event.Action,
		"outcome":     event.Outcome,
		"detail":      event.Detail,
		"occurred_at": event.OccurredAt,
	}
	if event.SubjectUserID != "" {
		row["subject_user_id"] = event.SubjectUserID
	}
	if event.TargetUserID != "" {
		row["target_user_id"] = event.TargetUserID
	}
	if event.SessionID != "" {
		row["session_id"] = event.SessionID
	}
	return r.db.WithContext(ctx).Table("audit_events").Create(row).Error
}
