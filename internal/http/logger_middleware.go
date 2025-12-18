package http

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func LoggingMiddleware(l *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)

		status := c.Writer.Status()
		method := c.Request.Method
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		fields := []zap.Field{
			zap.Int("status", status),
			zap.String("method", method),
			zap.String("path", path),
			zap.Duration("latency", latency),
		}

		if v, ok := c.Get(ContextUserIDKey); ok {
			if id, ok2 := v.(int64); ok2 {
				fields = append(fields, zap.Int64("user_id", id))
			}
		}
		if v, ok := c.Get(ContextRequestIDKey); ok {
			if rid, ok2 := v.(string); ok2 {
				fields = append(fields, zap.String("request_id", rid))
			}
		}

		l.Info("http_request", fields...)
	}
}


