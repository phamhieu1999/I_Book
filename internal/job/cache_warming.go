package job

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// CacheWarmingJob warms up cache for popular books
type CacheWarmingJob struct {
	db     *pgxpool.Pool
	logger *zap.Logger
	// In production, would inject book service/cache here
}

func NewCacheWarmingJob(db *pgxpool.Pool, logger *zap.Logger) *CacheWarmingJob {
	return &CacheWarmingJob{
		db:     db,
		logger: logger,
	}
}

func (j *CacheWarmingJob) Name() string {
	return "cache_warming"
}

func (j *CacheWarmingJob) Schedule() time.Duration {
	// Run every 6 hours
	return 6 * time.Hour
}

func (j *CacheWarmingJob) Run(ctx context.Context) error {
	// Get top 20 most viewed/ordered books
	// For now, just get top books by order count
	rows, err := j.db.Query(ctx, `
		SELECT DISTINCT book_id
		FROM order_items
		GROUP BY book_id
		ORDER BY SUM(quantity) DESC
		LIMIT 20
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var bookIDs []int64
	for rows.Next() {
		var bookID int64
		if err := rows.Scan(&bookID); err != nil {
			return err
		}
		bookIDs = append(bookIDs, bookID)
	}

	if len(bookIDs) > 0 {
		j.logger.Info("cache warming completed",
			zap.Int("books_count", len(bookIDs)),
		)
		// In production, would call book service to warm cache
		// bookService.WarmCache(ctx, bookIDs)
	}

	return nil
}

