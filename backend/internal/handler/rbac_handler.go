package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

type RBACRepo interface {
	CreateApplication(ctx context.Context, app *domain.Application) error
	FindApplicationByID(ctx context.Context, id string) (*domain.Application, error)
	CreateResource(ctx context.Context, r *domain.Resource) error
	CreateAction(ctx context.Context, a *domain.Action) error
	CreatePermission(ctx context.Context, p *domain.Permission) error
	CreateRole(ctx context.Context, role *domain.Role) error
	FindRoleByID(ctx context.Context, id string) (*domain.Role, error)
	BindRolePermission(ctx context.Context, rp *domain.RolePermission) error
	AssignUserRole(ctx context.Context, a *domain.UserRoleAssignment) error
}
type RBACAuthorizer interface {
	Authorize(ctx context.Context, subject domain.Subject, appCode, resourceCode, actionCode string) (bool, error)
}

type RBACHandler struct {
	repo  RBACRepo
	authz RBACAuthorizer
	audit domain.AuditRecorder
	now   func() time.Time
}

func NewRBACHandler(repo RBACRepo, authz RBACAuthorizer, audit domain.AuditRecorder) *RBACHandler {
	return &RBACHandler{repo: repo, authz: authz, audit: audit, now: func() time.Time { return time.Now().UTC() }}
}

func (h *RBACHandler) CreateApplication(c *gin.Context) {
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	code, name := body["code"], body["name"]
	if code == "" || name == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	now := h.now()
	app := &domain.Application{Code: code, Name: name, Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := h.repo.CreateApplication(c.Request.Context(), app); err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "application.create", "application", app.ID, "success")
	writeOK(c, app)
}

func (h *RBACHandler) CreateResource(c *gin.Context) {
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	code, name := body["code"], body["name"]
	if code == "" || name == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	now := h.now()
	res := &domain.Resource{ApplicationID: c.Param("appId"), Code: code, Name: name, Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := h.repo.CreateResource(c.Request.Context(), res); err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "resource.create", "resource", res.ID, "success")
	writeOK(c, res)
}

func (h *RBACHandler) CreateAction(c *gin.Context) {
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	code, name := body["code"], body["name"]
	if code == "" || name == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	now := h.now()
	a := &domain.Action{Code: code, Name: name, Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := h.repo.CreateAction(c.Request.Context(), a); err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "action.create", "action", a.ID, "success")
	writeOK(c, a)
}

func (h *RBACHandler) CreatePermission(c *gin.Context) {
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	resourceID, actionID := body["resource_id"], body["action_id"]
	if resourceID == "" || actionID == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	p := &domain.Permission{ApplicationID: c.Param("appId"), ResourceID: resourceID, ActionID: actionID, CreatedAt: h.now()}
	if err := h.repo.CreatePermission(c.Request.Context(), p); err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "permission.create", "permission", p.ID, "success")
	writeOK(c, p)
}

func (h *RBACHandler) CreateRole(c *gin.Context) {
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	code, name := body["code"], body["name"]
	if code == "" || name == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	now := h.now()
	role := &domain.Role{ApplicationID: c.Param("appId"), Code: code, Name: name, Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := h.repo.CreateRole(c.Request.Context(), role); err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "role.create", "role", role.ID, "success")
	writeOK(c, role)
}

func (h *RBACHandler) BindRolePermission(c *gin.Context) {
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	permissionID := body["permission_id"]
	if permissionID == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	role, err := h.repo.FindRoleByID(c.Request.Context(), c.Param("roleId"))
	if err != nil {
		writeRBACError(c, err)
		return
	}
	rp := &domain.RolePermission{RoleID: role.ID, PermissionID: permissionID, ApplicationID: role.ApplicationID, CreatedAt: h.now()}
	if err := h.repo.BindRolePermission(c.Request.Context(), rp); err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "role_permission.bind", "role_permission", role.ID+":"+permissionID, "success")
	writeOK(c, rp)
}

func (h *RBACHandler) AssignUserRole(c *gin.Context) {
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	roleID := body["role_id"]
	if roleID == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	// ensure role exists
	if _, err := h.repo.FindRoleByID(c.Request.Context(), roleID); err != nil {
		writeRBACError(c, err)
		return
	}
	a := &domain.UserRoleAssignment{UserID: c.Param("userId"), RoleID: roleID, CreatedAt: h.now()}
	if err := h.repo.AssignUserRole(c.Request.Context(), a); err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "user_role.assign", "user_role_assignment", a.ID, "success")
	writeOK(c, a)
}

func (h *RBACHandler) Check(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	appCode, resourceCode, actionCode := body["app_code"], body["resource_code"], body["action_code"]
	if appCode == "" || resourceCode == "" || actionCode == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	allowed, err := h.authz.Authorize(c.Request.Context(), *subject, appCode, resourceCode, actionCode)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	writeOK(c, gin.H{"allowed": allowed})
}

func (h *RBACHandler) auditRBAC(c *gin.Context, action, targetType, targetID, outcome string) {
	subject, _ := middleware.SubjectFromContext(c)
	ev := domain.AuditEvent{Action: domain.AuditAction(action), Outcome: domain.AuditOutcome(outcome), Detail: targetType, OccurredAt: h.now()}
	if subject != nil {
		ev.SubjectUserID = subject.UserID
	}
	// store target id in TargetUserID only when it's a user; otherwise keep in detail
	if targetType == "user_role_assignment" {
		ev.TargetUserID = c.Param("userId")
	} else {
		ev.Detail = targetType + ":" + targetID
	}
	_ = h.audit.Record(c.Request.Context(), ev)
}

func writeRBACError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(c, http.StatusNotFound, "not_found", "not found")
	case errors.Is(err, domain.ErrInvalidArgument):
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
	default:
		// uniqueness/conflict -> 409
		writeError(c, http.StatusConflict, "conflict", "conflict")
	}
}
