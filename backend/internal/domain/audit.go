package domain

import (
	"context"
	"time"
)

type AuditAction string
type AuditOutcome string

const (
	AuditActionLogin                AuditAction = "login"
	AuditActionLogout               AuditAction = "logout"
	AuditActionRefresh              AuditAction = "refresh"
	AuditActionRefreshReuseDetected AuditAction = "refresh_reuse_detected"
	AuditActionSessionRevoked       AuditAction = "session_revoked"

	AuditOutcomeSuccess AuditOutcome = "success"
	AuditOutcomeFailure AuditOutcome = "failure"
)

type AuditEvent struct {
	Action        AuditAction
	Outcome       AuditOutcome
	SubjectUserID string
	TargetUserID  string
	SessionID     string
	Detail        string
	OccurredAt    time.Time
}

type AuditEventRecord struct {
	ID            string       `json:"id" gorm:"type:uuid"`
	Action        AuditAction  `json:"action"`
	Outcome       AuditOutcome `json:"outcome"`
	SubjectUserID *string      `json:"subject_user_id,omitempty"`
	TargetUserID  *string      `json:"target_user_id,omitempty"`
	SessionID     *string      `json:"session_id,omitempty"`
	Detail        string       `json:"detail"`
	OccurredAt    time.Time    `json:"occurred_at"`
}

func (AuditEventRecord) TableName() string { return "audit_events" }

type AuditEventFilter struct {
	Action        string
	Outcome       string
	SubjectUserID string
	TargetUserID  string
	OccurredFrom  *time.Time
	OccurredTo    *time.Time
	Limit         int
	Offset        int
}

type AuditRecorder interface {
	Record(ctx context.Context, event AuditEvent) error
}
