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

type AuditRecorder interface {
	Record(ctx context.Context, event AuditEvent) error
}
