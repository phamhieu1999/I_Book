# Quick Start Guide

Hướng dẫn nhanh để chạy Bookstore API.

## 📋 Prerequisites

- Go 1.22+
- PostgreSQL 16+
- MongoDB 7+
- Redis 7+
- Docker & Docker Compose (optional)

## 🚀 Quick Start

### 1. Clone và Setup

```bash
cd project1
go mod download
```

### 2. Start Infrastructure (Docker)

```bash
docker-compose up -d
```

Services sẽ chạy trên:
- PostgreSQL: `localhost:5433`
- MongoDB: `localhost:27017`
- Redis: `localhost:6380`

### 3. Setup Database

#### Option A: Sử dụng migration script

```bash
# Set environment variables (optional, defaults work with docker-compose)
export DB_HOST=localhost
export DB_PORT=5433
export DB_NAME=bookstore
export DB_USER=postgres
export DB_PASSWORD=postgres

# Run migrations
./scripts/migrate.sh

# Run with seed data
./scripts/migrate.sh --seed
```

#### Option B: Manual

```bash
# PostgreSQL
psql -h localhost -U postgres -d bookstore -f db/schema.sql
psql -h localhost -U postgres -d bookstore -f db/migrations/001_add_payments_table.sql
psql -h localhost -U postgres -d bookstore -f db/migrations/002_add_2fa_table.sql
psql -h localhost -U postgres -d bookstore -f db/migrations/003_add_performance_indexes.sql
psql -h localhost -U postgres -d bookstore -f db/seed.sql

# MongoDB
mongosh mongodb://localhost:27017/bookstore mongo_seed.js
```

### 4. Configure Environment

Tạo file `.env` (hoặc export environment variables):

```bash
# HTTP
HTTP_ADDRESS=:8080

# PostgreSQL
POSTGRES_DSN=postgres://postgres:postgres@localhost:5433/bookstore?sslmode=disable

# MongoDB
MONGO_URI=mongodb://localhost:27017
MONGO_DATABASE=bookstore

# Redis
REDIS_ADDR=localhost:6380
REDIS_PASSWORD=
REDIS_DB=0

# Auth
JWT_SECRET=your-secret-key-change-in-production
JWT_TTL_MINUTES=15
REFRESH_TTL_DAYS=7

# App
APP_ENV=development
```

### 5. Run Application

```bash
# Development
go run ./cmd/api

# Or build and run
go build -o api ./cmd/api
./api
```

API sẽ chạy tại: `http://localhost:8080`

### 6. Test API

#### Option A: Postman

1. Import `docs/Bookstore_API.postman_collection.json` vào Postman
2. Set environment variable `base_url` = `http://localhost:8080`
3. Test các endpoints

#### Option B: curl

```bash
# Register
curl -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","name":"John Doe","password":"password123"}'

# Login
curl -X POST http://localhost:8080/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'

# Get books (public)
curl http://localhost:8080/api/v1/books

# Health check
curl http://localhost:8080/healthz
```

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific package tests
go test ./internal/user/...
```

## 📊 Monitoring

- **Health**: `http://localhost:8080/healthz` (liveness)
- **Readiness**: `http://localhost:8080/readyz` (checks DB, Redis)
- **Metrics**: `http://localhost:8080/metrics` (Prometheus)

## 🔧 Development

### Hot Reload (optional)

Install Air:
```bash
go install github.com/cosmtrek/air@latest
```

Run with Air:
```bash
air
```

### Database Migrations

Tạo migration mới:
```bash
# Create new migration file
touch db/migrations/004_your_migration.sql
```

Chạy migration:
```bash
./scripts/migrate.sh
```

### Background Jobs

Background jobs tự động start khi application start:
- **Coupon Cleanup**: Daily (24h)
- **Cache Warming**: Every 6 hours
- **Analytics Refresh**: Every hour

Check logs để xem job execution.

## 🐛 Troubleshooting

### Database Connection Issues

```bash
# Test PostgreSQL connection
psql -h localhost -U postgres -d bookstore -c "SELECT 1;"

# Test MongoDB connection
mongosh mongodb://localhost:27017/bookstore --eval "db.stats()"

# Test Redis connection
redis-cli -h localhost ping
```

### Port Already in Use

```bash
# Find process using port 8080
lsof -i :8080

# Kill process
kill -9 <PID>
```

### Migration Errors

```bash
# Check if tables exist
psql -h localhost -U postgres -d bookstore -c "\dt"

# Drop and recreate (WARNING: deletes all data)
psql -h localhost -U postgres -d bookstore -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
./scripts/migrate.sh --seed
```

## 📚 Next Steps

- Xem `README.md` để biết chi tiết về API
- Xem `ARCHITECTURE.md` để hiểu kiến trúc hệ thống
- Xem `IMPLEMENTATION_SUMMARY.md` để biết các tính năng mới
- Xem `SUGGESTIONS.md` để biết các cải thiện có thể thêm

## 🚢 Production Deployment

Xem `DEPLOYMENT.md` để biết hướng dẫn deploy lên production.

---

**Happy Coding! 🎉**

