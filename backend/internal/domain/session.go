package domain

import "time"

type UserSession struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID     string `gorm:"type:uuid;not null;index"`
	RevokedAt  *time.Time
	LastUsedAt *time.Time
	CreatedAt  time.Time `gorm:"not null"`
}

func (UserSession) TableName() string { return "user_sessions" }

func (s UserSession) IsRevoked() bool { return s.RevokedAt != nil }

type UserSessionToken struct {
	ID               string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID        string    `gorm:"type:uuid;not null;index"`
	AccessTokenHash  string    `gorm:"type:text;not null;uniqueIndex"`
	RefreshTokenHash string    `gorm:"type:text;not null;uniqueIndex"`
	AccessExpiresAt  time.Time `gorm:"not null"`
	RefreshExpiresAt time.Time `gorm:"not null"`
	RevokedAt        *time.Time
	RefreshRotatedAt *time.Time
	CreatedAt        time.Time `gorm:"not null"`
}

func (UserSessionToken) TableName() string { return "user_session_tokens" }

func (t UserSessionToken) IsRevoked() bool        { return t.RevokedAt != nil }
func (t UserSessionToken) IsRefreshRotated() bool { return t.RefreshRotatedAt != nil }
func (t UserSessionToken) IsAccessExpired(now time.Time) bool {
	return !now.Before(t.AccessExpiresAt)
}
func (t UserSessionToken) IsRefreshExpired(now time.Time) bool {
	return !now.Before(t.RefreshExpiresAt)
}
