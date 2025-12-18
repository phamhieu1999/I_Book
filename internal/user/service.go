package user

import (
	"context"

	"project1/internal/apperr"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Register(ctx context.Context, email, name, password string) (*User, error)
	Login(ctx context.Context, email, password string) (*User, string, string, error)
}

type service struct {
	repo    Repository
	tokenFn func(ctx context.Context, userID int64) (accessToken string, refreshToken string, err error)
}

func NewService(r Repository, tokenFn func(ctx context.Context, userID int64) (string, string, error)) Service {
	return &service{
		repo:    r,
		tokenFn: tokenFn,
	}
}

func (s *service) Register(ctx context.Context, email, name, password string) (*User, error) {
	if email == "" || password == "" {
		return nil, apperr.New(apperr.CodeInvalidInput, "email and password are required")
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
	u, storedHash, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, "", "", apperr.Wrap(apperr.CodeInternal, "get user by email failed", err)
	}
	if err := comparePassword(storedHash, password); err != nil {
		return nil, "", "", apperr.New(apperr.CodeUnauthorized, "invalid credentials")
	}
	if s.tokenFn == nil {
		return u, "", "", nil
	}
	access, refresh, err := s.tokenFn(ctx, u.ID)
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


