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
		query += fmt.Sprintf(" AND to_tsvector('simple', title) @@ plainto_tsquery('simple', $%d)", argIdx)
		args = append(args, opts.Query)
		argIdx++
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


