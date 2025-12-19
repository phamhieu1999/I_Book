package user

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"project1/internal/apperr"
)

const (
	// LockoutKeyPrefix for Redis keys
	LockoutKeyPrefix = "user:lockout:"
	// MaxFailedAttempts before lockout
	MaxFailedAttempts = 5
	// LockoutDuration is how long the account is locked
	LockoutDuration = 15 * time.Minute
)

// LockoutService handles account lockout after failed login attempts
type LockoutService struct {
	redis *redis.Client
}

// NewLockoutService creates a new lockout service
func NewLockoutService(redis *redis.Client) *LockoutService {
	return &LockoutService{
		redis: redis,
	}
}

// CheckLockout checks if an account is locked
func (s *LockoutService) CheckLockout(ctx context.Context, email string) error {
	if s.redis == nil {
		return nil // Skip lockout if Redis is not available
	}

	key := LockoutKeyPrefix + email
	attempts, err := s.redis.Get(ctx, key).Int()
	if err == redis.Nil {
		return nil // No lockout
	}
	if err != nil {
		return nil // Ignore Redis errors, don't block login
	}

	if attempts >= MaxFailedAttempts {
		ttl, err := s.redis.TTL(ctx, key).Result()
		if err == nil && ttl > 0 {
			return apperr.New(apperr.CodeTooManyRequests, 
				"Account is locked due to too many failed login attempts. Please try again in "+ttl.String())
		}
		return apperr.New(apperr.CodeTooManyRequests, 
			"Account is locked due to too many failed login attempts. Please try again later.")
	}

	return nil
}

// RecordFailedAttempt records a failed login attempt
func (s *LockoutService) RecordFailedAttempt(ctx context.Context, email string) error {
	if s.redis == nil {
		return nil // Skip if Redis is not available
	}

	key := LockoutKeyPrefix + email
	attempts, err := s.redis.Incr(ctx, key).Result()
	if err != nil {
		return err
	}

	// Set expiration on first attempt
	if attempts == 1 {
		s.redis.Expire(ctx, key, LockoutDuration)
	}

	return nil
}

// ClearLockout clears the lockout for an email (on successful login)
func (s *LockoutService) ClearLockout(ctx context.Context, email string) error {
	if s.redis == nil {
		return nil // Skip if Redis is not available
	}

	key := LockoutKeyPrefix + email
	return s.redis.Del(ctx, key).Err()
}

// GetRemainingAttempts returns the number of remaining attempts before lockout
func (s *LockoutService) GetRemainingAttempts(ctx context.Context, email string) int {
	if s.redis == nil {
		return MaxFailedAttempts
	}

	key := LockoutKeyPrefix + email
	attempts, err := s.redis.Get(ctx, key).Int()
	if err == redis.Nil {
		return MaxFailedAttempts
	}
	if err != nil {
		return MaxFailedAttempts
	}

	remaining := MaxFailedAttempts - attempts
	if remaining < 0 {
		return 0
	}
	return remaining
}

