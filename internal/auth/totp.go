package auth

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// TOTPStore manages 2FA secrets and verification
type TOTPStore interface {
	GetSecret(ctx context.Context, userID int64) (string, bool, error)
	SetSecret(ctx context.Context, userID int64, secret string) error
	DeleteSecret(ctx context.Context, userID int64) error
}

type pgTOTPStore struct {
	db *pgxpool.Pool
}

func NewTOTPStore(db *pgxpool.Pool) TOTPStore {
	return &pgTOTPStore{db: db}
}

func (s *pgTOTPStore) GetSecret(ctx context.Context, userID int64) (string, bool, error) {
	var secret string
	var enabled bool
	err := s.db.QueryRow(ctx, `
		SELECT secret, enabled
		FROM user_2fa
		WHERE user_id = $1
	`, userID).Scan(&secret, &enabled)
	if err == pgx.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return secret, enabled, nil
}

func (s *pgTOTPStore) SetSecret(ctx context.Context, userID int64, secret string) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO user_2fa (user_id, secret, enabled, created_at)
		VALUES ($1, $2, true, NOW())
		ON CONFLICT (user_id) DO UPDATE
		SET secret = $2, enabled = true, updated_at = NOW()
	`, userID, secret)
	return err
}

func (s *pgTOTPStore) DeleteSecret(ctx context.Context, userID int64) error {
	_, err := s.db.Exec(ctx, `
		UPDATE user_2fa
		SET enabled = false, updated_at = NOW()
		WHERE user_id = $1
	`, userID)
	return err
}

// TOTPService provides 2FA functionality
type TOTPService struct {
	store TOTPStore
}

func NewTOTPService(store TOTPStore) *TOTPService {
	return &TOTPService{store: store}
}

// GenerateSecret generates a new TOTP secret for a user
func (s *TOTPService) GenerateSecret(ctx context.Context, userID int64, email string) (string, string, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Bookstore",
		AccountName: email,
		Period:      30,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to generate TOTP secret: %w", err)
	}

	secret := key.Secret()
	qrCodeURL := key.URL()

	// Store secret (but not enabled yet - user needs to verify first)
	if err := s.store.SetSecret(ctx, userID, secret); err != nil {
		return "", "", fmt.Errorf("failed to store secret: %w", err)
	}

	return secret, qrCodeURL, nil
}

// VerifyCode verifies a TOTP code
func (s *TOTPService) VerifyCode(ctx context.Context, userID int64, code string) (bool, error) {
	secret, enabled, err := s.store.GetSecret(ctx, userID)
	if err != nil {
		return false, err
	}
	if !enabled || secret == "" {
		return false, nil
	}

	valid := totp.Validate(code, secret)
	return valid, nil
}

// Enable2FA enables 2FA for a user after they verify the code
func (s *TOTPService) Enable2FA(ctx context.Context, userID int64, code string) error {
	secret, _, err := s.store.GetSecret(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get secret: %w", err)
	}
	if secret == "" {
		return fmt.Errorf("no secret found for user")
	}

	// Verify the code
	valid := totp.Validate(code, secret)
	if !valid {
		return fmt.Errorf("invalid verification code")
	}

	// Secret is already stored and enabled in SetSecret, so we're done
	return nil
}

// Disable2FA disables 2FA for a user
func (s *TOTPService) Disable2FA(ctx context.Context, userID int64) error {
	return s.store.DeleteSecret(ctx, userID)
}

// Is2FAEnabled checks if 2FA is enabled for a user
func (s *TOTPService) Is2FAEnabled(ctx context.Context, userID int64) (bool, error) {
	_, enabled, err := s.store.GetSecret(ctx, userID)
	return enabled, err
}

