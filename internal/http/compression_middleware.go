package http

import (
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

// CompressionMiddleware adds gzip compression to responses
func CompressionMiddleware() gin.HandlerFunc {
	return gzip.Gzip(gzip.DefaultCompression, gzip.WithExcludedExtensions([]string{
		".png", ".gif", ".jpeg", ".jpg", ".webp", // Images
		".pdf", ".zip", ".gz", ".tar", // Archives
		".mp4", ".avi", ".mov", // Videos
	}))
}

