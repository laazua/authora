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
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if *username == "" || *password == "" {
		fmt.Fprintln(os.Stderr, "usage: bootstrap -username <name> -password <password> [-display-name <name>]")
		os.Exit(2)
	}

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
	hasher := security.NewArgon2Hasher(security.DefaultArgon2Params())

	hash, err := hasher.Hash(*password)
	if err != nil {
		slog.Error("hash password failed", "error", err)
		os.Exit(1)
	}

	now := time.Now().UTC()
	user := &domain.User{
		Username:     *username,
		DisplayName:  *displayName,
		PasswordHash: hash,
		Status:       domain.UserStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := users.Create(context.Background(), user); err != nil {
		slog.Error("create user failed", "error", err)
		os.Exit(1)
	}

	slog.Info("bootstrap user created", "user_id", user.ID, "username", user.Username)
}
