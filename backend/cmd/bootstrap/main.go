package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/authora/backend/internal/config"
	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/infrastructure/database"
	"github.com/authora/backend/internal/infrastructure/security"
	"github.com/authora/backend/internal/repository"
)

func main() {
	username := flag.String("username", "", "username for the bootstrap user")
	password := flag.String("password", "", "password for the bootstrap user")
	displayName := flag.String("display-name", "", "display name for the bootstrap user")
	seedRBAC := flag.Bool("seed-rbac-admin", false, "seed system authora RBAC and assign admin role to user")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config failed", "error", err)
		os.Exit(1)
	}
	db, err := database.NewPostgres(cfg.DB.DSN())
	if err != nil {
		slog.Error("init postgres failed", "error", err)
		os.Exit(1)
	}
	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("get postgres handle failed", "error", err)
		os.Exit(1)
	}
	defer sqlDB.Close()

	users := repository.NewUserRepository(db)
	rbac := repository.NewRBACRepository(db)
	ctx := context.Background()
	now := time.Now().UTC()

	var user *domain.User
	if *username != "" && *password != "" {
		hasher := security.NewArgon2Hasher(security.DefaultArgon2Params())
		hash, err := hasher.Hash(*password)
		if err != nil {
			slog.Error("hash password failed", "error", err)
			os.Exit(1)
		}
		user = &domain.User{Username: *username, DisplayName: *displayName, PasswordHash: hash, Status: domain.UserStatusActive, CreatedAt: now, UpdatedAt: now}
		if err := users.Create(ctx, user); err != nil {
			slog.Error("create user failed", "error", err)
			os.Exit(1)
		}
		slog.Info("bootstrap user created", "user_id", user.ID, "username", user.Username)
	} else if *username != "" {
		user, err = users.FindByUsername(ctx, *username)
		if err != nil {
			slog.Error("find user failed", "error", err)
			os.Exit(1)
		}
	}

	if *seedRBAC {
		if user == nil {
			fmt.Fprintln(os.Stderr, "seed-rbac-admin requires -username (and optionally -password to create user)")
			os.Exit(2)
		}
		if err := seedRBACAdmin(ctx, rbac, user.ID, now); err != nil {
			slog.Error("seed rbac failed", "error", err)
			os.Exit(1)
		}
		slog.Info("rbac admin seeded", "user_id", user.ID, "username", user.Username)
	}

	if !*seedRBAC && (*username == "" || *password == "") {
		fmt.Fprintln(os.Stderr, "usage: bootstrap -username <name> -password <password> [-display-name <name>] [-seed-rbac-admin]")
		os.Exit(2)
	}
}

func seedRBACAdmin(ctx context.Context, rbac *repository.RBACRepository, userID string, now time.Time) error {
	app, err := rbac.FindApplicationByCode(ctx, "authora")
	if err != nil {
		app = &domain.Application{Code: "authora", Name: "Authora", Status: domain.AppStatusActive, CreatedAt: now, UpdatedAt: now}
		if err := rbac.CreateApplication(ctx, app); err != nil {
			return err
		}
	}
	res, err := rbac.FindResourceByAppAndCode(ctx, app.ID, "rbac")
	if err != nil {
		res = &domain.Resource{ApplicationID: app.ID, Code: "rbac", Name: "RBAC", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
		if err := rbac.CreateResource(ctx, res); err != nil {
			return err
		}
	}
	act, err := rbac.FindActionByCode(ctx, "manage")
	if err != nil {
		act = &domain.Action{Code: "manage", Name: "Manage", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
		if err := rbac.CreateAction(ctx, act); err != nil {
			return err
		}
	}
	perm, err := rbac.FindPermissionByAppResourceAction(ctx, app.ID, res.ID, act.ID)
	if err != nil {
		perm = &domain.Permission{ApplicationID: app.ID, ResourceID: res.ID, ActionID: act.ID, CreatedAt: now}
		if err := rbac.CreatePermission(ctx, perm); err != nil {
			return err
		}
	}
	role, err := rbac.FindRoleByAppAndCode(ctx, app.ID, "admin")
	if err != nil {
		role = &domain.Role{ApplicationID: app.ID, Code: "admin", Name: "Admin", Status: domain.RoleStatusActive, CreatedAt: now, UpdatedAt: now}
		if err := rbac.CreateRole(ctx, role); err != nil {
			return err
		}
	}
	if _, err := rbac.FindRolePermission(ctx, role.ID, perm.ID); err != nil {
		if err := rbac.BindRolePermission(ctx, &domain.RolePermission{RoleID: role.ID, PermissionID: perm.ID, ApplicationID: app.ID, CreatedAt: now}); err != nil {
			return err
		}
	}
	if _, err := rbac.FindUserRoleAssignment(ctx, userID, role.ID); err != nil {
		if err := rbac.AssignUserRole(ctx, &domain.UserRoleAssignment{UserID: userID, RoleID: role.ID, CreatedAt: now}); err != nil {
			return err
		}
	}

	userRes, err := rbac.FindResourceByAppAndCode(ctx, app.ID, "user")
	if err != nil {
		userRes = &domain.Resource{ApplicationID: app.ID, Code: "user", Name: "User", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
		if err := rbac.CreateResource(ctx, userRes); err != nil {
			return err
		}
	}
	userPerm, err := rbac.FindPermissionByAppResourceAction(ctx, app.ID, userRes.ID, act.ID)
	if err != nil {
		userPerm = &domain.Permission{ApplicationID: app.ID, ResourceID: userRes.ID, ActionID: act.ID, CreatedAt: now}
		if err := rbac.CreatePermission(ctx, userPerm); err != nil {
			return err
		}
	}
	if _, err := rbac.FindRolePermission(ctx, role.ID, userPerm.ID); err != nil {
		if err := rbac.BindRolePermission(ctx, &domain.RolePermission{RoleID: role.ID, PermissionID: userPerm.ID, ApplicationID: app.ID, CreatedAt: now}); err != nil {
			return err
		}
	}

	auditRes, err := rbac.FindResourceByAppAndCode(ctx, app.ID, "audit")
	if err != nil {
		auditRes = &domain.Resource{ApplicationID: app.ID, Code: "audit", Name: "Audit", Status: domain.ResourceStatusActive, CreatedAt: now, UpdatedAt: now}
		if err := rbac.CreateResource(ctx, auditRes); err != nil {
			return err
		}
	}
	readAct, err := rbac.FindActionByCode(ctx, "read")
	if err != nil {
		readAct = &domain.Action{Code: "read", Name: "Read", Status: domain.ActionStatusActive, CreatedAt: now, UpdatedAt: now}
		if err := rbac.CreateAction(ctx, readAct); err != nil {
			return err
		}
	}
	auditPerm, err := rbac.FindPermissionByAppResourceAction(ctx, app.ID, auditRes.ID, readAct.ID)
	if err != nil {
		auditPerm = &domain.Permission{ApplicationID: app.ID, ResourceID: auditRes.ID, ActionID: readAct.ID, CreatedAt: now}
		if err := rbac.CreatePermission(ctx, auditPerm); err != nil {
			return err
		}
	}
	if _, err := rbac.FindRolePermission(ctx, role.ID, auditPerm.ID); err != nil {
		if err := rbac.BindRolePermission(ctx, &domain.RolePermission{RoleID: role.ID, PermissionID: auditPerm.ID, ApplicationID: app.ID, CreatedAt: now}); err != nil {
			return err
		}
	}
	return nil
}
