package repository

import (
	"context"
	"errors"

	"github.com/authora/backend/internal/domain"
	"gorm.io/gorm"
)

type RBACRepository struct {
	db *gorm.DB
}

func NewRBACRepository(db *gorm.DB) *RBACRepository { return &RBACRepository{db: db} }

func isNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }

func (r *RBACRepository) CreateApplication(ctx context.Context, app *domain.Application) error {
	return r.db.WithContext(ctx).Create(app).Error
}
func (r *RBACRepository) FindApplicationByCode(ctx context.Context, code string) (*domain.Application, error) {
	var v domain.Application
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}
func (r *RBACRepository) FindApplicationByID(ctx context.Context, id string) (*domain.Application, error) {
	var v domain.Application
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *RBACRepository) CreateResource(ctx context.Context, res *domain.Resource) error {
	return r.db.WithContext(ctx).Create(res).Error
}
func (r *RBACRepository) FindResourceByAppAndCode(ctx context.Context, appID, code string) (*domain.Resource, error) {
	var v domain.Resource
	err := r.db.WithContext(ctx).Where("application_id = ? AND code = ?", appID, code).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}
func (r *RBACRepository) FindResourceByID(ctx context.Context, id string) (*domain.Resource, error) {
	var v domain.Resource
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *RBACRepository) CreateAction(ctx context.Context, a *domain.Action) error {
	return r.db.WithContext(ctx).Create(a).Error
}
func (r *RBACRepository) FindActionByCode(ctx context.Context, code string) (*domain.Action, error) {
	var v domain.Action
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}
func (r *RBACRepository) FindActionByID(ctx context.Context, id string) (*domain.Action, error) {
	var v domain.Action
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *RBACRepository) CreatePermission(ctx context.Context, p *domain.Permission) error {
	// ensure resource belongs to same app
	var res domain.Resource
	if err := r.db.WithContext(ctx).Where("id = ? AND application_id = ?", p.ResourceID, p.ApplicationID).First(&res).Error; err != nil {
		if isNotFound(err) {
			return domain.ErrInvalidArgument
		}
		return err
	}
	return r.db.WithContext(ctx).Create(p).Error
}
func (r *RBACRepository) FindPermissionByID(ctx context.Context, id string) (*domain.Permission, error) {
	var v domain.Permission
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}
func (r *RBACRepository) FindPermissionByAppResourceAction(ctx context.Context, appID, resourceID, actionID string) (*domain.Permission, error) {
	var v domain.Permission
	err := r.db.WithContext(ctx).Where("application_id = ? AND resource_id = ? AND action_id = ?", appID, resourceID, actionID).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *RBACRepository) CreateRole(ctx context.Context, role *domain.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}
func (r *RBACRepository) FindRoleByID(ctx context.Context, id string) (*domain.Role, error) {
	var v domain.Role
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}
func (r *RBACRepository) FindRoleByAppAndCode(ctx context.Context, appID, code string) (*domain.Role, error) {
	var v domain.Role
	err := r.db.WithContext(ctx).Where("application_id = ? AND code = ?", appID, code).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *RBACRepository) BindRolePermission(ctx context.Context, rp *domain.RolePermission) error {
	var role domain.Role
	if err := r.db.WithContext(ctx).Where("id = ? AND application_id = ?", rp.RoleID, rp.ApplicationID).First(&role).Error; err != nil {
		if isNotFound(err) {
			return domain.ErrInvalidArgument
		}
		return err
	}
	var perm domain.Permission
	if err := r.db.WithContext(ctx).Where("id = ? AND application_id = ?", rp.PermissionID, rp.ApplicationID).First(&perm).Error; err != nil {
		if isNotFound(err) {
			return domain.ErrInvalidArgument
		}
		return err
	}
	return r.db.WithContext(ctx).Create(rp).Error
}
func (r *RBACRepository) FindRolePermission(ctx context.Context, roleID, permissionID string) (*domain.RolePermission, error) {
	var v domain.RolePermission
	err := r.db.WithContext(ctx).Where("role_id = ? AND permission_id = ?", roleID, permissionID).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *RBACRepository) AssignUserRole(ctx context.Context, a *domain.UserRoleAssignment) error {
	return r.db.WithContext(ctx).Create(a).Error
}
func (r *RBACRepository) FindUserRoleAssignment(ctx context.Context, userID, roleID string) (*domain.UserRoleAssignment, error) {
	var v domain.UserRoleAssignment
	err := r.db.WithContext(ctx).Where("user_id = ? AND role_id = ?", userID, roleID).First(&v).Error
	if isNotFound(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *RBACRepository) HasPermission(ctx context.Context, userID, appCode, resourceCode, actionCode string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("user_role_assignments ura").
		Joins("JOIN roles r ON r.id = ura.role_id AND r.status = 'active'").
		Joins("JOIN applications a ON a.id = r.application_id AND a.status = 'active'").
		Joins("JOIN role_permissions rp ON rp.role_id = r.id AND rp.application_id = a.id").
		Joins("JOIN permissions p ON p.id = rp.permission_id AND p.application_id = a.id").
		Joins("JOIN resources res ON res.id = p.resource_id AND res.application_id = a.id AND res.status = 'active'").
		Joins("JOIN actions act ON act.id = p.action_id AND act.status = 'active'").
		Where("ura.user_id = ? AND a.code = ? AND res.code = ? AND act.code = ?", userID, appCode, resourceCode, actionCode).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
