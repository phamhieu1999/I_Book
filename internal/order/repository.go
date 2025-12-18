package order

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Giả định schema bảng:
// orders(id PK, user_id, total_amount, status, created_at)
// order_items(order_id FK -> orders.id, book_id, quantity, price)

type Repository interface {
	CreateOrder(ctx context.Context, tx pgx.Tx, o *Order, items []Item) error
	GetByID(ctx context.Context, id, userID int64) (*OrderWithItems, error)
}

type postgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) CreateOrder(ctx context.Context, tx pgx.Tx, o *Order, items []Item) error {
	err := tx.QueryRow(ctx, `
		INSERT INTO orders (user_id, total_amount, status, created_at)
		VALUES ($1, $2, $3, NOW())
		RETURNING id, created_at
	`, o.UserID, o.TotalAmount, o.Status).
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
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, total_amount, status, created_at
		FROM orders
		WHERE id = $1 AND user_id = $2
	`, id, userID).
		Scan(&o.ID, &o.UserID, &o.TotalAmount, &o.Status, &o.CreatedAt)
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


