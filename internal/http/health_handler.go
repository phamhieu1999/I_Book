package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type HealthHandler struct {
	db    *pgxpool.Pool
	redis *redis.Client
}

func NewHealthHandler(db *pgxpool.Pool, redis *redis.Client) *HealthHandler {
	return &HealthHandler{
		db:    db,
		redis: redis,
	}
}

// Liveness: chỉ cần process còn sống, không check dependency
func (h *HealthHandler) Liveness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().UTC()})
}

// Readiness: check Postgres và Redis
func (h *HealthHandler) Readiness(c *gin.Context) {
	ctx := c.Request.Context()

	type checkResult struct {
		Name  string `json:"name"`
		OK    bool   `json:"ok"`
		Error string `json:"error,omitempty"`
	}

	results := []checkResult{}
	overallOK := true

	if h.db != nil {
		if err := h.db.Ping(ctx); err != nil {
			overallOK = false
			results = append(results, checkResult{Name: "postgres", OK: false, Error: err.Error()})
		} else {
			results = append(results, checkResult{Name: "postgres", OK: true})
		}
	}

	if h.redis != nil {
		if err := h.redis.Ping(ctx).Err(); err != nil {
			overallOK = false
			results = append(results, checkResult{Name: "redis", OK: false, Error: err.Error()})
		} else {
			results = append(results, checkResult{Name: "redis", OK: true})
		}
	}

	status := http.StatusOK
	if !overallOK {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, gin.H{
		"status":   map[bool]string{true: "ready", false: "degraded"}[overallOK],
		"checks":   results,
		"datetime": time.Now().UTC(),
	})
}


