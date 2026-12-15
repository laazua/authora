package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateEntry struct {
	count   int
	resetAt time.Time
}

// RateLimit returns a simple in-memory per-client-IP fixed-window limiter.
func RateLimit(max int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	entries := map[string]rateEntry{}

	return func(c *gin.Context) {
		key := c.ClientIP()
		now := time.Now()
		mu.Lock()
		e, ok := entries[key]
		if !ok || now.After(e.resetAt) {
			e = rateEntry{count: 0, resetAt: now.Add(window)}
		}
		e.count++
		entries[key] = e
		limited := e.count > max
		mu.Unlock()

		if limited {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"code": "too_many_requests", "message": "too many requests"})
			return
		}
		c.Next()
	}
}
