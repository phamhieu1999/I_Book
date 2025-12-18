package auth

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshToken struct {
	ID        int64
	UserID    int64
	Token     string
	ExpiresAt time.Time
	Revoked   bool
}

type RefreshStore interface {
	Create(ctx context.Context, userID int64, token string, expiresAt time.Time) error
	GetValid(ctx context.Context, token string, now time.Time) (*RefreshToken, error)
	Revoke(ctx context.Context, token string) error
}

type pgRefreshStore struct {
	db *pgxpool.Pool
}

func NewPGRefreshStore(db *pgxpool.Pool) RefreshStore {
	return &pgRefreshStore{db: db}
}

func (s *pgRefreshStore) Create(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token, expires_at)
		VALUES ($1, $2, $3)
	`, userID, token, expiresAt)
	return err
}

func (s *pgRefreshStore) GetValid(ctx context.Context, token string, now time.Time) (*RefreshToken, error) {
	var rt RefreshToken
	err := s.db.QueryRow(ctx, `
		SELECT id, user_id, token, expires_at, revoked
		FROM refresh_tokens
		WHERE token = $1 AND revoked = FALSE AND expires_at > $2
	`, token, now).Scan(&rt.ID, &rt.UserID, &rt.Token, &rt.ExpiresAt, &rt.Revoked)
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (s *pgRefreshStore) Revoke(ctx context.Context, token string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked = TRUE
		WHERE token = $1
	`, token)
	return err
}


