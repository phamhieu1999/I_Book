package config

import (
	"os"
)

type HTTPConfig struct {
	Address           string
	RequestTimeout    int // seconds
	MaxRequestSize    int64 // bytes
	EnableBodyLogging bool
}

type PostgresConfig struct {
	DSN string
}

type MongoConfig struct {
	URI      string
	Database string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type AuthConfig struct {
	JWTSecret     string
	JWTTTLMinutes int
	RefreshTTLDays int
}

type Config struct {
	HTTP     HTTPConfig
	Postgres PostgresConfig
	Mongo    MongoConfig
	Redis    RedisConfig
	Auth     AuthConfig
}

func Load() Config {
	return Config{
		HTTP: HTTPConfig{
			Address:           getEnv("HTTP_ADDRESS", ":8080"),
			RequestTimeout:    GetEnvInt("HTTP_REQUEST_TIMEOUT", 30), // 30 seconds default
			MaxRequestSize:    GetEnvInt64("HTTP_MAX_REQUEST_SIZE", 10*1024*1024), // 10MB default
			EnableBodyLogging: GetEnvBool("ENABLE_BODY_LOGGING", false),
		},
		Postgres: PostgresConfig{
			DSN: getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5433/bookstore?sslmode=disable"),
		},
		Mongo: MongoConfig{
			URI:      getEnv("MONGO_URI", "mongodb://localhost:27017"),
			Database: getEnv("MONGO_DB", "bookstore"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6380"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       0,
		},
		Auth: AuthConfig{
			JWTSecret:     getEnv("JWT_SECRET", "dev-secret-change-me"),
			JWTTTLMinutes: 60,
			RefreshTTLDays: 7,
		},
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}


