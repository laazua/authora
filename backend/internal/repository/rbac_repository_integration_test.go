package repository

import (
	"context"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
)

func TestRBACRepository_Integration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	r := NewRBACRepository(db)

	app1 := &domain.Application{Code: "app1", Name: "App1", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	app2 := &domain.Application{Code: "app2", Name: "App2", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateApplication(ctx, app1); err != nil {
		t.Fatalf("create app1: %v", err)
	}
	if err := r.CreateApplication(ctx, app2); err != nil {
		t.Fatalf("create app2: %v", err)
	}
	if err := r.CreateApplication(ctx, &domain.Application{Code: "app1", Name: "Dup", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}); err == nil {
		t.Fatalf("expected uniqueness conflict")
	}
	gotApp, err := r.FindApplicationByCode(ctx, "app1")
	if err != nil || gotApp.ID != app1.ID {
		t.Fatalf("find app: %v", err)
	}

	res1 := &domain.Resource{ApplicationID: app1.ID, Code: "doc", Name: "Doc", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	res2 := &domain.Resource{ApplicationID: app2.ID, Code: "doc", Name: "Doc2", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateResource(ctx, res1); err != nil {
		t.Fatalf("create res1: %v", err)
	}
	if err := r.CreateResource(ctx, res2); err != nil {
		t.Fatalf("create res2: %v", err)
	}

	act := &domain.Action{Code: "read", Name: "Read", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateAction(ctx, act); err != nil {
		t.Fatalf("create action: %v", err)
	}

	perm1 := &domain.Permission{ApplicationID: app1.ID, ResourceID: res1.ID, ActionID: act.ID, CreatedAt: now}
	if err := r.CreatePermission(ctx, perm1); err != nil {
		t.Fatalf("create perm1: %v", err)
	}
	// cross-app binding rejected (resource belongs to app2, perm says app1)
	badPerm := &domain.Permission{ApplicationID: app1.ID, ResourceID: res2.ID, ActionID: act.ID, CreatedAt: now}
	if err := r.CreatePermission(ctx, badPerm); err == nil {
		t.Fatalf("expected cross-app permission rejection")
	}

	role1 := &domain.Role{ApplicationID: app1.ID, Code: "admin", Name: "Admin", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	role2 := &domain.Role{ApplicationID: app2.ID, Code: "admin", Name: "Admin2", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateRole(ctx, role1); err != nil {
		t.Fatalf("create role1: %v", err)
	}
	if err := r.CreateRole(ctx, role2); err != nil {
		t.Fatalf("create role2: %v", err)
	}

	if err := r.BindRolePermission(ctx, &domain.RolePermission{RoleID: role1.ID, PermissionID: perm1.ID, ApplicationID: app1.ID, CreatedAt: now}); err != nil {
		t.Fatalf("bind: %v", err)
	}
	// cross-app binding rejected
	if err := r.BindRolePermission(ctx, &domain.RolePermission{RoleID: role2.ID, PermissionID: perm1.ID, ApplicationID: app2.ID, CreatedAt: now}); err == nil {
		t.Fatalf("expected cross-app role-permission rejection")
	}

	// need a user for assignment
	ur := NewUserRepository(db)
	u := &domain.User{Username: "u1", DisplayName: "U1", PasswordHash: "h", Status: domain.UserStatusActive}
	if err := ur.Create(ctx, u); err != nil {
		t.Fatalf("create user: %v", err)
	}
	asn := &domain.UserRoleAssignment{UserID: u.ID, RoleID: role1.ID, CreatedAt: now}
	if err := r.AssignUserRole(ctx, asn); err != nil {
		t.Fatalf("assign: %v", err)
	}
	found, err := r.FindUserRoleAssignment(ctx, u.ID, role1.ID)
	if err != nil || found.ID == "" {
		t.Fatalf("find assignment: %v", err)
	}

	ok, err := r.HasPermission(ctx, u.ID, "app1", "doc", "read")
	if err != nil || !ok {
		t.Fatalf("expected allow, got ok=%v err=%v", ok, err)
	}
	ok, err = r.HasPermission(ctx, u.ID, "app2", "doc", "read")
	if err != nil || ok {
		t.Fatalf("expected deny cross-app, got ok=%v err=%v", ok, err)
	}
}

func TestRBACRepository_Management_Integration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	r := NewRBACRepository(db)

	app := &domain.Application{Code: "appm", Name: "AppM", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateApplication(ctx, app); err != nil {
		t.Fatalf("create app: %v", err)
	}
	res := &domain.Resource{ApplicationID: app.ID, Code: "doc", Name: "Doc", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateResource(ctx, res); err != nil {
		t.Fatalf("create res: %v", err)
	}
	act := &domain.Action{Code: "write", Name: "Write", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateAction(ctx, act); err != nil {
		t.Fatalf("create action: %v", err)
	}
	role := &domain.Role{ApplicationID: app.ID, Code: "editor", Name: "Editor", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateRole(ctx, role); err != nil {
		t.Fatalf("create role: %v", err)
	}
	perm := &domain.Permission{ApplicationID: app.ID, ResourceID: res.ID, ActionID: act.ID, CreatedAt: now}
	if err := r.CreatePermission(ctx, perm); err != nil {
		t.Fatalf("create perm: %v", err)
	}
	if err := r.BindRolePermission(ctx, &domain.RolePermission{RoleID: role.ID, PermissionID: perm.ID, ApplicationID: app.ID, CreatedAt: now}); err != nil {
		t.Fatalf("bind: %v", err)
	}

	// list
	apps, err := r.ListApplications(ctx, domain.ListOptions{Limit: 10, Offset: 0})
	if err != nil || len(apps) < 1 {
		t.Fatalf("list apps: %v %d", err, len(apps))
	}
	ress, err := r.ListResources(ctx, app.ID, domain.ListOptions{Limit: 10, Offset: 0})
	if err != nil || len(ress) != 1 {
		t.Fatalf("list resources: %v %d", err, len(ress))
	}
	acts, err := r.ListActions(ctx, domain.ListOptions{Limit: 10, Offset: 0})
	if err != nil || len(acts) < 1 {
		t.Fatalf("list actions: %v %d", err, len(acts))
	}
	roles, err := r.ListRoles(ctx, app.ID, domain.ListOptions{Limit: 10, Offset: 0})
	if err != nil || len(roles) != 1 {
		t.Fatalf("list roles: %v %d", err, len(roles))
	}
	perms, err := r.ListPermissions(ctx, app.ID, domain.ListOptions{Limit: 10, Offset: 0})
	if err != nil || len(perms) != 1 {
		t.Fatalf("list perms: %v %d", err, len(perms))
	}

	// update name + disable/enable
	updated, err := r.UpdateRoleName(ctx, role.ID, "Editor2", time.Now().UTC())
	if err != nil || updated.Name != "Editor2" {
		t.Fatalf("update role: %v", err)
	}
	disabled, err := r.SetRoleStatus(ctx, role.ID, domain.RoleStatusOff, time.Now().UTC())
	if err != nil || disabled.Status != domain.RoleStatusOff {
		t.Fatalf("disable role: %v", err)
	}
	enabled, err := r.SetRoleStatus(ctx, role.ID, domain.RoleStatusActive, time.Now().UTC())
	if err != nil || enabled.Status != domain.RoleStatusActive {
		t.Fatalf("enable role: %v", err)
	}

	// bound permission delete conflict
	if err := r.DeletePermission(ctx, perm.ID); err != domain.ErrConflict {
		t.Fatalf("expected conflict, got %v", err)
	}

	// revoke binding (idempotent)
	if err := r.RevokeRolePermission(ctx, role.ID, perm.ID); err != nil {
		t.Fatalf("revoke bind: %v", err)
	}
	if err := r.RevokeRolePermission(ctx, role.ID, perm.ID); err != nil {
		t.Fatalf("revoke bind idempotent: %v", err)
	}

	// delete unbound permission
	if err := r.DeletePermission(ctx, perm.ID); err != nil {
		t.Fatalf("delete perm: %v", err)
	}
	if _, err := r.FindPermissionByID(ctx, perm.ID); err != domain.ErrNotFound {
		t.Fatalf("expected not found, got %v", err)
	}

	// missing target
	if _, err := r.UpdateRoleName(ctx, "00000000-0000-0000-0000-000000000000", "x", now); err != domain.ErrNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestRBACRepository_ListEffectivePermissions_Integration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	r := NewRBACRepository(db)
	ur := NewUserRepository(db)

	u := &domain.User{Username: "u2", DisplayName: "U2", PasswordHash: "h", Status: domain.UserStatusActive}
	if err := ur.Create(ctx, u); err != nil {
		t.Fatalf("create user: %v", err)
	}
	app := &domain.Application{Code: "appx", Name: "AppX", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateApplication(ctx, app); err != nil {
		t.Fatalf("create app: %v", err)
	}
	res := &domain.Resource{ApplicationID: app.ID, Code: "doc", Name: "Doc", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateResource(ctx, res); err != nil {
		t.Fatalf("create res: %v", err)
	}
	act := &domain.Action{Code: "read", Name: "Read", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateAction(ctx, act); err != nil {
		t.Fatalf("create action: %v", err)
	}
	perm := &domain.Permission{ApplicationID: app.ID, ResourceID: res.ID, ActionID: act.ID, CreatedAt: now}
	if err := r.CreatePermission(ctx, perm); err != nil {
		t.Fatalf("create perm: %v", err)
	}
	role := &domain.Role{ApplicationID: app.ID, Code: "r", Name: "R", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateRole(ctx, role); err != nil {
		t.Fatalf("create role: %v", err)
	}
	if err := r.BindRolePermission(ctx, &domain.RolePermission{RoleID: role.ID, PermissionID: perm.ID, ApplicationID: app.ID, CreatedAt: now}); err != nil {
		t.Fatalf("bind: %v", err)
	}
	if err := r.AssignUserRole(ctx, &domain.UserRoleAssignment{UserID: u.ID, RoleID: role.ID, CreatedAt: now}); err != nil {
		t.Fatalf("assign: %v", err)
	}

	got, err := r.ListEffectivePermissions(ctx, u.ID, "appx")
	if err != nil || len(got) != 1 || got[0].ResourceCode != "doc" || got[0].ActionCode != "read" {
		t.Fatalf("unexpected: %v %+v", err, got)
	}
	// unknown app -> empty
	got, err = r.ListEffectivePermissions(ctx, u.ID, "nope")
	if err != nil || len(got) != 0 {
		t.Fatalf("expected empty: %v %+v", err, got)
	}
	// disabled role excluded
	if _, err := r.SetRoleStatus(ctx, role.ID, domain.RoleStatusOff, now); err != nil {
		t.Fatalf("disable role: %v", err)
	}
	got, err = r.ListEffectivePermissions(ctx, u.ID, "appx")
	if err != nil || len(got) != 0 {
		t.Fatalf("expected empty after disable: %v %+v", err, got)
	}
}

func TestRBACRepository_ListApplications_Count_Filter_Integration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	r := NewRBACRepository(db)
	for _, a := range []*domain.Application{
		{Code: "console", Name: "Admin Console", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now},
		{Code: "billing", Name: "Billing App", Status: domain.AppStatusDisabled, CreatedAt: now, UpdatedAt: now},
		{Code: "crm", Name: "CRM Console", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now},
	} {
		if err := r.CreateApplication(ctx, a); err != nil {
			t.Fatalf("create %s: %v", a.Code, err)
		}
	}
	list, err := r.ListApplications(ctx, domain.ListOptions{Limit: 20, Offset: 0, Q: "console"})
	if err != nil || len(list) != 2 {
		t.Fatalf("list q: %v %d", err, len(list))
	}
	n, err := r.CountApplications(ctx, domain.ListOptions{Q: "console"})
	if err != nil || n != 2 {
		t.Fatalf("count q: %v %d", err, n)
	}
	list, err = r.ListApplications(ctx, domain.ListOptions{Limit: 20, Offset: 0, Status: string(domain.AppStatusActive)})
	if err != nil || len(list) != 2 {
		t.Fatalf("list active: %v %d", err, len(list))
	}
	n, err = r.CountApplications(ctx, domain.ListOptions{Status: string(domain.AppStatusDisabled)})
	if err != nil || n != 1 {
		t.Fatalf("count disabled: %v %d", err, n)
	}
	list, err = r.ListApplications(ctx, domain.ListOptions{Limit: 20, Offset: 0, Q: "console", Status: string(domain.AppStatusDisabled)})
	if err != nil || len(list) != 0 {
		t.Fatalf("combined: %v %d", err, len(list))
	}
	n, err = r.CountApplications(ctx, domain.ListOptions{Q: "console", Status: string(domain.AppStatusDisabled)})
	if err != nil || n != 0 {
		t.Fatalf("count combined: %v %d", err, n)
	}
}

func TestRBACRepository_ListCount_ResourcesActionsPermissionsRoles_Integration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	r := NewRBACRepository(db)
	app := &domain.Application{Code: "app1", Name: "App1", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateApplication(ctx, app); err != nil {
		t.Fatalf("app: %v", err)
	}
	res1 := &domain.Resource{ApplicationID: app.ID, Code: "doc", Name: "Doc", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	res2 := &domain.Resource{ApplicationID: app.ID, Code: "user", Name: "User", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateResource(ctx, res1); err != nil {
		t.Fatalf("res1: %v", err)
	}
	if err := r.CreateResource(ctx, res2); err != nil {
		t.Fatalf("res2: %v", err)
	}
	act1 := &domain.Action{Code: "read", Name: "Read", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	act2 := &domain.Action{Code: "write", Name: "Write", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateAction(ctx, act1); err != nil {
		t.Fatalf("act1: %v", err)
	}
	if err := r.CreateAction(ctx, act2); err != nil {
		t.Fatalf("act2: %v", err)
	}
	perm1 := &domain.Permission{ApplicationID: app.ID, ResourceID: res1.ID, ActionID: act1.ID, CreatedAt: now}
	perm2 := &domain.Permission{ApplicationID: app.ID, ResourceID: res2.ID, ActionID: act1.ID, CreatedAt: now}
	if err := r.CreatePermission(ctx, perm1); err != nil {
		t.Fatalf("perm1: %v", err)
	}
	if err := r.CreatePermission(ctx, perm2); err != nil {
		t.Fatalf("perm2: %v", err)
	}
	role1 := &domain.Role{ApplicationID: app.ID, Code: "admin", Name: "Admin", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	role2 := &domain.Role{ApplicationID: app.ID, Code: "viewer", Name: "Viewer", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateRole(ctx, role1); err != nil {
		t.Fatalf("role1: %v", err)
	}
	if err := r.CreateRole(ctx, role2); err != nil {
		t.Fatalf("role2: %v", err)
	}

	if v, err := r.ListResources(ctx, app.ID, domain.ListOptions{Limit: 10, Offset: 0}); err != nil || len(v) != 2 {
		t.Fatalf("resources: %v %d", err, len(v))
	}
	if n, err := r.CountResources(ctx, app.ID, domain.ListOptions{}); err != nil || n != 2 {
		t.Fatalf("count resources: %v %d", err, n)
	}
	if v, err := r.ListActions(ctx, domain.ListOptions{Limit: 10, Offset: 0}); err != nil || len(v) != 2 {
		t.Fatalf("actions: %v %d", err, len(v))
	}
	if n, err := r.CountActions(ctx, domain.ListOptions{}); err != nil || n != 2 {
		t.Fatalf("count actions: %v %d", err, n)
	}
	if v, err := r.ListPermissions(ctx, app.ID, domain.ListOptions{Limit: 10, Offset: 0}); err != nil || len(v) != 2 {
		t.Fatalf("perms: %v %d", err, len(v))
	}
	if n, err := r.CountPermissions(ctx, app.ID, domain.ListOptions{}); err != nil || n != 2 {
		t.Fatalf("count perms: %v %d", err, n)
	}
	if v, err := r.ListRoles(ctx, app.ID, domain.ListOptions{Limit: 10, Offset: 0}); err != nil || len(v) != 2 {
		t.Fatalf("roles: %v %d", err, len(v))
	}
	if n, err := r.CountRoles(ctx, app.ID, domain.ListOptions{}); err != nil || n != 2 {
		t.Fatalf("count roles: %v %d", err, n)
	}
}

func TestRBACRepository_ListCount_RolePermissionsAndUserRoles_Integration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	r := NewRBACRepository(db)
	userRepo := NewUserRepository(db)

	app := &domain.Application{Code: "app1", Name: "App1", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateApplication(ctx, app); err != nil {
		t.Fatalf("app: %v", err)
	}
	res := &domain.Resource{ApplicationID: app.ID, Code: "doc", Name: "Doc", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateResource(ctx, res); err != nil {
		t.Fatalf("res: %v", err)
	}
	act := &domain.Action{Code: "read", Name: "Read", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateAction(ctx, act); err != nil {
		t.Fatalf("act: %v", err)
	}
	perm := &domain.Permission{ApplicationID: app.ID, ResourceID: res.ID, ActionID: act.ID, CreatedAt: now}
	if err := r.CreatePermission(ctx, perm); err != nil {
		t.Fatalf("perm: %v", err)
	}
	role := &domain.Role{ApplicationID: app.ID, Code: "admin", Name: "Admin", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateRole(ctx, role); err != nil {
		t.Fatalf("role: %v", err)
	}
	if err := r.BindRolePermission(ctx, &domain.RolePermission{RoleID: role.ID, PermissionID: perm.ID, ApplicationID: app.ID, CreatedAt: now}); err != nil {
		t.Fatalf("bind: %v", err)
	}

	u := &domain.User{Username: "u1", DisplayName: "U1", PasswordHash: "h", Status: domain.UserStatusActive}
	if err := userRepo.Create(ctx, u); err != nil {
		t.Fatalf("user: %v", err)
	}
	if err := r.AssignUserRole(ctx, &domain.UserRoleAssignment{UserID: u.ID, RoleID: role.ID, CreatedAt: now}); err != nil {
		t.Fatalf("assign: %v", err)
	}

	rps, err := r.ListRolePermissions(ctx, role.ID, domain.ListOptions{Limit: 10, Offset: 0})
	if err != nil || len(rps) != 1 {
		t.Fatalf("rps: %v %d", err, len(rps))
	}
	n, err := r.CountRolePermissions(ctx, role.ID)
	if err != nil || n != 1 {
		t.Fatalf("count rps: %v %d", err, n)
	}
	urs, err := r.ListUserRoleAssignments(ctx, u.ID, domain.ListOptions{Limit: 10, Offset: 0})
	if err != nil || len(urs) != 1 {
		t.Fatalf("urs: %v %d", err, len(urs))
	}
	n, err = r.CountUserRoleAssignments(ctx, u.ID)
	if err != nil || n != 1 {
		t.Fatalf("count urs: %v %d", err, n)
	}
}

func TestRBACRepository_ListResourcesRoles_Filter_Integration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	r := NewRBACRepository(db)
	app := &domain.Application{Code: "app1", Name: "App1", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateApplication(ctx, app); err != nil {
		t.Fatalf("app: %v", err)
	}
	res1 := &domain.Resource{ApplicationID: app.ID, Code: "doc", Name: "Document", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
	res2 := &domain.Resource{ApplicationID: app.ID, Code: "user", Name: "User", Status: domain.ResourceStatusOff, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateResource(ctx, res1); err != nil {
		t.Fatalf("res1: %v", err)
	}
	if err := r.CreateResource(ctx, res2); err != nil {
		t.Fatalf("res2: %v", err)
	}

	v, err := r.ListResources(ctx, app.ID, domain.ListOptions{Limit: 10, Q: "doc"})
	if err != nil || len(v) != 1 || v[0].Code != "doc" {
		t.Fatalf("res q: %v %d", err, len(v))
	}
	n, err := r.CountResources(ctx, app.ID, domain.ListOptions{Q: "doc"})
	if err != nil || n != 1 {
		t.Fatalf("res count q: %v %d", err, n)
	}
	v, err = r.ListResources(ctx, app.ID, domain.ListOptions{Limit: 10, Status: "disabled"})
	if err != nil || len(v) != 1 || v[0].Code != "user" {
		t.Fatalf("res status: %v %d", err, len(v))
	}
	n, err = r.CountResources(ctx, app.ID, domain.ListOptions{Status: "disabled"})
	if err != nil || n != 1 {
		t.Fatalf("res count status: %v %d", err, n)
	}

	role1 := &domain.Role{ApplicationID: app.ID, Code: "admin", Name: "Admin", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
	role2 := &domain.Role{ApplicationID: app.ID, Code: "viewer", Name: "Viewer", Status: domain.RoleStatusOff, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateRole(ctx, role1); err != nil {
		t.Fatalf("role1: %v", err)
	}
	if err := r.CreateRole(ctx, role2); err != nil {
		t.Fatalf("role2: %v", err)
	}

	v2, err := r.ListRoles(ctx, app.ID, domain.ListOptions{Limit: 10, Q: "view"})
	if err != nil || len(v2) != 1 || v2[0].Code != "viewer" {
		t.Fatalf("role q: %v %d", err, len(v2))
	}
	n, err = r.CountRoles(ctx, app.ID, domain.ListOptions{Q: "view"})
	if err != nil || n != 1 {
		t.Fatalf("role count q: %v %d", err, n)
	}
	v2, err = r.ListRoles(ctx, app.ID, domain.ListOptions{Limit: 10, Status: "active"})
	if err != nil || len(v2) != 1 || v2[0].Code != "admin" {
		t.Fatalf("role status: %v %d", err, len(v2))
	}
	n, err = r.CountRoles(ctx, app.ID, domain.ListOptions{Status: "active"})
	if err != nil || n != 1 {
		t.Fatalf("role count status: %v %d", err, n)
	}
}

func TestRBACRepository_ListActions_Filter_Integration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	r := NewRBACRepository(db)
	a1 := &domain.Action{Code: "read", Name: "Read", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
	a2 := &domain.Action{Code: "write", Name: "Write", Status: domain.ActionStatusOff, CreatedAt: now, UpdatedAt: now}
	if err := r.CreateAction(ctx, a1); err != nil {
		t.Fatalf("a1: %v", err)
	}
	if err := r.CreateAction(ctx, a2); err != nil {
		t.Fatalf("a2: %v", err)
	}
	v, err := r.ListActions(ctx, domain.ListOptions{Limit: 10, Q: "rea"})
	if err != nil || len(v) != 1 || v[0].Code != "read" {
		t.Fatalf("q: %v %d", err, len(v))
	}
	n, err := r.CountActions(ctx, domain.ListOptions{Q: "rea"})
	if err != nil || n != 1 {
		t.Fatalf("count q: %v %d", err, n)
	}
	v, err = r.ListActions(ctx, domain.ListOptions{Limit: 10, Status: "disabled"})
	if err != nil || len(v) != 1 || v[0].Code != "write" {
		t.Fatalf("status: %v %d", err, len(v))
	}
	n, err = r.CountActions(ctx, domain.ListOptions{Status: "disabled"})
	if err != nil || n != 1 {
		t.Fatalf("count status: %v %d", err, n)
	}
}
