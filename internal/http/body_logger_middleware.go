package http

import (
	"bytes"
	"io"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// BodyLoggingMiddleware logs request and response bodies for debugging
// WARNING: Only use in development, can log sensitive data in production
func BodyLoggingMiddleware(l *zap.Logger, enabled bool) gin.HandlerFunc {
	if !enabled {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	return func(c *gin.Context) {
		start := time.Now()

		// Log request body
		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// Capture response
		writer := &responseWriter{body: &bytes.Buffer{}, ResponseWriter: c.Writer}
		c.Writer = writer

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

		// Log request body (limit size)
		if len(requestBody) > 0 && len(requestBody) < 10000 {
			fields = append(fields, zap.ByteString("request_body", requestBody))
		} else if len(requestBody) >= 10000 {
			fields = append(fields, zap.String("request_body", "[too large, truncated]"))
		}

		// Log response body (limit size)
		responseBody := writer.body.Bytes()
		if len(responseBody) > 0 && len(responseBody) < 10000 {
			fields = append(fields, zap.ByteString("response_body", responseBody))
		} else if len(responseBody) >= 10000 {
			fields = append(fields, zap.String("response_body", "[too large, truncated]"))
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

		l.Info("http_request_with_body", fields...)
	}
}

type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

