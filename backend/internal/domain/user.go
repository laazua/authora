package domain

import "time"

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusDisabled UserStatus = "disabled"
)

type User struct {
	ID           string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Username     string     `gorm:"type:varchar(64);uniqueIndex;not null"`
	DisplayName  string     `gorm:"type:varchar(128);not null;default:''"`
	PasswordHash string     `gorm:"type:text;not null"`
	Status       UserStatus `gorm:"type:varchar(32);not null;default:'active'"`
	LastLoginAt  *time.Time
	CreatedAt    time.Time `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null"`
}

func (User) TableName() string { return "users" }

func (u User) IsActive() bool { return u.Status == UserStatusActive }
