package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/authora/backend/internal/domain"
	"github.com/gin-gonic/gin"
)

type AuditQuery interface {
	List(ctx context.Context, f domain.AuditEventFilter) ([]domain.AuditEventRecord, error)
	Count(ctx context.Context, f domain.AuditEventFilter) (int64, error)
}

type AuditHandler struct {
	repo AuditQuery
}

func NewAuditHandler(repo AuditQuery) *AuditHandler { return &AuditHandler{repo: repo} }

func (h *AuditHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	f := domain.AuditEventFilter{
		Action:        c.Query("action"),
		Outcome:       c.Query("outcome"),
		SubjectUserID: c.Query("subject_user_id"),
		TargetUserID:  c.Query("target_user_id"),
		Limit:         limit,
		Offset:        offset,
	}
	if v := c.Query("occurred_from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			writeError(c, http.StatusBadRequest, "bad_request", "invalid occurred_from")
			return
		}
		f.OccurredFrom = &t
	}
	if v := c.Query("occurred_to"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			writeError(c, http.StatusBadRequest, "bad_request", "invalid occurred_to")
			return
		}
		f.OccurredTo = &t
	}
	events, err := h.repo.List(c.Request.Context(), f)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	total, err := h.repo.Count(c.Request.Context(), f)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	writeOKWithMeta(c, events, gin.H{"total": total})
}
