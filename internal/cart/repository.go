package cart

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository làm việc với bảng carts, cart_items trong Postgres.
// Giả định schema:
// carts(user_id PK)
// cart_items(cart_user_id FK -> carts.user_id, book_id, quantity, price)

type Repository interface {
	GetCart(ctx context.Context, userID int64) (*Cart, error)
	AddOrUpdateItem(ctx context.Context, userID, bookID, price, qty int64) error
	Clear(ctx context.Context, userID int64) error
}

type postgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) GetCart(ctx context.Context, userID int64) (*Cart, error) {
	rows, err := r.db.Query(ctx, `
		SELECT book_id, quantity, price
		FROM cart_items
		WHERE cart_user_id = $1
	`, userID)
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
	return &Cart{
		UserID: userID,
		Items:  items,
	}, nil
}

func (r *postgresRepo) AddOrUpdateItem(ctx context.Context, userID, bookID, price, qty int64) error {
	// đảm bảo cart tồn tại
	if _, err := r.db.Exec(ctx, `
		INSERT INTO carts(user_id) VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`, userID); err != nil {
		return err
	}

	// upsert item
	_, err := r.db.Exec(ctx, `
		INSERT INTO cart_items (cart_user_id, book_id, quantity, price)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (cart_user_id, book_id)
		DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity
	`, userID, bookID, qty, price)
	return err
}

func (r *postgresRepo) Clear(ctx context.Context, userID int64) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM cart_items WHERE cart_user_id = $1
	`, userID)
	return err
}


