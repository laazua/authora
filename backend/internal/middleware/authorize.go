package middleware

import (
	"context"
	"net/http"

	"github.com/authora/backend/internal/domain"
	"github.com/gin-gonic/gin"
)

type Authorizer func(ctx context.Context, subject domain.Subject, appCode, resourceCode, actionCode string) (bool, error)

func RequirePermission(authorize Authorizer, appCode, resourceCode, actionCode string) gin.HandlerFunc {
	return func(c *gin.Context) {
		subject, ok := SubjectFromContext(c)
		if !ok || subject == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "unauthorized", "message": "unauthorized"})
			return
		}
		allowed, err := authorize(c.Request.Context(), *subject, appCode, resourceCode, actionCode)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": "internal_error", "message": "internal error"})
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": "forbidden", "message": "forbidden"})
			return
		}
		c.Next()
	}
}
