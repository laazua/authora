package server

import (
	"context"
	"net/http"
	"time"

	"github.com/authora/backend/internal/domain"
	"github.com/authora/backend/internal/handler"
	"github.com/authora/backend/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Dependencies struct {
	DB           *gorm.DB
	Redis        *redis.Client
	AuthHandler  *handler.AuthHandler
	AuthN        func(ctx context.Context, accessToken string) (*domain.Subject, error)
	UserRepo     handler.UserLookup
	LoginLimiter gin.HandlerFunc
	RefreshLimit gin.HandlerFunc
}

// NewRouter builds the HTTP router with baseline routes.
func NewRouter(deps Dependencies) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		sqlDB, err := deps.DB.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready"})
			return
		}
		if err := sqlDB.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready"})
			return
		}
		if err := deps.Redis.Ping(ctx).Err(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	v1 := r.Group("/api/v1")
	auth := v1.Group("/auth")
	{
		login := auth.Group("")
		if deps.LoginLimiter != nil {
			login.Use(deps.LoginLimiter)
		}
		login.POST("/login", deps.AuthHandler.Login)

		refresh := auth.Group("")
		if deps.RefreshLimit != nil {
			refresh.Use(deps.RefreshLimit)
		}
		refresh.POST("/refresh", deps.AuthHandler.Refresh)

		authed := auth.Group("")
		authed.Use(middleware.Authenticate(deps.AuthN))
		authed.POST("/logout", deps.AuthHandler.Logout)
		authed.GET("/me", deps.AuthHandler.Me(deps.UserRepo))
	}

	return r
}
