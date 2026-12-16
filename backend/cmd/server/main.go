package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/authora/backend/internal/config"
	"github.com/authora/backend/internal/handler"
	"github.com/authora/backend/internal/infrastructure/cache"
	"github.com/authora/backend/internal/infrastructure/database"
	"github.com/authora/backend/internal/infrastructure/security"
	"github.com/authora/backend/internal/middleware"
	"github.com/authora/backend/internal/repository"
	"github.com/authora/backend/internal/server"
	"github.com/authora/backend/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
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

	rdb, err := cache.NewRedis(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		slog.Error("init redis failed", "error", err)
		os.Exit(1)
	}
	defer rdb.Close()

	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	rbacRepo := repository.NewRBACRepository(db)
	credRepo := repository.NewAppCredentialRepository(db)
	hasher := security.NewArgon2Hasher(security.DefaultArgon2Params())

	authSvc := service.NewAuthService(
		userRepo,
		sessionRepo,
		hasher,
		auditRepo,
		security.GenerateOpaqueToken,
		security.HashToken,
		service.DefaultAuthConfig(),
	)
	authHandler := handler.NewAuthHandler(authSvc)
	rbacSvc := service.NewRBACService(rbacRepo)
	rbacHandler := handler.NewRBACHandler(rbacRepo, rbacSvc, auditRepo)
	userSvc := service.NewUserService(userRepo, sessionRepo, auditRepo, hasher)
	userHandler := handler.NewUserHandler(userSvc)
	auditHandler := handler.NewAuditHandler(auditRepo)
	credSvc := service.NewAppCredentialService(credRepo, rbacRepo, hasher, auditRepo, security.GenerateOpaqueToken)
	credHandler := handler.NewAppCredentialHandler(credSvc)
	introspectionHandler := handler.NewIntrospectionHandler(credSvc, authSvc)

	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := server.NewRouter(server.Dependencies{
		DB:                   db,
		Redis:                rdb,
		AuthHandler:          authHandler,
		AuthN:                authSvc.AuthenticateAccessToken,
		UserRepo:             userRepo,
		LoginLimiter:         middleware.RateLimit(cfg.RateLimit.LoginPerMin, time.Minute),
		RefreshLimit:         middleware.RateLimit(cfg.RateLimit.RefreshPerMin, time.Minute),
		IntrospectLimiter:    middleware.RateLimit(cfg.RateLimit.IntrospectPerMin, time.Minute),
		RBACHandler:          rbacHandler,
		UserHandler:          userHandler,
		AuditHandler:         auditHandler,
		AppCredentialHandler: credHandler,
		IntrospectionHandler: introspectionHandler,
		Authorizer:           rbacSvc.Authorize,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("backend listening", "addr", srv.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
	slog.Info("backend stopped")
}
