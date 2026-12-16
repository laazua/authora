package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/middleware"
	"github.com/authora/backend/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthService interface {
	Login(ctx context.Context, username, password string) (*service.TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (*service.TokenPair, error)
	Logout(ctx context.Context, subject domain.Subject) error
	ChangePassword(ctx context.Context, subject domain.Subject, currentPassword, newPassword string) error
	ListMySessions(ctx context.Context, subject domain.Subject) ([]service.SessionView, error)
	RevokeMySession(ctx context.Context, subject domain.Subject, sessionID string) error
	RevokeOtherSessions(ctx context.Context, subject domain.Subject) (int64, error)
}

type AuthHandler struct {
	auth AuthService
}

func NewAuthHandler(auth AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
}

type tokenResponse struct {
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
	TokenType             string    `json:"token_type"`
}

type meResponse struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Status      string `json:"status"`
}

type UserLookup interface {
	FindByID(ctx context.Context, id string) (*domain.User, error)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	pair, err := h.auth.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, domain.ErrUnauthenticated) {
			writeError(c, http.StatusUnauthorized, "unauthorized", "invalid credentials")
			return
		}
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	writeOK(c, tokenResponse{
		AccessToken:           pair.AccessToken,
		RefreshToken:          pair.RefreshToken,
		AccessTokenExpiresAt:  pair.AccessTokenExpiresAt,
		RefreshTokenExpiresAt: pair.RefreshTokenExpiresAt,
		TokenType:             "Bearer",
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	pair, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, domain.ErrUnauthenticated) {
			writeError(c, http.StatusUnauthorized, "unauthorized", "invalid refresh token")
			return
		}
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	writeOK(c, tokenResponse{
		AccessToken:           pair.AccessToken,
		RefreshToken:          pair.RefreshToken,
		AccessTokenExpiresAt:  pair.AccessTokenExpiresAt,
		RefreshTokenExpiresAt: pair.RefreshTokenExpiresAt,
		TokenType:             "Bearer",
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	if err := h.auth.Logout(c.Request.Context(), *subject); err != nil {
		if errors.Is(err, domain.ErrUnauthenticated) {
			writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	if err := h.auth.ChangePassword(c.Request.Context(), *subject, req.CurrentPassword, req.NewPassword); err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidArgument):
			writeError(c, http.StatusBadRequest, "bad_request", "invalid current password or new password")
			return
		case errors.Is(err, domain.ErrUnauthenticated):
			writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		default:
			writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
			return
		}
	}
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) ListSessions(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	items, err := h.auth.ListMySessions(c.Request.Context(), *subject)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	writeOK(c, items)
}

func (h *AuthHandler) RevokeSession(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	sessionID := c.Param("sessionId")
	if err := h.auth.RevokeMySession(c.Request.Context(), *subject, sessionID); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(c, http.StatusNotFound, "not_found", "session not found")
			return
		case errors.Is(err, domain.ErrInvalidArgument):
			writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
			return
		case errors.Is(err, domain.ErrUnauthenticated):
			writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		default:
			writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
			return
		}
	}
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) RevokeOtherSessions(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	n, err := h.auth.RevokeOtherSessions(c.Request.Context(), *subject)
	if err != nil {
		if errors.Is(err, domain.ErrUnauthenticated) {
			writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	writeOK(c, gin.H{"revoked": n})
}

func (h *AuthHandler) Me(users UserLookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		subject, ok := middleware.SubjectFromContext(c)
		if !ok || subject == nil {
			writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		user, err := users.FindByID(c.Request.Context(), subject.UserID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
				return
			}
			writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
			return
		}
		writeOK(c, meResponse{
			ID:          user.ID,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			Status:      string(user.Status),
		})
	}
}

func writeOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"code": "OK", "message": "success", "data": data})
}

func writeOKWithMeta(c *gin.Context, data any, meta any) {
	c.JSON(http.StatusOK, gin.H{"code": "OK", "message": "success", "data": data, "meta": meta})
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"code": code, "message": message})
}
