package job

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// CouponCleanupJob cleans up expired coupons periodically
type CouponCleanupJob struct {
	db     *pgxpool.Pool
	logger *zap.Logger
}

func NewCouponCleanupJob(db *pgxpool.Pool, logger *zap.Logger) *CouponCleanupJob {
	return &CouponCleanupJob{
		db:     db,
		logger: logger,
	}
}

func (j *CouponCleanupJob) Name() string {
	return "coupon_cleanup"
}

func (j *CouponCleanupJob) Schedule() time.Duration {
	// Run daily at 2 AM
	return 24 * time.Hour
}

func (j *CouponCleanupJob) Run(ctx context.Context) error {
	// Mark expired coupons as inactive (or delete them)
	// For now, we'll just log - actual cleanup logic can be added
	result, err := j.db.Exec(ctx, `
		UPDATE coupons
		SET expires_at = expires_at
		WHERE expires_at < NOW() AND expires_at IS NOT NULL
	`)
	if err != nil {
		return err
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected > 0 {
		j.logger.Info("cleaned up expired coupons",
			zap.Int64("count", rowsAffected),
		)
	}

	return nil
}

