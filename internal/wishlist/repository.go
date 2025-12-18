package wishlist

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Add(ctx context.Context, userID, bookID int64) error
	Remove(ctx context.Context, userID, bookID int64) error
	ListByUser(ctx context.Context, userID int64) ([]ItemWithBook, error)
}

type postgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) Add(ctx context.Context, userID, bookID int64) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO wishlists(user_id, book_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, book_id) DO NOTHING
	`, userID, bookID)
	return err
}

func (r *postgresRepo) Remove(ctx context.Context, userID, bookID int64) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM wishlists
		WHERE user_id = $1 AND book_id = $2
	`, userID, bookID)
	return err
}

func (r *postgresRepo) ListByUser(ctx context.Context, userID int64) ([]ItemWithBook, error) {
	rows, err := r.db.Query(ctx, `
		SELECT w.user_id, w.book_id, w.created_at,
		       b.id, b.title, b.author, b.price, b.stock, b.created_at
		FROM wishlists w
		JOIN books b ON b.id = w.book_id
		WHERE w.user_id = $1
		ORDER BY w.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []ItemWithBook
	for rows.Next() {
		var it ItemWithBook
		if err := rows.Scan(
			&it.UserID, &it.BookID, &it.CreatedAt,
			&it.Book.ID, &it.Book.Title, &it.Book.Author, &it.Book.Price, &it.Book.Stock, &it.Book.CreatedAt,
		); err != nil {
			return nil, err
		}
		res = append(res, it)
	}
	return res, rows.Err()
}


