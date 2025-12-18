package user

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, u *User, passwordHash string) error
	GetByEmail(ctx context.Context, email string) (*User, string, error)
}

type postgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) Create(ctx context.Context, u *User, passwordHash string) error {
	query := `
		INSERT INTO users (email, password_hash, name, created_at)
		VALUES ($1, $2, $3, NOW())
		RETURNING id, created_at
	`
	return r.db.QueryRow(ctx, query, u.Email, passwordHash, u.Name).
		Scan(&u.ID, &u.CreatedAt)
}

func (r *postgresRepo) GetByEmail(ctx context.Context, email string) (*User, string, error) {
	query := `
		SELECT id, email, password_hash, name, created_at
		FROM users
		WHERE email = $1
	`
	var u User
	var hash string
	err := r.db.QueryRow(ctx, query, email).
		Scan(&u.ID, &u.Email, &hash, &u.Name, &u.CreatedAt)
	if err != nil {
		return nil, "", err
	}
	return &u, hash, nil
}


