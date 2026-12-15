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
