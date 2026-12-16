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
	DB                   *gorm.DB
	Redis                *redis.Client
	AuthHandler          *handler.AuthHandler
	AuthN                func(ctx context.Context, accessToken string) (*domain.Subject, error)
	UserRepo             handler.UserLookup
	LoginLimiter         gin.HandlerFunc
	RefreshLimit         gin.HandlerFunc
	RBACHandler          *handler.RBACHandler
	UserHandler          *handler.UserHandler
	AuditHandler         *handler.AuditHandler
	AppCredentialHandler *handler.AppCredentialHandler
	IntrospectionHandler *handler.IntrospectionHandler
	IntrospectLimiter    gin.HandlerFunc
	Authorizer           middleware.Authorizer
}

// NewRouter builds the HTTP router.
func NewRouter(deps Dependencies) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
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
	if deps.IntrospectionHandler != nil {
		introspect := v1.Group("")
		if deps.IntrospectLimiter != nil {
			introspect.Use(deps.IntrospectLimiter)
		}
		introspect.POST("/auth/introspect", deps.IntrospectionHandler.Introspect)
	}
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
		authed.POST("/change-password", deps.AuthHandler.ChangePassword)
		authed.GET("/sessions", deps.AuthHandler.ListSessions)
		authed.DELETE("/sessions/:sessionId", deps.AuthHandler.RevokeSession)
		authed.POST("/sessions/revoke-others", deps.AuthHandler.RevokeOtherSessions)
	}

	if deps.RBACHandler != nil && deps.Authorizer != nil {
		authed := v1.Group("")
		authed.Use(middleware.Authenticate(deps.AuthN))
		authed.POST("/authz/check", deps.RBACHandler.Check)
		authed.GET("/authz/me/permissions", deps.RBACHandler.ListMyPermissions)

		mgmt := v1.Group("")
		mgmt.Use(middleware.Authenticate(deps.AuthN), middleware.RequirePermission(deps.Authorizer, "authora", "rbac", "manage"))
		mgmt.POST("/applications", deps.RBACHandler.CreateApplication)
		mgmt.GET("/applications", deps.RBACHandler.ListApplications)
		mgmt.GET("/applications/:appId", deps.RBACHandler.GetApplication)
		mgmt.PATCH("/applications/:appId", deps.RBACHandler.UpdateApplication)
		mgmt.POST("/applications/:appId/disable", deps.RBACHandler.DisableApplication)
		mgmt.POST("/applications/:appId/enable", deps.RBACHandler.EnableApplication)

		mgmt.POST("/applications/:appId/resources", deps.RBACHandler.CreateResource)
		mgmt.GET("/applications/:appId/resources", deps.RBACHandler.ListResources)
		mgmt.GET("/resources/:id", deps.RBACHandler.GetResource)
		mgmt.PATCH("/resources/:id", deps.RBACHandler.UpdateResource)
		mgmt.POST("/resources/:id/disable", deps.RBACHandler.DisableResource)
		mgmt.POST("/resources/:id/enable", deps.RBACHandler.EnableResource)

		mgmt.POST("/actions", deps.RBACHandler.CreateAction)
		mgmt.GET("/actions", deps.RBACHandler.ListActions)
		mgmt.GET("/actions/:id", deps.RBACHandler.GetAction)
		mgmt.PATCH("/actions/:id", deps.RBACHandler.UpdateAction)
		mgmt.POST("/actions/:id/disable", deps.RBACHandler.DisableAction)
		mgmt.POST("/actions/:id/enable", deps.RBACHandler.EnableAction)

		mgmt.POST("/applications/:appId/permissions", deps.RBACHandler.CreatePermission)
		mgmt.GET("/applications/:appId/permissions", deps.RBACHandler.ListPermissions)
		mgmt.GET("/permissions/:id", deps.RBACHandler.GetPermission)
		mgmt.DELETE("/permissions/:id", deps.RBACHandler.DeletePermission)

		if deps.AppCredentialHandler != nil {
			mgmt.POST("/applications/:appId/credentials", deps.AppCredentialHandler.Create)
			mgmt.GET("/applications/:appId/credentials", deps.AppCredentialHandler.List)
			mgmt.POST("/applications/:appId/credentials/:credId/disable", deps.AppCredentialHandler.Disable)
			mgmt.POST("/applications/:appId/credentials/:credId/revoke", deps.AppCredentialHandler.Revoke)
			mgmt.POST("/applications/:appId/credentials/:credId/rotate", deps.AppCredentialHandler.Rotate)
		}

		mgmt.POST("/applications/:appId/roles", deps.RBACHandler.CreateRole)
		mgmt.GET("/applications/:appId/roles", deps.RBACHandler.ListRoles)
		mgmt.GET("/roles/:roleId", deps.RBACHandler.GetRole)
		mgmt.PATCH("/roles/:roleId", deps.RBACHandler.UpdateRole)
		mgmt.POST("/roles/:roleId/disable", deps.RBACHandler.DisableRole)
		mgmt.POST("/roles/:roleId/enable", deps.RBACHandler.EnableRole)

		mgmt.POST("/roles/:roleId/permissions", deps.RBACHandler.BindRolePermission)
		mgmt.GET("/roles/:roleId/permissions", deps.RBACHandler.ListRolePermissions)
		mgmt.DELETE("/roles/:roleId/permissions/:permissionId", deps.RBACHandler.RevokeRolePermission)

		mgmt.POST("/users/:userId/roles", deps.RBACHandler.AssignUserRole)
		mgmt.GET("/users/:userId/roles", deps.RBACHandler.ListUserRoles)
		mgmt.DELETE("/users/:userId/roles/:roleId", deps.RBACHandler.RevokeUserRole)
	}
	if deps.UserHandler != nil && deps.Authorizer != nil {
		um := v1.Group("")
		um.Use(middleware.Authenticate(deps.AuthN), middleware.RequirePermission(deps.Authorizer, "authora", "user", "manage"))
		um.POST("/users", deps.UserHandler.Create)
		um.GET("/users", deps.UserHandler.List)
		um.GET("/users/:userId", deps.UserHandler.Get)
		um.POST("/users/:userId/disable", deps.UserHandler.Disable)
		um.POST("/users/:userId/enable", deps.UserHandler.Enable)
		um.POST("/users/:userId/reset-password", deps.UserHandler.ResetPassword)
	}

	if deps.AuditHandler != nil && deps.Authorizer != nil {
		audit := v1.Group("")
		audit.Use(middleware.Authenticate(deps.AuthN), middleware.RequirePermission(deps.Authorizer, "authora", "audit", "read"))
		audit.GET("/audit-events", deps.AuditHandler.List)
	}

	return r
}
