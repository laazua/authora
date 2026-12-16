package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/middleware"
	"github.com/authora/backend/internal/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler { return &UserHandler{svc: svc} }

type userResponse struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Status      string `json:"status"`
}

func toUserResponse(u *domain.User) userResponse {
	return userResponse{ID: u.ID, Username: u.Username, DisplayName: u.DisplayName, Status: string(u.Status)}
}

func (h *UserHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	q := strings.TrimSpace(c.Query("q"))
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && status != string(domain.UserStatusActive) && status != string(domain.UserStatusDisabled) {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid status")
		return
	}
	users, total, err := h.svc.List(c.Request.Context(), domain.ListOptions{Limit: limit, Offset: offset, Q: q, Status: status})
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	out := make([]userResponse, 0, len(users))
	for i := range users {
		out = append(out, toUserResponse(&users[i]))
	}
	writeOKWithMeta(c, out, gin.H{"total": total})
}

func (h *UserHandler) Get(c *gin.Context) {
	u, err := h.svc.Get(c.Request.Context(), c.Param("userId"))
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOK(c, toUserResponse(u))
}

func (h *UserHandler) Disable(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	u, err := h.svc.Disable(c.Request.Context(), *subject, c.Param("userId"))
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOK(c, toUserResponse(u))
}

func (h *UserHandler) Enable(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	u, err := h.svc.Enable(c.Request.Context(), *subject, c.Param("userId"))
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOK(c, toUserResponse(u))
}

type createUserRequest struct {
	Username    string `json:"username" binding:"required"`
	DisplayName string `json:"display_name" binding:"required"`
	Password    string `json:"password" binding:"required"`
}

func (h *UserHandler) Create(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	u, err := h.svc.Create(c.Request.Context(), *subject, req.Username, req.DisplayName, req.Password)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"code": "OK", "message": "success", "data": toUserResponse(u)})
}

type resetPasswordRequest struct {
	Password string `json:"password" binding:"required"`
}

func (h *UserHandler) ResetPassword(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	if err := h.svc.ResetPassword(c.Request.Context(), *subject, c.Param("userId"), req.Password); err != nil {
		writeRBACError(c, err)
		return
	}
	writeOK(c, gin.H{"reset": true})
}
