package user

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, u *User, passwordHash string) error
	GetByEmail(ctx context.Context, email string) (*User, string, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByIDWithHash(ctx context.Context, id int64) (*User, string, error)
	Update(ctx context.Context, id int64, name, email string) error
	UpdatePassword(ctx context.Context, id int64, passwordHash string) error
}

type postgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) Create(ctx context.Context, u *User, passwordHash string) error {
	if u.Role == "" {
		u.Role = "user" // default
	}
	query := `
		INSERT INTO users (email, password_hash, name, role, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id, created_at
	`
	return r.db.QueryRow(ctx, query, u.Email, passwordHash, u.Name, u.Role).
		Scan(&u.ID, &u.CreatedAt)
}

func (r *postgresRepo) GetByEmail(ctx context.Context, email string) (*User, string, error) {
	query := `
		SELECT id, email, password_hash, name, COALESCE(role, 'user'), created_at
		FROM users
		WHERE email = $1
	`
	var u User
	var hash string
	err := r.db.QueryRow(ctx, query, email).
		Scan(&u.ID, &u.Email, &hash, &u.Name, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, "", err
	}
	return &u, hash, nil
}

func (r *postgresRepo) GetByID(ctx context.Context, id int64) (*User, error) {
	query := `
		SELECT id, email, name, COALESCE(role, 'user'), created_at
		FROM users
		WHERE id = $1
	`
	var u User
	err := r.db.QueryRow(ctx, query, id).
		Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *postgresRepo) Update(ctx context.Context, id int64, name, email string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users
		SET name = $1, email = $2
		WHERE id = $3
	`, name, email, id)
	return err
}

func (r *postgresRepo) GetByIDWithHash(ctx context.Context, id int64) (*User, string, error) {
	query := `
		SELECT id, email, password_hash, name, COALESCE(role, 'user'), created_at
		FROM users
		WHERE id = $1
	`
	var u User
	var hash string
	err := r.db.QueryRow(ctx, query, id).
		Scan(&u.ID, &u.Email, &hash, &u.Name, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, "", err
	}
	return &u, hash, nil
}

func (r *postgresRepo) UpdatePassword(ctx context.Context, id int64, passwordHash string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users
		SET password_hash = $1
		WHERE id = $2
	`, passwordHash, id)
	return err
}


