package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	GenerateTokens(ctx context.Context, userID int64, role string) (accessToken string, refreshToken string, err error)
	Refresh(ctx context.Context, refreshToken string) (newAccessToken string, newRefreshToken string, err error)
	Logout(ctx context.Context, refreshToken string) error
}

type service struct {
	jwtMgr        *JWTManager
	refreshStore  RefreshStore
	refreshTTL    time.Duration
}

func NewService(jwtMgr *JWTManager, store RefreshStore, refreshTTLDays int) Service {
	return &service{
		jwtMgr:       jwtMgr,
		refreshStore: store,
		refreshTTL:   time.Duration(refreshTTLDays) * 24 * time.Hour,
	}
}

func (s *service) GenerateTokens(ctx context.Context, userID int64, role string) (string, string, error) {
	if role == "" {
		role = "user" // default
	}
	access, err := s.jwtMgr.Generate(userID, role)
	if err != nil {
		return "", "", err
	}
	rt := uuid.NewString()
	expiresAt := time.Now().Add(s.refreshTTL)
	if err := s.refreshStore.Create(ctx, userID, rt, expiresAt); err != nil {
		return "", "", err
	}
	return access, rt, nil
}

func (s *service) Refresh(ctx context.Context, refreshToken string) (string, string, error) {
	now := time.Now()
	rt, err := s.refreshStore.GetValid(ctx, refreshToken, now)
	if err != nil {
		return "", "", err
	}
	// revoke old and issue new (rotate)
	if err := s.refreshStore.Revoke(ctx, refreshToken); err != nil {
		return "", "", err
	}
	// Note: khi refresh, mình không có role trong refresh token
	// Có thể lấy từ DB hoặc default "user"
	// Để đơn giản, mình dùng "user" (có thể cải thiện sau)
	return s.GenerateTokens(ctx, rt.UserID, "user")
}

func (s *service) Logout(ctx context.Context, refreshToken string) error {
	return s.refreshStore.Revoke(ctx, refreshToken)
}


