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

func (r *AuditRepository) List(ctx context.Context, f domain.AuditEventFilter) ([]domain.AuditEventRecord, error) {
	q := r.db.WithContext(ctx).Model(&domain.AuditEventRecord{})
	if f.Action != "" {
		q = q.Where("action = ?", f.Action)
	}
	if f.Outcome != "" {
		q = q.Where("outcome = ?", f.Outcome)
	}
	if f.SubjectUserID != "" {
		q = q.Where("subject_user_id = ?", f.SubjectUserID)
	}
	if f.TargetUserID != "" {
		q = q.Where("target_user_id = ?", f.TargetUserID)
	}
	if f.OccurredFrom != nil {
		q = q.Where("occurred_at >= ?", *f.OccurredFrom)
	}
	if f.OccurredTo != nil {
		q = q.Where("occurred_at <= ?", *f.OccurredTo)
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}
	var out []domain.AuditEventRecord
	err := q.Order("occurred_at desc").Limit(limit).Offset(offset).Find(&out).Error
	return out, err
}

func (r *AuditRepository) Count(ctx context.Context, f domain.AuditEventFilter) (int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.AuditEventRecord{})
	if f.Action != "" {
		q = q.Where("action = ?", f.Action)
	}
	if f.Outcome != "" {
		q = q.Where("outcome = ?", f.Outcome)
	}
	if f.SubjectUserID != "" {
		q = q.Where("subject_user_id = ?", f.SubjectUserID)
	}
	if f.TargetUserID != "" {
		q = q.Where("target_user_id = ?", f.TargetUserID)
	}
	if f.OccurredFrom != nil {
		q = q.Where("occurred_at >= ?", *f.OccurredFrom)
	}
	if f.OccurredTo != nil {
		q = q.Where("occurred_at <= ?", *f.OccurredTo)
	}
	var n int64
	return n, q.Count(&n).Error
}
