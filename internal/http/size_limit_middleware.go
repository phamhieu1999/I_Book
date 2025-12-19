package http

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SizeLimitMiddleware creates a middleware that limits request body size
func SizeLimitMiddleware(maxSize int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Limit request body size
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSize)

		c.Next()

		// Check if error occurred due to size limit
		if c.Writer.Status() == http.StatusRequestEntityTooLarge {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"code":    "REQUEST_TOO_LARGE",
				"message": "Request body is too large. Maximum size is " + formatBytes(maxSize),
			})
		}
	}
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	units := []string{"B", "KB", "MB", "GB", "TB", "PB", "EB"}
	if exp < len(units) {
		return fmt.Sprintf("%d %s", b/div, units[exp])
	}
	return fmt.Sprintf("%d B", b/div)
}

