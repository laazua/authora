package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/authora/backend/internal/domain"
	"github.com/gin-gonic/gin"
)

type contextKey string

const subjectContextKey contextKey = "auth_subject"

// Authenticate returns a middleware that validates Bearer access tokens.
func Authenticate(auth func(ctx context.Context, accessToken string) (*domain.Subject, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		subject, err := auth(c.Request.Context(), token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Set(string(subjectContextKey), subject)
		c.Next()
	}
}

func SubjectFromContext(c *gin.Context) (*domain.Subject, bool) {
	v, ok := c.Get(string(subjectContextKey))
	if !ok {
		return nil, false
	}
	s, ok := v.(*domain.Subject)
	return s, ok
}
