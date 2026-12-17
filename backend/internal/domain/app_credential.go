package domain

import (
	"context"
	"time"
)

type AppCredentialStatus string

const (
	AppCredentialActive   AppCredentialStatus = "active"
	AppCredentialDisabled AppCredentialStatus = "disabled"
	AppCredentialRevoked  AppCredentialStatus = "revoked"
)

type ApplicationCredential struct {
	ID            string              `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ApplicationID string              `gorm:"type:uuid;not null;index" json:"application_id"`
	ClientID      string              `gorm:"type:varchar(64);not null;uniqueIndex" json:"client_id"`
	Name          *string             `gorm:"type:varchar(128)" json:"name,omitempty"`
	Description   *string             `gorm:"type:text" json:"description,omitempty"`
	SecretHash    string              `gorm:"type:text;not null" json:"-"`
	Status        AppCredentialStatus `gorm:"type:varchar(32);not null" json:"status"`
	CreatedAt     time.Time           `gorm:"not null" json:"created_at"`
	UpdatedAt     time.Time           `gorm:"not null" json:"updated_at"`
	RevokedAt     *time.Time          `json:"revoked_at,omitempty"`
	LastUsedAt    *time.Time          `json:"last_used_at,omitempty"`
}

func (ApplicationCredential) TableName() string { return "application_credentials" }

func (c ApplicationCredential) IsActive() bool { return c.Status == AppCredentialActive }

type AppCredentialRepository interface {
	Create(ctx context.Context, c *ApplicationCredential) error
	FindByID(ctx context.Context, id string) (*ApplicationCredential, error)
	FindByClientID(ctx context.Context, clientID string) (*ApplicationCredential, error)
	ListByApplicationID(ctx context.Context, appID string, opt ListOptions) ([]ApplicationCredential, error)
	CountByApplicationID(ctx context.Context, appID string, opt ListOptions) (int64, error)
	UpdateSecretHash(ctx context.Context, id string, secretHash string, at time.Time) (*ApplicationCredential, error)
	UpdateStatus(ctx context.Context, id string, status AppCredentialStatus, at time.Time) (*ApplicationCredential, error)
	TouchLastUsedAt(ctx context.Context, id string, at time.Time) error
}
