package domain

import (
	"context"
	"time"
)

type Subject struct {
	UserID    string
	Username  string
	SessionID string
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByUsername(ctx context.Context, username string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
	UpdateLastLoginAt(ctx context.Context, userID string, at time.Time) error
	List(ctx context.Context, opt ListOptions) ([]User, error)
	UpdateStatus(ctx context.Context, userID string, status UserStatus, at time.Time) (*User, error)
	UpdatePasswordHash(ctx context.Context, userID, passwordHash string, at time.Time) error
}

type SessionRepository interface {
	CreateSession(ctx context.Context, session *UserSession) error
	FindSessionByID(ctx context.Context, sessionID string) (*UserSession, error)
	ListActiveByUserID(ctx context.Context, userID string) ([]UserSession, error)
	RevokeSessionByID(ctx context.Context, sessionID string, at time.Time) error
	RevokeAllSessionsByUserID(ctx context.Context, userID string, at time.Time) error
	RevokeOtherActiveSessionsByUserID(ctx context.Context, userID, exceptSessionID string, at time.Time) (int64, error)
	TouchSession(ctx context.Context, sessionID string, at time.Time) error

	CreateToken(ctx context.Context, token *UserSessionToken) error
	FindTokenByAccessHash(ctx context.Context, hash string) (*UserSessionToken, error)
	FindTokenByRefreshHash(ctx context.Context, hash string) (*UserSessionToken, error)
	RevokeTokensBySessionID(ctx context.Context, sessionID string, at time.Time) error
	RotateRefreshToken(ctx context.Context, oldTokenID string, rotatedAt time.Time, newToken *UserSessionToken) error
}
