package order

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Giả định schema bảng:
// orders(id PK, user_id, total_amount, status, created_at)
// order_items(order_id FK -> orders.id, book_id, quantity, price)

type Repository interface {
	CreateOrder(ctx context.Context, tx pgx.Tx, o *Order, items []Item) error
	GetByID(ctx context.Context, id, userID int64) (*OrderWithItems, error)
	GetByIDAdmin(ctx context.Context, id int64) (*OrderWithItems, error)
	ListByUser(ctx context.Context, userID int64, cursor *time.Time, limit int) ([]Order, error)
	ListAll(ctx context.Context, opts AdminListOptions) ([]OrderWithItems, int, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
	GetItemsByOrderID(ctx context.Context, orderID int64) ([]Item, error)
	RestoreStock(ctx context.Context, tx pgx.Tx, items []Item) error
}

type postgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) CreateOrder(ctx context.Context, tx pgx.Tx, o *Order, items []Item) error {
	err := tx.QueryRow(ctx, `
		INSERT INTO orders (user_id, total_amount, status, coupon_code, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id, created_at
	`, o.UserID, o.TotalAmount, o.Status, o.CouponCode).
		Scan(&o.ID, &o.CreatedAt)
	if err != nil {
		return err
	}

	for _, it := range items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_items (order_id, book_id, quantity, price)
			VALUES ($1, $2, $3, $4)
		`, o.ID, it.BookID, it.Quantity, it.Price); err != nil {
			return err
		}
	}
	return nil
}

func (r *postgresRepo) GetByID(ctx context.Context, id, userID int64) (*OrderWithItems, error) {
	var o Order
	var couponCode *string
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, total_amount, status, coupon_code, created_at
		FROM orders
		WHERE id = $1 AND user_id = $2
	`, id, userID).
		Scan(&o.ID, &o.UserID, &o.TotalAmount, &o.Status, &couponCode, &o.CreatedAt)
	if err != nil {
		return nil, err
	}
	o.CouponCode = couponCode
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT book_id, quantity, price
		FROM order_items
		WHERE order_id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.BookID, &it.Quantity, &it.Price); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return &OrderWithItems{
		Order: o,
		Items: items,
	}, nil
}

func (r *postgresRepo) ListByUser(ctx context.Context, userID int64, cursor *time.Time, limit int) ([]Order, error) {
	query := `
		SELECT id, user_id, total_amount, status, coupon_code, created_at
		FROM orders
		WHERE user_id = $1
	`
	args := []interface{}{userID}
	argIdx := 2

	if cursor != nil {
		query += fmt.Sprintf(` AND created_at < $%d`, argIdx)
		args = append(args, *cursor)
		argIdx++
	}

	query += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d`, argIdx)
	args = append(args, limit+1) // Lấy thêm 1 để check has_more

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		var couponCode *string
		if err := rows.Scan(&o.ID, &o.UserID, &o.TotalAmount, &o.Status, &couponCode, &o.CreatedAt); err != nil {
			return nil, err
		}
		o.CouponCode = couponCode
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (r *postgresRepo) GetByIDAdmin(ctx context.Context, id int64) (*OrderWithItems, error) {
	var o Order
	var couponCode *string
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, total_amount, status, coupon_code, created_at
		FROM orders
		WHERE id = $1
	`, id).
		Scan(&o.ID, &o.UserID, &o.TotalAmount, &o.Status, &couponCode, &o.CreatedAt)
	if err != nil {
		return nil, err
	}
	o.CouponCode = couponCode

	rows, err := r.db.Query(ctx, `
		SELECT book_id, quantity, price
		FROM order_items
		WHERE order_id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.BookID, &it.Quantity, &it.Price); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return &OrderWithItems{
		Order: o,
		Items: items,
	}, nil
}

func (r *postgresRepo) ListAll(ctx context.Context, opts AdminListOptions) ([]OrderWithItems, int, error) {
	whereClause := ""
	var args []interface{}
	argIdx := 1

	if opts.Status != "" {
		whereClause += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, opts.Status)
		argIdx++
	}
	if opts.UserID != nil {
		whereClause += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, *opts.UserID)
		argIdx++
	}
	if opts.StartDate != nil {
		whereClause += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, *opts.StartDate)
		argIdx++
	}
	if opts.EndDate != nil {
		whereClause += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, *opts.EndDate)
		argIdx++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM orders WHERE 1=1" + whereClause
	var total int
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
	listArgs = append(listArgs, opts.Limit, opts.Offset)
	
	query := `
		SELECT id, user_id, total_amount, status, coupon_code, created_at
		FROM orders
		WHERE 1=1` + whereClause + `
		ORDER BY created_at DESC
		LIMIT $` + fmt.Sprintf("%d", argIdx) + ` OFFSET $` + fmt.Sprintf("%d", argIdx+1)

	rows, err := r.db.Query(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		var couponCode *string
		if err := rows.Scan(&o.ID, &o.UserID, &o.TotalAmount, &o.Status, &couponCode, &o.CreatedAt); err != nil {
			return nil, 0, err
		}
		o.CouponCode = couponCode
		orders = append(orders, o)
	}

	// Get items for each order
	var result []OrderWithItems
	for _, o := range orders {
		itemRows, err := r.db.Query(ctx, `
			SELECT book_id, quantity, price
			FROM order_items
			WHERE order_id = $1
		`, o.ID)
		if err != nil {
			return nil, 0, err
		}

		var items []Item
		for itemRows.Next() {
			var it Item
			if err := itemRows.Scan(&it.BookID, &it.Quantity, &it.Price); err != nil {
				itemRows.Close()
				return nil, 0, err
			}
			items = append(items, it)
		}
		itemRows.Close()

		result = append(result, OrderWithItems{
			Order: o,
			Items: items,
		})
	}

	return result, total, nil
}

func (r *postgresRepo) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE orders
		SET status = $1
		WHERE id = $2
	`, status, id)
	return err
}

func (r *postgresRepo) GetItemsByOrderID(ctx context.Context, orderID int64) ([]Item, error) {
	rows, err := r.db.Query(ctx, `
		SELECT book_id, quantity, price
		FROM order_items
		WHERE order_id = $1
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.BookID, &it.Quantity, &it.Price); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (r *postgresRepo) RestoreStock(ctx context.Context, tx pgx.Tx, items []Item) error {
	for _, it := range items {
		_, err := tx.Exec(ctx, `
			UPDATE books
			SET stock = stock + $1
			WHERE id = $2
		`, it.Quantity, it.BookID)
		if err != nil {
			return err
		}
	}
	return nil
}


