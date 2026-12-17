package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

type RBACRepo interface {
	CreateApplication(ctx context.Context, app *domain.Application) error
	FindApplicationByID(ctx context.Context, id string) (*domain.Application, error)
	ListApplications(ctx context.Context, opt domain.ListOptions) ([]domain.Application, error)
	CountApplications(ctx context.Context, opt domain.ListOptions) (int64, error)
	UpdateApplicationName(ctx context.Context, id, name string, at time.Time) (*domain.Application, error)
	SetApplicationStatus(ctx context.Context, id string, status domain.AppStatus, at time.Time) (*domain.Application, error)

	CreateResource(ctx context.Context, r *domain.Resource) error
	FindResourceByID(ctx context.Context, id string) (*domain.Resource, error)
	ListResources(ctx context.Context, appID string, opt domain.ListOptions) ([]domain.Resource, error)
	CountResources(ctx context.Context, appID string, opt domain.ListOptions) (int64, error)
	UpdateResourceName(ctx context.Context, id, name string, at time.Time) (*domain.Resource, error)
	SetResourceStatus(ctx context.Context, id string, status domain.ResourceStatus, at time.Time) (*domain.Resource, error)

	CreateAction(ctx context.Context, a *domain.Action) error
	FindActionByID(ctx context.Context, id string) (*domain.Action, error)
	ListActions(ctx context.Context, opt domain.ListOptions) ([]domain.Action, error)
	CountActions(ctx context.Context, opt domain.ListOptions) (int64, error)
	UpdateActionName(ctx context.Context, id, name string, at time.Time) (*domain.Action, error)
	SetActionStatus(ctx context.Context, id string, status domain.ActionStatus, at time.Time) (*domain.Action, error)

	CreatePermission(ctx context.Context, p *domain.Permission) error
	FindPermissionByID(ctx context.Context, id string) (*domain.Permission, error)
	FindPermissionByAppResourceAction(ctx context.Context, appID, resourceID, actionID string) (*domain.Permission, error)
	ListPermissions(ctx context.Context, appID string, opt domain.ListOptions) ([]domain.Permission, error)
	CountPermissions(ctx context.Context, appID string, opt domain.ListOptions) (int64, error)
	DeletePermission(ctx context.Context, id string) error

	CreateRole(ctx context.Context, role *domain.Role) error
	FindRoleByID(ctx context.Context, id string) (*domain.Role, error)
	ListRoles(ctx context.Context, appID string, opt domain.ListOptions) ([]domain.Role, error)
	CountRoles(ctx context.Context, appID string, opt domain.ListOptions) (int64, error)
	UpdateRoleName(ctx context.Context, id, name string, at time.Time) (*domain.Role, error)
	SetRoleStatus(ctx context.Context, id string, status domain.RoleStatus, at time.Time) (*domain.Role, error)

	BindRolePermission(ctx context.Context, rp *domain.RolePermission) error
	FindRolePermission(ctx context.Context, roleID, permissionID string) (*domain.RolePermission, error)
	ListRolePermissions(ctx context.Context, roleID string, opt domain.ListOptions) ([]domain.RolePermission, error)
	CountRolePermissions(ctx context.Context, roleID string) (int64, error)
	RevokeRolePermission(ctx context.Context, roleID, permissionID string) error

	AssignUserRole(ctx context.Context, a *domain.UserRoleAssignment) error
	FindUserRoleAssignment(ctx context.Context, userID, roleID string) (*domain.UserRoleAssignment, error)
	ListUserRoleAssignments(ctx context.Context, userID string, opt domain.ListOptions) ([]domain.UserRoleAssignment, error)
	CountUserRoleAssignments(ctx context.Context, userID string) (int64, error)
	RevokeUserRole(ctx context.Context, userID, roleID string) error
}
type RBACAuthorizer interface {
	Authorize(ctx context.Context, subject domain.Subject, appCode, resourceCode, actionCode string) (bool, error)
	ListMyPermissions(ctx context.Context, subject domain.Subject, appCode string) ([]domain.PermissionCode, error)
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

func listOpts(c *gin.Context) domain.ListOptions {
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
	return domain.ListOptions{Limit: limit, Offset: offset, Q: strings.TrimSpace(c.Query("q")), Status: strings.TrimSpace(c.Query("status"))}
}

func bodyCodeName(c *gin.Context) (string, string, bool) {
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return "", "", false
	}
	code, name := body["code"], body["name"]
	if code == "" || name == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return "", "", false
	}
	return code, name, true
}
func bodyName(c *gin.Context) (string, bool) {
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return "", false
	}
	name := body["name"]
	if name == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return "", false
	}
	return name, true
}

func (h *RBACHandler) CreateApplication(c *gin.Context) {
	code, name, ok := bodyCodeName(c)
	if !ok {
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
func (h *RBACHandler) ListApplications(c *gin.Context) {
	opt := listOpts(c)
	if opt.Status != "" && opt.Status != string(domain.AppStatusActive) && opt.Status != string(domain.AppStatusDisabled) {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid status")
		return
	}
	v, err := h.repo.ListApplications(c.Request.Context(), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	total, err := h.repo.CountApplications(c.Request.Context(), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOKWithMeta(c, v, gin.H{"total": total})
}
func (h *RBACHandler) GetApplication(c *gin.Context) {
	v, err := h.repo.FindApplicationByID(c.Request.Context(), c.Param("appId"))
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOK(c, v)
}
func (h *RBACHandler) UpdateApplication(c *gin.Context) {
	name, ok := bodyName(c)
	if !ok {
		return
	}
	v, err := h.repo.UpdateApplicationName(c.Request.Context(), c.Param("appId"), name, h.now())
	if err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "application.update", "application", v.ID, "success")
	writeOK(c, v)
}
func (h *RBACHandler) DisableApplication(c *gin.Context) {
	h.setApplicationStatus(c, domain.AppStatusDisabled, "application.disable")
}
func (h *RBACHandler) EnableApplication(c *gin.Context) {
	h.setApplicationStatus(c, domain.AppStatusActive, "application.enable")
}
func (h *RBACHandler) setApplicationStatus(c *gin.Context, status domain.AppStatus, action string) {
	v, err := h.repo.SetApplicationStatus(c.Request.Context(), c.Param("appId"), status, h.now())
	if err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, action, "application", v.ID, "success")
	writeOK(c, v)
}

func (h *RBACHandler) CreateResource(c *gin.Context) {
	code, name, ok := bodyCodeName(c)
	if !ok {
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
func (h *RBACHandler) ListResources(c *gin.Context) {
	opt := listOpts(c)
	if opt.Status != "" && opt.Status != string(domain.ResourceStatusActive) && opt.Status != string(domain.ResourceStatusOff) {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid status")
		return
	}
	v, err := h.repo.ListResources(c.Request.Context(), c.Param("appId"), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	total, err := h.repo.CountResources(c.Request.Context(), c.Param("appId"), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOKWithMeta(c, v, gin.H{"total": total})
}
func (h *RBACHandler) GetResource(c *gin.Context) {
	v, err := h.repo.FindResourceByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOK(c, v)
}
func (h *RBACHandler) UpdateResource(c *gin.Context) {
	name, ok := bodyName(c)
	if !ok {
		return
	}
	v, err := h.repo.UpdateResourceName(c.Request.Context(), c.Param("id"), name, h.now())
	if err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "resource.update", "resource", v.ID, "success")
	writeOK(c, v)
}
func (h *RBACHandler) DisableResource(c *gin.Context) {
	h.setResourceStatus(c, domain.ResourceStatusOff, "resource.disable")
}
func (h *RBACHandler) EnableResource(c *gin.Context) {
	h.setResourceStatus(c, domain.ResourceStatusActive, "resource.enable")
}
func (h *RBACHandler) setResourceStatus(c *gin.Context, status domain.ResourceStatus, action string) {
	v, err := h.repo.SetResourceStatus(c.Request.Context(), c.Param("id"), status, h.now())
	if err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, action, "resource", v.ID, "success")
	writeOK(c, v)
}

func (h *RBACHandler) CreateAction(c *gin.Context) {
	code, name, ok := bodyCodeName(c)
	if !ok {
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
func (h *RBACHandler) ListActions(c *gin.Context) {
	opt := listOpts(c)
	if opt.Status != "" && opt.Status != string(domain.ActionStatusActive) && opt.Status != string(domain.ActionStatusOff) {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid status")
		return
	}
	v, err := h.repo.ListActions(c.Request.Context(), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	total, err := h.repo.CountActions(c.Request.Context(), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOKWithMeta(c, v, gin.H{"total": total})
}
func (h *RBACHandler) GetAction(c *gin.Context) {
	v, err := h.repo.FindActionByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOK(c, v)
}
func (h *RBACHandler) UpdateAction(c *gin.Context) {
	name, ok := bodyName(c)
	if !ok {
		return
	}
	v, err := h.repo.UpdateActionName(c.Request.Context(), c.Param("id"), name, h.now())
	if err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "action.update", "action", v.ID, "success")
	writeOK(c, v)
}
func (h *RBACHandler) DisableAction(c *gin.Context) {
	h.setActionStatus(c, domain.ActionStatusOff, "action.disable")
}
func (h *RBACHandler) EnableAction(c *gin.Context) {
	h.setActionStatus(c, domain.ActionStatusActive, "action.enable")
}
func (h *RBACHandler) setActionStatus(c *gin.Context, status domain.ActionStatus, action string) {
	v, err := h.repo.SetActionStatus(c.Request.Context(), c.Param("id"), status, h.now())
	if err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, action, "action", v.ID, "success")
	writeOK(c, v)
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
func (h *RBACHandler) ListPermissions(c *gin.Context) {
	opt := listOpts(c)
	v, err := h.repo.ListPermissions(c.Request.Context(), c.Param("appId"), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	total, err := h.repo.CountPermissions(c.Request.Context(), c.Param("appId"), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOKWithMeta(c, v, gin.H{"total": total})
}
func (h *RBACHandler) GetPermission(c *gin.Context) {
	v, err := h.repo.FindPermissionByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOK(c, v)
}
func (h *RBACHandler) DeletePermission(c *gin.Context) {
	id := c.Param("id")
	if err := h.repo.DeletePermission(c.Request.Context(), id); err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "permission.delete", "permission", id, "success")
	c.JSON(http.StatusOK, gin.H{"code": "OK", "message": "success", "data": gin.H{"deleted": true}})
}

func (h *RBACHandler) CreateRole(c *gin.Context) {
	code, name, ok := bodyCodeName(c)
	if !ok {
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
func (h *RBACHandler) ListRoles(c *gin.Context) {
	opt := listOpts(c)
	if opt.Status != "" && opt.Status != string(domain.RoleStatusActive) && opt.Status != string(domain.RoleStatusOff) {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid status")
		return
	}
	v, err := h.repo.ListRoles(c.Request.Context(), c.Param("appId"), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	total, err := h.repo.CountRoles(c.Request.Context(), c.Param("appId"), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOKWithMeta(c, v, gin.H{"total": total})
}
func (h *RBACHandler) GetRole(c *gin.Context) {
	v, err := h.repo.FindRoleByID(c.Request.Context(), c.Param("roleId"))
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOK(c, v)
}
func (h *RBACHandler) UpdateRole(c *gin.Context) {
	name, ok := bodyName(c)
	if !ok {
		return
	}
	v, err := h.repo.UpdateRoleName(c.Request.Context(), c.Param("roleId"), name, h.now())
	if err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "role.update", "role", v.ID, "success")
	writeOK(c, v)
}
func (h *RBACHandler) DisableRole(c *gin.Context) {
	h.setRoleStatus(c, domain.RoleStatusOff, "role.disable")
}
func (h *RBACHandler) EnableRole(c *gin.Context) {
	h.setRoleStatus(c, domain.RoleStatusActive, "role.enable")
}
func (h *RBACHandler) setRoleStatus(c *gin.Context, status domain.RoleStatus, action string) {
	v, err := h.repo.SetRoleStatus(c.Request.Context(), c.Param("roleId"), status, h.now())
	if err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, action, "role", v.ID, "success")
	writeOK(c, v)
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
	// idempotent: existing binding returns success
	if existing, err := h.repo.FindRolePermission(c.Request.Context(), role.ID, permissionID); err == nil {
		writeOK(c, existing)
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
func (h *RBACHandler) ListRolePermissions(c *gin.Context) {
	opt := listOpts(c)
	v, err := h.repo.ListRolePermissions(c.Request.Context(), c.Param("roleId"), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	total, err := h.repo.CountRolePermissions(c.Request.Context(), c.Param("roleId"))
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOKWithMeta(c, v, gin.H{"total": total})
}
func (h *RBACHandler) RevokeRolePermission(c *gin.Context) {
	roleID, permissionID := c.Param("roleId"), c.Param("permissionId")
	if _, err := h.repo.FindRoleByID(c.Request.Context(), roleID); err != nil {
		writeRBACError(c, err)
		return
	}
	if err := h.repo.RevokeRolePermission(c.Request.Context(), roleID, permissionID); err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "role_permission.revoke", "role_permission", roleID+":"+permissionID, "success")
	c.Status(http.StatusNoContent)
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
	if _, err := h.repo.FindRoleByID(c.Request.Context(), roleID); err != nil {
		writeRBACError(c, err)
		return
	}
	// idempotent: existing assignment returns success
	if existing, err := h.repo.FindUserRoleAssignment(c.Request.Context(), c.Param("userId"), roleID); err == nil {
		writeOK(c, existing)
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
func (h *RBACHandler) ListUserRoles(c *gin.Context) {
	opt := listOpts(c)
	v, err := h.repo.ListUserRoleAssignments(c.Request.Context(), c.Param("userId"), opt)
	if err != nil {
		writeRBACError(c, err)
		return
	}
	total, err := h.repo.CountUserRoleAssignments(c.Request.Context(), c.Param("userId"))
	if err != nil {
		writeRBACError(c, err)
		return
	}
	writeOKWithMeta(c, v, gin.H{"total": total})
}
func (h *RBACHandler) RevokeUserRole(c *gin.Context) {
	userID, roleID := c.Param("userId"), c.Param("roleId")
	if err := h.repo.RevokeUserRole(c.Request.Context(), userID, roleID); err != nil {
		writeRBACError(c, err)
		return
	}
	h.auditRBAC(c, "user_role.revoke", "user_role_assignment", userID+":"+roleID, "success")
	c.Status(http.StatusNoContent)
}

func (h *RBACHandler) ListMyPermissions(c *gin.Context) {
	subject, ok := middleware.SubjectFromContext(c)
	if !ok || subject == nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	appCode := c.Query("app_code")
	if appCode == "" {
		writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
		return
	}
	perms, err := h.authz.ListMyPermissions(c.Request.Context(), *subject, appCode)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidArgument) {
			writeError(c, http.StatusBadRequest, "bad_request", "invalid request")
			return
		}
		writeError(c, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	writeOK(c, gin.H{"app_code": appCode, "permissions": perms})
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
	case errors.Is(err, domain.ErrConflict):
		writeError(c, http.StatusConflict, "conflict", "conflict")
	default:
		// uniqueness/conflict -> 409
		writeError(c, http.StatusConflict, "conflict", "conflict")
	}
}
