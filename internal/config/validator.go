package config

import (
	"fmt"
	"os"
	"strconv"
)

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.HTTP.Address == "" {
		return fmt.Errorf("HTTP_ADDRESS is required")
	}

	if c.Postgres.DSN == "" {
		return fmt.Errorf("POSTGRES_DSN is required")
	}

	if c.Mongo.URI == "" {
		return fmt.Errorf("MONGO_URI is required")
	}

	if c.Mongo.Database == "" {
		return fmt.Errorf("MONGO_DB is required")
	}

	if c.Redis.Addr == "" {
		return fmt.Errorf("REDIS_ADDR is required")
	}

	if c.Auth.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}

	// Allow default secret in development mode
	appEnv := os.Getenv("APP_ENV")
	if c.Auth.JWTSecret == "dev-secret-change-me" && appEnv == "production" {
		return fmt.Errorf("JWT_SECRET must be changed from default value in production")
	}

	if c.Auth.JWTTTLMinutes <= 0 {
		return fmt.Errorf("JWT_TTL_MINUTES must be greater than 0")
	}

	if c.Auth.RefreshTTLDays <= 0 {
		return fmt.Errorf("REFRESH_TTL_DAYS must be greater than 0")
	}

	if c.HTTP.RequestTimeout < 0 {
		return fmt.Errorf("HTTP_REQUEST_TIMEOUT must be non-negative")
	}

	if c.HTTP.MaxRequestSize < 0 {
		return fmt.Errorf("HTTP_MAX_REQUEST_SIZE must be non-negative")
	}

	// Warn if timeout is too high
	if c.HTTP.RequestTimeout > 300 {
		return fmt.Errorf("HTTP_REQUEST_TIMEOUT is too high (max 300 seconds)")
	}

	// Warn if max request size is too high
	if c.HTTP.MaxRequestSize > 100*1024*1024 { // 100MB
		return fmt.Errorf("HTTP_MAX_REQUEST_SIZE is too high (max 100MB)")
	}

	return nil
}

// LoadAndValidate loads and validates configuration
func LoadAndValidate() (Config, error) {
	cfg := Load()
	if err := cfg.Validate(); err != nil {
		return cfg, fmt.Errorf("config validation failed: %w", err)
	}
	return cfg, nil
}

// GetEnvInt returns an integer from environment variable
func GetEnvInt(key string, defaultValue int) int {
	if v := getEnv(key, ""); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defaultValue
}

// GetEnvInt64 returns an int64 from environment variable
func GetEnvInt64(key string, defaultValue int64) int64 {
	if v := getEnv(key, ""); v != "" {
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
	}
	return defaultValue
}

// GetEnvBool returns a boolean from environment variable
func GetEnvBool(key string, defaultValue bool) bool {
	if v := getEnv(key, ""); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return defaultValue
}

