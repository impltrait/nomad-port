package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/domain"
	redisplat "github.com/nomad-port/api/internal/platform/redis"
)

func RateLimit(limiter *redisplat.RateLimiter, scope string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil || limit <= 0 {
			c.Next()
			return
		}
		subject := c.ClientIP()
		if uid, ok := GetUserID(c); ok && uid > 0 {
			subject = fmt.Sprintf("u:%d", uid)
		}
		key := fmt.Sprintf("rl:%s:%s", scope, subject)
		allowed, _, _ := limiter.Allow(c.Request.Context(), key, limit, window)
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": domain.ErrRateLimited,
			})
			return
		}
		c.Next()
	}
}
