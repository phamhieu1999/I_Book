package http

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	// CacheKeyPrefix for response cache
	CacheKeyPrefix = "http:response:"
	// DefaultCacheTTL for public endpoints
	DefaultCacheTTL = 5 * time.Minute
)

// ResponseCacheMiddleware caches responses for GET requests on public endpoints
func ResponseCacheMiddleware(redisClient *redis.Client, ttl time.Duration) gin.HandlerFunc {
	if redisClient == nil {
		// If Redis is not available, skip caching
		return func(c *gin.Context) {
			c.Next()
		}
	}

	return func(c *gin.Context) {
		// Only cache GET requests
		if c.Request.Method != "GET" {
			c.Next()
			return
		}

		// Generate cache key from request path and query params
		cacheKey := generateCacheKey(c.Request.URL.Path, c.Request.URL.RawQuery)
		fullKey := CacheKeyPrefix + cacheKey

		// Try to get from cache
		cached, err := redisClient.Get(c.Request.Context(), fullKey).Result()
		if err == nil && cached != "" {
			// Cache hit - return cached response
			c.Header("X-Cache", "HIT")
			c.Header("Content-Type", "application/json")
			c.String(200, cached)
			c.Abort()
			return
		}

		// Cache miss - capture response
		writer := &cacheResponseWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
		}
		c.Writer = writer

		c.Next()

		// Only cache successful responses (2xx)
		if c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
			responseBody := writer.body.String()
			if len(responseBody) > 0 {
				// Store in cache
				redisClient.Set(c.Request.Context(), fullKey, responseBody, ttl)
				c.Header("X-Cache", "MISS")
			}
		}
	}
}

// generateCacheKey creates a unique key from path and query string
func generateCacheKey(path, query string) string {
	data := path
	if query != "" {
		data += "?" + query
	}
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}

type cacheResponseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *cacheResponseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *cacheResponseWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

