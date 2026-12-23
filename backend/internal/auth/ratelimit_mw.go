package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/httputil"
)

// RateLimitByIP limits requests per client IP for unauthenticated or auth-sensitive routes.
func RateLimitByIP(limiter RateLimiter, prefix string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil || limit <= 0 {
			c.Next()
			return
		}
		ok, err := limiter.Allow(c.Request.Context(), "rl:"+prefix+":"+c.ClientIP(), limit, window)
		if err == nil && !ok {
			httputil.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests. Please wait a moment.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

// RateLimitByUser limits requests per authenticated user ID (falls back to IP if unauthenticated).
func RateLimitByUser(limiter RateLimiter, prefix string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil || limit <= 0 {
			c.Next()
			return
		}
		subject := c.ClientIP()
		if u, ok := UserFromContext(c); ok && u.ID != "" {
			subject = u.ID
		}
		ok, err := limiter.Allow(c.Request.Context(), "rl:"+prefix+":"+subject, limit, window)
		if err == nil && !ok {
			httputil.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests. Please wait a moment.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}