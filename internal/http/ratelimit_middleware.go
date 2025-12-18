package http

import (
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
	"project1/internal/ratelimit"
)

// RateLimitMiddleware áp dụng rate limit cho 1 handler, key theo IP.
func RateLimitMiddleware(limiter *ratelimit.Limiter, name string, next gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := clientIP(c)
		allowed, err := limiter.Allow(c.Request.Context(), name+":"+ip)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "rate limit error"})
			return
		}
		if !allowed {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
			return
		}
		next(c)
	}
}

func clientIP(c *gin.Context) string {
	// ưu tiên X-Forwarded-For nếu có, đơn giản cho demo
	if xf := c.GetHeader("X-Forwarded-For"); xf != "" {
		return xf
	}
	ip, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		return c.Request.RemoteAddr
	}
	return ip
}


