package user

import (
	"context"

	"project1/internal/apperr"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Register(ctx context.Context, email, name, password string) (*User, error)
	Login(ctx context.Context, email, password string) (*User, string, string, error)
	GetProfile(ctx context.Context, userID int64) (*User, error)
	UpdateProfile(ctx context.Context, userID int64, name, email string) (*User, error)
	ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) error
}

type service struct {
	repo         Repository
	tokenFn      func(ctx context.Context, userID int64, role string) (accessToken string, refreshToken string, err error)
	lockoutSvc   *LockoutService
}

func NewService(r Repository, tokenFn func(ctx context.Context, userID int64, role string) (string, string, error), lockoutSvc *LockoutService) Service {
	return &service{
		repo:       r,
		tokenFn:     tokenFn,
		lockoutSvc:  lockoutSvc,
	}
}

func (s *service) Register(ctx context.Context, email, name, password string) (*User, error) {
	if email == "" || password == "" {
		return nil, apperr.New(apperr.CodeInvalidInput, "email and password are required")
	}
	
	// Validate password strength
	if err := ValidatePasswordStrength(password); err != nil {
		return nil, err
	}
	
	hash, err := hashPassword(password)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "hash password failed", err)
	}
	u := &User{
		Email: email,
		Name:  name,
	}
	if err := s.repo.Create(ctx, u, hash); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) Login(ctx context.Context, email, password string) (*User, string, string, error) {
	if email == "" || password == "" {
		return nil, "", "", apperr.New(apperr.CodeInvalidInput, "email and password are required")
	}

	// Check if account is locked
	if s.lockoutSvc != nil {
		if err := s.lockoutSvc.CheckLockout(ctx, email); err != nil {
			return nil, "", "", err
		}
	}

	u, storedHash, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, "", "", apperr.Wrap(apperr.CodeInternal, "get user by email failed", err)
	}

	// Verify password
	if err := comparePassword(storedHash, password); err != nil {
		// Record failed attempt
		if s.lockoutSvc != nil {
			_ = s.lockoutSvc.RecordFailedAttempt(ctx, email)
		}
		return nil, "", "", apperr.New(apperr.CodeUnauthorized, "invalid credentials")
	}

	// Clear lockout on successful login
	if s.lockoutSvc != nil {
		_ = s.lockoutSvc.ClearLockout(ctx, email)
	}

	if s.tokenFn == nil {
		return u, "", "", nil
	}
	access, refresh, err := s.tokenFn(ctx, u.ID, u.Role)
	if err != nil {
		return nil, "", "", err
	}
	return u, access, refresh, nil
}

func hashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func comparePassword(hashed, pw string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(pw))
}

func (s *service) GetProfile(ctx context.Context, userID int64) (*User, error) {
	u, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeNotFound, "user not found", err)
	}
	return u, nil
}

func (s *service) UpdateProfile(ctx context.Context, userID int64, name, email string) (*User, error) {
	if name == "" {
		return nil, apperr.New(apperr.CodeInvalidInput, "name is required")
	}
	if email == "" {
		return nil, apperr.New(apperr.CodeInvalidInput, "email is required")
	}

	// Check if user exists
	_, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeNotFound, "user not found", err)
	}

	if err := s.repo.Update(ctx, userID, name, email); err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "update profile failed", err)
	}

	// Return updated user
	return s.repo.GetByID(ctx, userID)
}

func (s *service) ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) error {
	if oldPassword == "" || newPassword == "" {
		return apperr.New(apperr.CodeInvalidInput, "old password and new password are required")
	}
	
	// Validate new password strength
	if err := ValidatePasswordStrength(newPassword); err != nil {
		return err
	}

	// Get user with password hash to verify old password
	_, storedHash, err := s.repo.GetByIDWithHash(ctx, userID)
	if err != nil {
		return apperr.Wrap(apperr.CodeNotFound, "user not found", err)
	}

	// Verify old password
	if err := comparePassword(storedHash, oldPassword); err != nil {
		return apperr.New(apperr.CodeUnauthorized, "invalid old password")
	}

	// Hash new password
	newHash, err := hashPassword(newPassword)
	if err != nil {
		return apperr.Wrap(apperr.CodeInternal, "hash password failed", err)
	}

	// Update password
	if err := s.repo.UpdatePassword(ctx, userID, newHash); err != nil {
		return apperr.Wrap(apperr.CodeInternal, "update password failed", err)
	}

	return nil
}


