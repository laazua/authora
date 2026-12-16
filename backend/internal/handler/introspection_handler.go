package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/authora/backend/internal/domain"
	"github.com/gin-gonic/gin"
)

type IntrospectionCredentialAuth interface {
	AuthenticateClient(ctx context.Context, clientID, secret string) (*domain.ApplicationCredential, error)
}
type IntrospectionTokenAuth interface {
	AuthenticateAccessToken(ctx context.Context, accessToken string) (*domain.Subject, error)
}

type IntrospectionHandler struct {
	creds IntrospectionCredentialAuth
	auth  IntrospectionTokenAuth
}

func NewIntrospectionHandler(creds IntrospectionCredentialAuth, auth IntrospectionTokenAuth) *IntrospectionHandler {
	return &IntrospectionHandler{creds: creds, auth: auth}
}

type introspectionRequest struct {
	Token string `json:"token"`
}

func (h *IntrospectionHandler) Introspect(c *gin.Context) {
	clientID, secret, ok := c.Request.BasicAuth()
	if !ok || clientID == "" {
		writeError(c, http.StatusUnauthorized, "unauthorized", "invalid client credential")
		return
	}
	if _, err := h.creds.AuthenticateClient(c.Request.Context(), clientID, secret); err != nil {
		if errors.Is(err, domain.ErrUnauthenticated) {
			writeError(c, http.StatusUnauthorized, "unauthorized", "invalid client credential")
			return
		}
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}

	var req introspectionRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Token == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}

	subject, err := h.auth.AuthenticateAccessToken(c.Request.Context(), req.Token)
	if err != nil {
		if errors.Is(err, domain.ErrUnauthenticated) {
			writeOK(c, gin.H{"active": false})
			return
		}
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}

	writeOK(c, gin.H{
		"active":     true,
		"user_id":    subject.UserID,
		"username":   subject.Username,
		"session_id": subject.SessionID,
	})
}
