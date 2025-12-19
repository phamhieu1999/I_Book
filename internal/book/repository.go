package book

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	mongodrv "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/bson"
)

type CoreRepository interface {
	List(ctx context.Context, opts ListOptions) ([]Book, error)
	GetByID(ctx context.Context, id int64) (*Book, error)
	Create(ctx context.Context, b *Book) error
	Update(ctx context.Context, b *Book) error
	Delete(ctx context.Context, id int64) error
}

type DetailRepository interface {
	GetByBookID(ctx context.Context, bookID int64) (*BookDetail, error)
}

type postgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) CoreRepository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) List(ctx context.Context, opts ListOptions) ([]Book, error) {
	// defaults
	if opts.Page <= 0 {
		opts.Page = 1
	}
	if opts.PageSize <= 0 {
		opts.PageSize = 20
	}
	if opts.PageSize > 100 {
		opts.PageSize = 100
	}

	query := `
		SELECT id, title, author, price, stock, created_at
		FROM books
		WHERE 1=1
	`
	var args []interface{}
	argIdx := 1

	if opts.Query != "" {
		// Full-text search trên cả title và author
		query += fmt.Sprintf(" AND (to_tsvector('simple', title || ' ' || author) @@ plainto_tsquery('simple', $%d) OR title ILIKE $%d OR author ILIKE $%d)", argIdx, argIdx+1, argIdx+2)
		searchPattern := "%" + opts.Query + "%"
		args = append(args, opts.Query, searchPattern, searchPattern)
		argIdx += 3
	}
	if opts.MinPrice > 0 {
		query += fmt.Sprintf(" AND price >= $%d", argIdx)
		args = append(args, opts.MinPrice)
		argIdx++
	}
	if opts.MaxPrice > 0 {
		query += fmt.Sprintf(" AND price <= $%d", argIdx)
		args = append(args, opts.MaxPrice)
		argIdx++
	}

	switch opts.Sort {
	case "price_asc":
		query += " ORDER BY price ASC"
	case "price_desc":
		query += " ORDER BY price DESC"
	case "title":
		query += " ORDER BY title ASC"
	default: // newest
		query += " ORDER BY created_at DESC"
	}

	offset := (opts.Page - 1) * opts.PageSize
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, opts.PageSize, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Book
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Price, &b.Stock, &b.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, b)
	}
	return res, rows.Err()
}

func (r *postgresRepo) GetByID(ctx context.Context, id int64) (*Book, error) {
	var b Book
	err := r.db.QueryRow(ctx, `
		SELECT id, title, author, price, stock, created_at
		FROM books
		WHERE id = $1
	`, id).Scan(&b.ID, &b.Title, &b.Author, &b.Price, &b.Stock, &b.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *postgresRepo) Create(ctx context.Context, b *Book) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO books (title, author, price, stock, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id, created_at
	`, b.Title, b.Author, b.Price, b.Stock).
		Scan(&b.ID, &b.CreatedAt)
}

func (r *postgresRepo) Update(ctx context.Context, b *Book) error {
	_, err := r.db.Exec(ctx, `
		UPDATE books
		SET title = $1, author = $2, price = $3, stock = $4
		WHERE id = $5
	`, b.Title, b.Author, b.Price, b.Stock, b.ID)
	return err
}

func (r *postgresRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx, `DELETE FROM books WHERE id = $1`, id)
	return err
}

type mongoDetailRepo struct {
	col *mongodrv.Collection
}

func NewMongoDetailRepo(db *mongodrv.Database) DetailRepository {
	return &mongoDetailRepo{
		col: db.Collection("book_details"),
	}
}

func (r *mongoDetailRepo) GetByBookID(ctx context.Context, bookID int64) (*BookDetail, error) {
	var d BookDetail
	err := r.col.FindOne(ctx, bson.M{"book_id": bookID}).Decode(&d)
	if err != nil {
		if err == mongodrv.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &d, nil
}


