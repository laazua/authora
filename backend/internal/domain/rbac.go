package domain

import (
	"context"
	"time"
)

type AppStatus string
type ResourceStatus string
type ActionStatus string
type RoleStatus string

const (
	AppStatusActive      AppStatus      = "active"
	AppStatusDisabled    AppStatus      = "disabled"
	ResourceStatusActive ResourceStatus = "active"
	ResourceStatusOff    ResourceStatus = "disabled"
	ActionStatusActive   ActionStatus   = "active"
	ActionStatusOff      ActionStatus   = "disabled"
	RoleStatusActive     RoleStatus     = "active"
	RoleStatusOff        RoleStatus     = "disabled"
)

type Application struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Code      string    `gorm:"type:varchar(64);uniqueIndex;not null"`
	Name      string    `gorm:"type:varchar(128);not null"`
	Status    AppStatus `gorm:"type:varchar(32);not null;default:'active'"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

func (Application) TableName() string { return "applications" }

type Resource struct {
	ID            string         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ApplicationID string         `gorm:"type:uuid;not null;index"`
	Code          string         `gorm:"type:varchar(64);not null"`
	Name          string         `gorm:"type:varchar(128);not null"`
	Status        ResourceStatus `gorm:"type:varchar(32);not null;default:'active'"`
	CreatedAt     time.Time      `gorm:"not null"`
	UpdatedAt     time.Time      `gorm:"not null"`
}

func (Resource) TableName() string { return "resources" }

type Action struct {
	ID        string       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Code      string       `gorm:"type:varchar(64);uniqueIndex;not null"`
	Name      string       `gorm:"type:varchar(128);not null"`
	Status    ActionStatus `gorm:"type:varchar(32);not null;default:'active'"`
	CreatedAt time.Time    `gorm:"not null"`
	UpdatedAt time.Time    `gorm:"not null"`
}

func (Action) TableName() string { return "actions" }

type Permission struct {
	ID            string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ApplicationID string    `gorm:"type:uuid;not null;index"`
	ResourceID    string    `gorm:"type:uuid;not null"`
	ActionID      string    `gorm:"type:uuid;not null"`
	CreatedAt     time.Time `gorm:"not null"`
}

func (Permission) TableName() string { return "permissions" }

type Role struct {
	ID            string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ApplicationID string     `gorm:"type:uuid;not null;index"`
	Code          string     `gorm:"type:varchar(64);not null"`
	Name          string     `gorm:"type:varchar(128);not null"`
	Status        RoleStatus `gorm:"type:varchar(32);not null;default:'active'"`
	CreatedAt     time.Time  `gorm:"not null"`
	UpdatedAt     time.Time  `gorm:"not null"`
}

func (Role) TableName() string { return "roles" }

type RolePermission struct {
	RoleID        string    `gorm:"type:uuid;primaryKey"`
	PermissionID  string    `gorm:"type:uuid;primaryKey"`
	ApplicationID string    `gorm:"type:uuid;not null"`
	CreatedAt     time.Time `gorm:"not null"`
}

func (RolePermission) TableName() string { return "role_permissions" }

type UserRoleAssignment struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index"`
	RoleID    string    `gorm:"type:uuid;not null;index"`
	CreatedAt time.Time `gorm:"not null"`
}

func (UserRoleAssignment) TableName() string { return "user_role_assignments" }

type ListOptions struct {
	Limit  int
	Offset int
	Q      string
	Status string
}

type PermissionCode struct {
	ResourceCode string `json:"resource_code"`
	ActionCode   string `json:"action_code"`
}

type RBACRepository interface {
	CreateApplication(ctx context.Context, app *Application) error
	FindApplicationByCode(ctx context.Context, code string) (*Application, error)
	FindApplicationByID(ctx context.Context, id string) (*Application, error)
	ListApplications(ctx context.Context, opt ListOptions) ([]Application, error)
	CountApplications(ctx context.Context, opt ListOptions) (int64, error)
	UpdateApplicationName(ctx context.Context, id, name string, at time.Time) (*Application, error)
	SetApplicationStatus(ctx context.Context, id string, status AppStatus, at time.Time) (*Application, error)

	CreateResource(ctx context.Context, r *Resource) error
	FindResourceByAppAndCode(ctx context.Context, appID, code string) (*Resource, error)
	FindResourceByID(ctx context.Context, id string) (*Resource, error)
	ListResources(ctx context.Context, appID string, opt ListOptions) ([]Resource, error)
	CountResources(ctx context.Context, appID string, opt ListOptions) (int64, error)
	UpdateResourceName(ctx context.Context, id, name string, at time.Time) (*Resource, error)
	SetResourceStatus(ctx context.Context, id string, status ResourceStatus, at time.Time) (*Resource, error)

	CreateAction(ctx context.Context, a *Action) error
	FindActionByCode(ctx context.Context, code string) (*Action, error)
	FindActionByID(ctx context.Context, id string) (*Action, error)
	ListActions(ctx context.Context, opt ListOptions) ([]Action, error)
	CountActions(ctx context.Context, opt ListOptions) (int64, error)
	UpdateActionName(ctx context.Context, id, name string, at time.Time) (*Action, error)
	SetActionStatus(ctx context.Context, id string, status ActionStatus, at time.Time) (*Action, error)

	CreatePermission(ctx context.Context, p *Permission) error
	FindPermissionByID(ctx context.Context, id string) (*Permission, error)
	FindPermissionByAppResourceAction(ctx context.Context, appID, resourceID, actionID string) (*Permission, error)
	ListPermissions(ctx context.Context, appID string, opt ListOptions) ([]Permission, error)
	CountPermissions(ctx context.Context, appID string, opt ListOptions) (int64, error)
	DeletePermission(ctx context.Context, id string) error

	CreateRole(ctx context.Context, role *Role) error
	FindRoleByID(ctx context.Context, id string) (*Role, error)
	FindRoleByAppAndCode(ctx context.Context, appID, code string) (*Role, error)
	ListRoles(ctx context.Context, appID string, opt ListOptions) ([]Role, error)
	CountRoles(ctx context.Context, appID string, opt ListOptions) (int64, error)
	UpdateRoleName(ctx context.Context, id, name string, at time.Time) (*Role, error)
	SetRoleStatus(ctx context.Context, id string, status RoleStatus, at time.Time) (*Role, error)

	BindRolePermission(ctx context.Context, rp *RolePermission) error
	FindRolePermission(ctx context.Context, roleID, permissionID string) (*RolePermission, error)
	ListRolePermissions(ctx context.Context, roleID string, opt ListOptions) ([]RolePermission, error)
	CountRolePermissions(ctx context.Context, roleID string) (int64, error)
	RevokeRolePermission(ctx context.Context, roleID, permissionID string) error

	AssignUserRole(ctx context.Context, a *UserRoleAssignment) error
	FindUserRoleAssignment(ctx context.Context, userID, roleID string) (*UserRoleAssignment, error)
	ListUserRoleAssignments(ctx context.Context, userID string, opt ListOptions) ([]UserRoleAssignment, error)
	CountUserRoleAssignments(ctx context.Context, userID string) (int64, error)
	RevokeUserRole(ctx context.Context, userID, roleID string) error

	HasPermission(ctx context.Context, userID, appCode, resourceCode, actionCode string) (bool, error)
	ListEffectivePermissions(ctx context.Context, userID, appCode string) ([]PermissionCode, error)
}
