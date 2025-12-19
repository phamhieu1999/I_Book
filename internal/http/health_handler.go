package http

import (
	"net/http"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type HealthHandler struct {
	db      *pgxpool.Pool
	redis   *redis.Client
	version string
	startTime time.Time
}

func NewHealthHandler(db *pgxpool.Pool, redis *redis.Client, version string) *HealthHandler {
	return &HealthHandler{
		db:        db,
		redis:     redis,
		version:   version,
		startTime: time.Now(),
	}
}

// Liveness: chỉ cần process còn sống, không check dependency
func (h *HealthHandler) Liveness(c *gin.Context) {
	uptime := time.Since(h.startTime)
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"version": h.version,
		"uptime":  uptime.String(),
		"uptime_seconds": int64(uptime.Seconds()),
		"time":    time.Now().UTC(),
	})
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

	uptime := time.Since(h.startTime)
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	response := gin.H{
		"status":        map[bool]string{true: "ready", false: "degraded"}[overallOK],
		"version":       h.version,
		"uptime":        uptime.String(),
		"uptime_seconds": int64(uptime.Seconds()),
		"checks":        results,
		"datetime":      time.Now().UTC(),
		"system": gin.H{
			"go_version":    runtime.Version(),
			"num_goroutines": runtime.NumGoroutine(),
			"memory": gin.H{
				"alloc_mb":      bToMb(m.Alloc),
				"total_alloc_mb": bToMb(m.TotalAlloc),
				"sys_mb":         bToMb(m.Sys),
			},
		},
	}

	c.JSON(status, response)
}

func bToMb(b uint64) uint64 {
	return b / 1024 / 1024
}


