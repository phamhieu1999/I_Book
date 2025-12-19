# 🚀 Hướng dẫn Chạy Hệ thống Bookstore API

Hướng dẫn chi tiết từng bước để chạy hệ thống Bookstore API từ đầu.

## 📋 Mục lục

1. [Prerequisites](#prerequisites)
2. [Setup Environment](#setup-environment)
3. [Start Databases](#start-databases)
4. [Run Migrations](#run-migrations)
5. [Seed Data](#seed-data)
6. [Start API Server](#start-api-server)
7. [Test API](#test-api)
8. [Troubleshooting](#troubleshooting)

---

## 1. Prerequisites

### Yêu cầu hệ thống

- **Go**: Version 1.22+ ([Download](https://go.dev/dl/))
- **Docker & Docker Compose**: ([Install Docker](https://docs.docker.com/get-docker/))
- **PostgreSQL Client** (optional): `psql` để test database
- **MongoDB Client** (optional): `mongosh` để test database
- **Make** (optional): Để dùng Makefile commands

### Kiểm tra prerequisites

```bash
# Kiểm tra Go
go version
# Output: go version go1.22.x linux/amd64

# Kiểm tra Docker
docker --version
docker-compose --version

# Kiểm tra Make (optional)
make --version
```

---

## 2. Setup Environment

### 2.1. Clone/Download Project

```bash
cd /path/to/project1
```

### 2.2. Tạo file `.env` (optional)

Tạo file `.env` trong root directory để override default config:

```bash
cat > .env << 'EOF'
# HTTP Server
HTTP_ADDRESS=:8080
HTTP_REQUEST_TIMEOUT=30
HTTP_MAX_REQUEST_SIZE=10485760
ENABLE_BODY_LOGGING=false

# PostgreSQL
POSTGRES_DSN=postgres://postgres:postgres@localhost:5432/bookstore?sslmode=disable

# MongoDB
MONGO_URI=mongodb://localhost:27017
MONGO_DB=bookstore

# Redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=

# JWT Auth
JWT_SECRET=your-super-secret-key-change-in-production
JWT_TTL_MINUTES=60
REFRESH_TTL_DAYS=7

# App
APP_ENV=development
APP_VERSION=1.0.0
EOF
```

**⚠️ Lưu ý**: Thay đổi `JWT_SECRET` trong production!

### 2.3. Install Go Dependencies

```bash
go mod download
```

Hoặc nếu muốn verify:

```bash
go mod verify
```

---

## 3. Start Databases

### 3.1. Start với Docker Compose

```bash
# Start tất cả services (Postgres, MongoDB, Redis)
docker-compose up -d

# Kiểm tra services đang chạy
docker-compose ps
```

Output mong đợi:
```
NAME                STATUS              PORTS
postgres            Up 2 seconds         0.0.0.0:5432->5432/tcp
mongodb             Up 2 seconds        0.0.0.0:27017->27017/tcp
redis               Up 2 seconds        0.0.0.0:6379->6379/tcp
```

### 3.2. Verify Database Connections

#### PostgreSQL
```bash
# Test connection
docker-compose exec postgres psql -U postgres -d bookstore -c "SELECT version();"
```

Hoặc từ host:
```bash
psql -h localhost -U postgres -d bookstore -c "SELECT version();"
# Password: postgres
```

#### MongoDB
```bash
# Test connection
docker-compose exec mongodb mongosh --eval "db.version()"
```

#### Redis
```bash
# Test connection
docker-compose exec redis redis-cli ping
# Output: PONG
```

### 3.3. Stop Databases (khi cần)

```bash
docker-compose down
```

Để xóa data volumes:
```bash
docker-compose down -v
```

---

## 4. Run Migrations

### 4.1. Tạo Database Schema

```bash
# Option 1: Dùng psql trực tiếp
psql -h localhost -U postgres -d bookstore -f db/schema.sql

# Option 2: Dùng Docker
docker-compose exec postgres psql -U postgres -d bookstore -f /path/to/schema.sql

# Option 3: Copy file vào container và chạy
docker cp db/schema.sql $(docker-compose ps -q postgres):/tmp/schema.sql
docker-compose exec postgres psql -U postgres -d bookstore -f /tmp/schema.sql
```

### 4.2. Run Migrations

```bash
# Chạy tất cả migrations
./scripts/migrate.sh

# Hoặc chạy từng migration
psql -h localhost -U postgres -d bookstore -f db/migrations/001_add_payments_table.sql
psql -h localhost -U postgres -d bookstore -f db/migrations/002_add_2fa_table.sql
psql -h localhost -U postgres -d bookstore -f db/migrations/003_add_performance_indexes.sql
```

### 4.3. Verify Schema

```bash
# List all tables
psql -h localhost -U postgres -d bookstore -c "\dt"

# Check specific table
psql -h localhost -U postgres -d bookstore -c "\d users"
psql -h localhost -U postgres -d bookstore -c "\d books"
```

---

## 5. Seed Data

### 5.1. Seed PostgreSQL

```bash
# Option 1: Dùng script tự động
./scripts/seed_all.sh

# Option 2: Chạy thủ công
psql -h localhost -U postgres -d bookstore -f db/seed_complete.sql
```

### 5.2. Seed MongoDB

```bash
# Option 1: Dùng script tự động (đã chạy trong seed_all.sh)
./scripts/seed_all.sh

# Option 2: Chạy thủ công
mongosh bookstore mongo_seed_complete.js

# Hoặc với Docker
docker-compose exec mongodb mongosh bookstore /path/to/mongo_seed_complete.js
```

### 5.3. Verify Seed Data

#### PostgreSQL
```bash
psql -h localhost -U postgres -d bookstore << 'EOF'
SELECT 'Users' as table_name, COUNT(*) as count FROM users
UNION ALL
SELECT 'Books', COUNT(*) FROM books
UNION ALL
SELECT 'Orders', COUNT(*) FROM orders
UNION ALL
SELECT 'Coupons', COUNT(*) FROM coupons;
EOF
```

Expected output:
```
 table_name | count 
------------+-------
 Users      |     6
 Books      |    30
 Orders     |     5
 Coupons    |     8
```

#### MongoDB
```bash
mongosh bookstore --eval "
  print('Book Details: ' + db.book_details.countDocuments());
  print('Reviews: ' + db.reviews.countDocuments());
"
```

---

## 6. Start API Server

### 6.1. Build Application

```bash
# Build binary
go build -o bin/api ./cmd/api

# Hoặc dùng Make
make build
```

### 6.2. Run Application

```bash
# Option 1: Chạy trực tiếp
go run ./cmd/api/main.go

# Option 2: Chạy binary đã build
./bin/api

# Option 3: Dùng Make
make run
```

### 6.3. Verify Server Running

```bash
# Check health endpoint
curl http://localhost:8080/healthz

# Expected output:
# {"status":"ok","version":"1.0.0-dev","uptime":"5s","uptime_seconds":5,"time":"2024-12-19T10:00:00Z"}

# Check readiness
curl http://localhost:8080/readyz

# Expected output:
# {"status":"ready","version":"1.0.0-dev","uptime":"5s",...}
```

### 6.4. Check Logs

Server sẽ log ra console với structured logging. Bạn sẽ thấy:
```
{"level":"info","msg":"Starting HTTP server","address":":8080"}
{"level":"info","msg":"HTTP server started"}
```

---

## 7. Test API

### 7.1. Register User

```bash
curl -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "name": "Test User",
    "password": "Password123!"
  }'
```

### 7.2. Login

```bash
curl -X POST http://localhost:8080/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "password": "Password123!"
  }'
```

Response sẽ có `access_token` và `refresh_token`. Lưu lại để dùng cho các request tiếp theo.

### 7.3. Get Books (Public)

```bash
curl http://localhost:8080/api/v1/books
```

### 7.4. Get Book Detail

```bash
curl http://localhost:8080/api/v1/books/1
```

### 7.5. Authenticated Request

```bash
# Lấy access_token từ login response
TOKEN="your_access_token_here"

# Get user profile
curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer $TOKEN"

# Get cart
curl http://localhost:8080/api/v1/cart \
  -H "Authorization: Bearer $TOKEN"
```

### 7.6. Admin Endpoints

```bash
# Login as admin
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@bookstore.com","password":"Password123!"}' \
  | jq -r '.access_token')

# Get dashboard stats
curl http://localhost:8080/api/v1/admin/analytics/dashboard \
  -H "Authorization: Bearer $ADMIN_TOKEN"

# Get all orders
curl http://localhost:8080/api/v1/admin/orders \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

### 7.7. Dùng Postman Collection

1. Import file `docs/Bookstore_API.postman_collection.json` vào Postman
2. Set environment variable `base_url` = `http://localhost:8080`
3. Chạy request "Register" hoặc "Login" để lấy token
4. Token sẽ tự động được lưu vào environment variable
5. Các request sau sẽ tự động dùng token

---

## 8. Development Workflow

### 8.1. Hot Reload (Development)

Cài đặt Air:
```bash
go install github.com/cosmtrek/air@latest
```

Tạo file `.air.toml`:
```toml
root = "."
testdata_dir = "testdata"
tmp_dir = "tmp"

[build]
  cmd = "go run ./cmd/api/main.go"
  bin = "tmp/main"
  include_ext = ["go", "tpl", "tmpl", "html"]
  exclude_dir = ["assets", "tmp", "vendor", "testdata"]
  include_dir = []
  exclude_file = []
  log = "errors"
  poll = false
  poll_interval = 0
  delay = 0
  stop_on_error = false
  send_interrupt = false
  kill_delay = "0s"
  rerun = false
  rerun_delay = 500
```

Chạy với Air:
```bash
air
```

### 8.2. Run Tests

```bash
# Run all tests
go test ./...

# Run với coverage
go test -cover ./...

# Run specific package
go test ./internal/user/...

# Run với verbose
go test -v ./...
```

### 8.3. Linting

```bash
# Install golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run lint
golangci-lint run

# Hoặc dùng Make
make lint
```

---

## 9. Production Deployment

### 9.1. Build Production Binary

```bash
# Build với optimizations
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o bin/api ./cmd/api

# Hoặc dùng Make
make build
```

### 9.2. Docker Build

```bash
# Build Docker image
docker build -t bookstore-api:latest .

# Run container
docker run -d \
  --name bookstore-api \
  -p 8080:8080 \
  --env-file .env \
  bookstore-api:latest
```

### 9.3. Docker Compose Production

```bash
# Sử dụng docker-compose.prod.yml
docker-compose -f docker-compose.prod.yml up -d
```

---

## 10. Troubleshooting

### 10.1. Database Connection Issues

**Lỗi**: `connection refused` hoặc `timeout`

**Giải pháp**:
```bash
# Kiểm tra Docker containers
docker-compose ps

# Kiểm tra logs
docker-compose logs postgres
docker-compose logs mongodb
docker-compose logs redis

# Restart services
docker-compose restart
```

### 10.2. Port Already in Use

**Lỗi**: `bind: address already in use`

**Giải pháp**:
```bash
# Tìm process đang dùng port
lsof -i :8080
# hoặc
netstat -tulpn | grep 8080

# Kill process
kill -9 <PID>

# Hoặc đổi port trong .env
HTTP_ADDRESS=:8081
```

### 10.3. Migration Errors

**Lỗi**: `relation already exists` hoặc `duplicate key`

**Giải pháp**:
```bash
# Drop và recreate database
docker-compose exec postgres psql -U postgres -c "DROP DATABASE IF EXISTS bookstore;"
docker-compose exec postgres psql -U postgres -c "CREATE DATABASE bookstore;"

# Chạy lại migrations
./scripts/migrate.sh
```

### 10.4. Seed Data Issues

**Lỗi**: Foreign key constraint violations

**Giải pháp**:
```bash
# Đảm bảo đã chạy schema và migrations trước
psql -h localhost -U postgres -d bookstore -f db/schema.sql
./scripts/migrate.sh

# Sau đó mới seed
./scripts/seed_all.sh
```

### 10.5. JWT Token Issues

**Lỗi**: `invalid token` hoặc `token expired`

**Giải pháp**:
- Kiểm tra `JWT_SECRET` trong config
- Đảm bảo token chưa hết hạn (default: 60 minutes)
- Dùng refresh token để lấy access token mới

### 10.6. Redis Connection Issues

**Lỗi**: Redis không kết nối được

**Giải pháp**:
```bash
# Kiểm tra Redis
docker-compose exec redis redis-cli ping

# Nếu Redis không available, một số tính năng sẽ bị disable:
# - Response caching
# - Rate limiting
# - Account lockout
# Nhưng API vẫn chạy được
```

### 10.7. MongoDB Connection Issues

**Lỗi**: MongoDB connection failed

**Giải pháp**:
```bash
# Kiểm tra MongoDB
docker-compose exec mongodb mongosh --eval "db.version()"

# Kiểm tra logs
docker-compose logs mongodb
```

---

## 11. Quick Commands Reference

### Start Everything
```bash
# 1. Start databases
docker-compose up -d

# 2. Run migrations
./scripts/migrate.sh

# 3. Seed data
./scripts/seed_all.sh

# 4. Start API
go run ./cmd/api/main.go
```

### Stop Everything
```bash
# Stop API (Ctrl+C)

# Stop databases
docker-compose down
```

### Reset Everything
```bash
# Stop và xóa data
docker-compose down -v

# Start lại
docker-compose up -d

# Migrate và seed
./scripts/migrate.sh
./scripts/seed_all.sh
```

### Useful Commands
```bash
# View API logs
# (Logs hiển thị trong console khi chạy go run)

# View database logs
docker-compose logs -f postgres
docker-compose logs -f mongodb
docker-compose logs -f redis

# Access database shell
docker-compose exec postgres psql -U postgres -d bookstore
docker-compose exec mongodb mongosh bookstore

# Check API health
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

---

## 12. Next Steps

Sau khi hệ thống đã chạy:

1. **Test API**: Dùng Postman collection để test tất cả endpoints
2. **Explore Admin Dashboard**: Truy cập `http://localhost:8080/admin`
3. **Read Documentation**: 
   - `README.md` - Overview
   - `ARCHITECTURE.md` - Kiến trúc hệ thống
   - `docs/API_EXAMPLES.md` - API examples
   - `docs/openapi.yaml` - OpenAPI spec
4. **Customize**: Thay đổi config trong `.env` nếu cần
5. **Develop**: Bắt đầu phát triển tính năng mới

---

## 📞 Support

Nếu gặp vấn đề:
1. Kiểm tra logs của services
2. Xem Troubleshooting section
3. Verify prerequisites đã đầy đủ
4. Kiểm tra ports không bị conflict

---

**Last Updated**: 2024-12-19

