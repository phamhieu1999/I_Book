package coupon

import (
	"context"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	GetByCode(ctx context.Context, code string) (*Coupon, error)
	GetByID(ctx context.Context, id int64) (*Coupon, error)
	IncrementUsage(ctx context.Context, code string) error
	Create(ctx context.Context, c *Coupon) error
	List(ctx context.Context, limit, offset int, search string) ([]*Coupon, int, error)
	Update(ctx context.Context, id int64, c *Coupon) error
	Delete(ctx context.Context, id int64) error
	GetStats(ctx context.Context) (*Stats, error)
}

type postgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) GetByCode(ctx context.Context, code string) (*Coupon, error) {
	var c Coupon
	var expiresAt *time.Time
	var maxUsage *int64
	err := r.db.QueryRow(ctx, `
		SELECT id, code, discount_type, discount_value, min_order_value,
		       max_usage, used_count, expires_at, created_at
		FROM coupons
		WHERE code = $1
	`, code).Scan(
		&c.ID, &c.Code, &c.DiscountType, &c.DiscountValue, &c.MinOrderValue,
		&maxUsage, &c.UsedCount, &expiresAt, &c.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.MaxUsage = maxUsage
	c.ExpiresAt = expiresAt
	return &c, nil
}

func (r *postgresRepo) IncrementUsage(ctx context.Context, code string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE coupons
		SET used_count = used_count + 1
		WHERE code = $1
	`, code)
	return err
}

func (r *postgresRepo) Create(ctx context.Context, c *Coupon) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO coupons (code, discount_type, discount_value, min_order_value, max_usage, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		RETURNING id, created_at
	`, c.Code, c.DiscountType, c.DiscountValue, c.MinOrderValue, c.MaxUsage, c.ExpiresAt).
		Scan(&c.ID, &c.CreatedAt)
}

func (r *postgresRepo) GetByID(ctx context.Context, id int64) (*Coupon, error) {
	var c Coupon
	var expiresAt *time.Time
	var maxUsage *int64
	err := r.db.QueryRow(ctx, `
		SELECT id, code, discount_type, discount_value, min_order_value,
		       max_usage, used_count, expires_at, created_at
		FROM coupons
		WHERE id = $1
	`, id).Scan(
		&c.ID, &c.Code, &c.DiscountType, &c.DiscountValue, &c.MinOrderValue,
		&maxUsage, &c.UsedCount, &expiresAt, &c.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.MaxUsage = maxUsage
	c.ExpiresAt = expiresAt
	return &c, nil
}

func (r *postgresRepo) List(ctx context.Context, limit, offset int, search string) ([]*Coupon, int, error) {
	var whereClause string
	var args []interface{}
	argIdx := 1

	if search != "" {
		whereClause = "WHERE code ILIKE $" + strconv.Itoa(argIdx)
		args = append(args, "%"+search+"%")
		argIdx++
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) FROM coupons " + whereClause
	if len(args) > 0 {
		err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
		if err != nil {
			return nil, 0, err
		}
	} else {
		err := r.db.QueryRow(ctx, countQuery).Scan(&total)
		if err != nil {
			return nil, 0, err
		}
	}

	// Get list
	listArgs := make([]interface{}, len(args))
	copy(listArgs, args)
	listArgs = append(listArgs, limit, offset)
	
	query := `
		SELECT id, code, discount_type, discount_value, min_order_value,
		       max_usage, used_count, expires_at, created_at
		FROM coupons
		` + whereClause + `
		ORDER BY created_at DESC
		LIMIT $` + strconv.Itoa(argIdx) + ` OFFSET $` + strconv.Itoa(argIdx+1)

	rows, err := r.db.Query(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var coupons []*Coupon
	for rows.Next() {
		var c Coupon
		var expiresAt *time.Time
		var maxUsage *int64
		if err := rows.Scan(
			&c.ID, &c.Code, &c.DiscountType, &c.DiscountValue, &c.MinOrderValue,
			&maxUsage, &c.UsedCount, &expiresAt, &c.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		c.MaxUsage = maxUsage
		c.ExpiresAt = expiresAt
		coupons = append(coupons, &c)
	}

	return coupons, total, nil
}

func (r *postgresRepo) Update(ctx context.Context, id int64, c *Coupon) error {
	_, err := r.db.Exec(ctx, `
		UPDATE coupons
		SET code = $1, discount_type = $2, discount_value = $3,
		    min_order_value = $4, max_usage = $5, expires_at = $6
		WHERE id = $7
	`, c.Code, c.DiscountType, c.DiscountValue, c.MinOrderValue, c.MaxUsage, c.ExpiresAt, id)
	return err
}

func (r *postgresRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx, `DELETE FROM coupons WHERE id = $1`, id)
	return err
}

func (r *postgresRepo) GetStats(ctx context.Context) (*Stats, error) {
	var stats Stats
	now := time.Now()

	// Total coupons
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM coupons`).Scan(&stats.TotalCoupons)
	if err != nil {
		return nil, err
	}

	// Active coupons (not expired and not reached max usage)
	err = r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM coupons
		WHERE (expires_at IS NULL OR expires_at > $1)
		  AND (max_usage IS NULL OR used_count < max_usage)
	`, now).Scan(&stats.ActiveCoupons)
	if err != nil {
		return nil, err
	}

	// Expired coupons
	err = r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM coupons
		WHERE expires_at IS NOT NULL AND expires_at <= $1
	`, now).Scan(&stats.ExpiredCoupons)
	if err != nil {
		return nil, err
	}

	// Total usage
	err = r.db.QueryRow(ctx, `SELECT COALESCE(SUM(used_count), 0) FROM coupons`).Scan(&stats.TotalUsage)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}

