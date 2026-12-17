package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

type AppCredentialService interface {
	Create(ctx context.Context, subject domain.Subject, appID string, name string, description *string) (*domain.ApplicationCredential, string, error)
	List(ctx context.Context, appID string, opt domain.ListOptions) ([]domain.ApplicationCredential, int64, error)
	Disable(ctx context.Context, subject domain.Subject, appID, credID string) (*domain.ApplicationCredential, error)
	Revoke(ctx context.Context, subject domain.Subject, appID, credID string) (*domain.ApplicationCredential, error)
	Rotate(ctx context.Context, subject domain.Subject, appID, credID string) (*domain.ApplicationCredential, string, error)
}

type AppCredentialHandler struct {
	svc AppCredentialService
}

func NewAppCredentialHandler(svc AppCredentialService) *AppCredentialHandler {
	return &AppCredentialHandler{svc: svc}
}

type credentialMeta struct {
	ID            string  `json:"id"`
	ApplicationID string  `json:"application_id"`
	ClientID      string  `json:"client_id"`
	Name          *string `json:"name,omitempty"`
	Description   *string `json:"description,omitempty"`
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
	RevokedAt     *string `json:"revoked_at,omitempty"`
	LastUsedAt    *string `json:"last_used_at,omitempty"`
}

func toCredentialMeta(c *domain.ApplicationCredential) credentialMeta {
	var revoked *string
	if c.RevokedAt != nil {
		s := c.RevokedAt.UTC().Format(timeRFC3339)
		revoked = &s
	}
	var lastUsed *string
	if c.LastUsedAt != nil {
		s := c.LastUsedAt.UTC().Format(timeRFC3339)
		lastUsed = &s
	}
	return credentialMeta{ID: c.ID, ApplicationID: c.ApplicationID, ClientID: c.ClientID, Name: c.Name, Description: c.Description, Status: string(c.Status), CreatedAt: c.CreatedAt.UTC().Format(timeRFC3339), UpdatedAt: c.UpdatedAt.UTC().Format(timeRFC3339), RevokedAt: revoked, LastUsedAt: lastUsed}
}

const timeRFC3339 = "2006-01-02T15:04:05Z07:00"

func parsePage(c *gin.Context) (int, int) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

type createCredentialRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (h *AppCredentialHandler) Create(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	var req createCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	appID := c.Param("appId")
	cred, secret, err := h.svc.Create(c.Request.Context(), *subject, appID, req.Name, req.Description)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	writeOK(c, gin.H{"credential": toCredentialMeta(cred), "client_secret": secret})
}

func (h *AppCredentialHandler) List(c *gin.Context) {
	appID := c.Param("appId")
	limit, offset := parsePage(c)
	q := strings.TrimSpace(c.Query("q"))
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && status != string(domain.AppCredentialActive) && status != string(domain.AppCredentialDisabled) && status != string(domain.AppCredentialRevoked) {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid status")
		return
	}
	items, total, err := h.svc.List(c.Request.Context(), appID, domain.ListOptions{Limit: limit, Offset: offset, Q: q, Status: status})
	if err != nil {
		h.writeErr(c, err)
		return
	}
	out := make([]credentialMeta, 0, len(items))
	for i := range items {
		out = append(out, toCredentialMeta(&items[i]))
	}
	writeOKWithMeta(c, out, gin.H{"total": total})
}

func (h *AppCredentialHandler) Disable(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	cred, err := h.svc.Disable(c.Request.Context(), *subject, c.Param("appId"), c.Param("credId"))
	if err != nil {
		h.writeErr(c, err)
		return
	}
	writeOK(c, toCredentialMeta(cred))
}

func (h *AppCredentialHandler) Revoke(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	cred, err := h.svc.Revoke(c.Request.Context(), *subject, c.Param("appId"), c.Param("credId"))
	if err != nil {
		h.writeErr(c, err)
		return
	}
	writeOK(c, toCredentialMeta(cred))
}

func (h *AppCredentialHandler) Rotate(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	cred, secret, err := h.svc.Rotate(c.Request.Context(), *subject, c.Param("appId"), c.Param("credId"))
	if err != nil {
		h.writeErr(c, err)
		return
	}
	writeOK(c, gin.H{"credential": toCredentialMeta(cred), "client_secret": secret})
}

func (h *AppCredentialHandler) writeErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(c, http.StatusNotFound, "not_found", "not found")
	case errors.Is(err, domain.ErrInvalidArgument):
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
	case errors.Is(err, domain.ErrConflict):
		writeError(c, http.StatusConflict, "conflict", "conflict")
	default:
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
	}
}
