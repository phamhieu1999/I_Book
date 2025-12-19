## 🚀 Hướng dẫn chạy Bookstore API trên máy local (từ đầu đến cuối)

File này gom tất cả các bước cần thiết để bạn:

- Start hạ tầng (Postgres, MongoDB, Redis) bằng Docker  
- Migrate + seed dữ liệu  
- Chạy API server  
- Mở Swagger UI để test  
- Xem dữ liệu trong Postgres / MongoDB / Redis  
- Chạy auto test API bằng Postman Collection (Newman)

---

## 1. Chuẩn bị môi trường

### 1.1. Cài đặt bắt buộc

- **Go**: 1.22+  
- **Docker & Docker Compose**  

Kiểm tra:

```bash
go version
docker --version
docker compose version
```

### 1.2. (Tuỳ chọn) Cài Newman để auto test API

```bash
npm install -g newman
```

---

## 2. Clone project & tải dependencies

```bash
cd /home/hieupv
cd project1

go mod download
```

---

## 3. Start hạ tầng bằng Docker (Postgres, MongoDB, Redis)

Trong thư mục `project1`:

```bash
docker compose up -d
```

Kiểm tra:

```bash
docker compose ps
```

Kỳ vọng:

- Postgres: `0.0.0.0:5433->5432/tcp` (container `bookstore-postgres`)  
- MongoDB: `0.0.0.0:27017->27017/tcp` (container `bookstore-mongo`)  
- Redis: `0.0.0.0:6380->6379/tcp` (container `bookstore-redis`)  

---

## 4. Migrate & Seed dữ liệu

### 4.1. Chạy migrate (+ seed Postgres cơ bản)

```bash
./scripts/migrate.sh --seed
```

Nếu muốn chỉ migrate (không seed):

```bash
./scripts/migrate.sh
```

### 4.2. Seed đầy đủ (Postgres + MongoDB)

```bash
./scripts/seed_all.sh
```

Script này sẽ:

- Seed Postgres: users, books, coupons, orders, payments, wishlists, cart items  
- Seed MongoDB: book_details, reviews  

Bạn sẽ thấy summary tương tự:

- Users: 6 (1 admin, 5 users)  
- Books: 30  
- Coupons: 8  
- Orders: 5  
- ...

---

## 5. Chạy API server

### 5.1. Chạy ở chế độ development

```bash
APP_ENV=development go run ./cmd/api
```

API mặc định chạy ở:

- **Base URL**: `http://localhost:8080`

Trong terminal sẽ log các route Gin đã đăng ký.

### 5.2. Kiểm tra health

Mở terminal khác:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

---

## 6. Mở Swagger UI để test API

Swagger sử dụng file spec: `docs/openapi.yaml`.

### 6.1. Chạy Swagger UI bằng Docker

Trong thư mục `project1`:

```bash
docker run -d --name swagger-ui -p 8081:8080 \
  -e SWAGGER_JSON=/openapi.yaml \
  -v $(pwd)/docs/openapi.yaml:/openapi.yaml \
  swaggerapi/swagger-ui
```

Kiểm tra:

```bash
docker ps | grep swagger-ui
```

### 6.2. Mở trên trình duyệt

- Swagger UI: `http://localhost:8081`  
- API server: `http://localhost:8080`

**Restart Swagger khi cần:**

```bash
docker restart swagger-ui
```

---

## 7. Xem nhanh dữ liệu trong Postgres / MongoDB / Redis

### 7.1. PostgreSQL (container `bookstore-postgres`, host port 5433)

#### Vào psql trong container

```bash
docker exec -it bookstore-postgres psql -U postgres -d bookstore
```

Trong `psql`:

```sql
-- Liệt kê bảng
\dt

-- Xem 10 dòng đầu mỗi bảng
SELECT * FROM users LIMIT 10;
SELECT * FROM books LIMIT 10;
SELECT * FROM orders LIMIT 10;
SELECT * FROM coupons LIMIT 10;
SELECT * FROM carts LIMIT 10;
SELECT * FROM cart_items LIMIT 10;
SELECT * FROM wishlists LIMIT 10;

-- Đếm số bản ghi
SELECT COUNT(*) FROM users;
SELECT COUNT(*) FROM books;
SELECT COUNT(*) FROM orders;

-- Thoát
\q
```

#### Chạy lệnh nhanh từ host

```bash
PGPASSWORD=postgres psql -h localhost -p 5433 -U postgres -d bookstore -c "SELECT * FROM users LIMIT 10;"

PGPASSWORD=postgres psql -h localhost -p 5433 -U postgres -d bookstore -c "\dt"
```

---

### 7.2. MongoDB (container `bookstore-mongo`, host port 27017)

#### Vào `mongosh` trong container

```bash
docker exec -it bookstore-mongo mongosh bookstore
```

Trong `mongosh`:

```javascript
// Liệt kê collections
show collections;

// Xem 5 document đầu
db.book_details.find().limit(5);
db.reviews.find().limit(5);

// Đếm số document
db.book_details.countDocuments();
db.reviews.countDocuments();
```

#### Chạy nhanh từ host

```bash
mongosh "mongodb://localhost:27017/bookstore" --eval "db.book_details.find().limit(5).forEach(printjson)"
```

---

### 7.3. Redis (container `bookstore-redis`, host port 6380)

Redis chủ yếu dùng cho cache + rate limiting, **không cần seed thủ công**.

#### Vào `redis-cli` trong container

```bash
docker exec -it bookstore-redis redis-cli
```

Trong `redis-cli`:

```text
PING           # kiểm tra kết nối
DBSIZE         # số lượng keys
KEYS *         # (dev) liệt kê toàn bộ keys
KEYS book:*    # ví dụ: key bắt đầu bằng book:

GET some:key
HGETALL user:1

QUIT           # thoát
```

#### Từ host (nếu đã cài redis-cli)

```bash
redis-cli -h localhost -p 6380 ping
redis-cli -h localhost -p 6380 dbsize
redis-cli -h localhost -p 6380 keys '*'
```

#### Reset Redis (xoá toàn bộ cache)

```bash
docker exec -it bookstore-redis redis-cli FLUSHALL
```

---

## 8. Auto test API bằng Postman Collection (Newman)

### 8.1. Điều kiện

- API server đang chạy ở `http://localhost:8080`
- Đã cài Newman:

```bash
npm install -g newman
```

### 8.2. Chạy toàn bộ collection

Trong thư mục `project1`:

```bash
newman run docs/Bookstore_API.postman_collection.json \
  --env-var base_url=http://localhost:8080 \
  --reporters cli
```

### 8.3. Xuất report HTML

```bash
newman run docs/Bookstore_API.postman_collection.json \
  --env-var base_url=http://localhost:8080 \
  --reporters cli,html \
  --reporter-html-export newman-report.html
```

Mở file `newman-report.html` bằng trình duyệt để xem kết quả.

---

## 9. Flow tóm tắt (copy-paste nhanh)

```bash
cd /home/hieupv/project1

# 1. Start hạ tầng
docker compose up -d

# 2. Migrate + seed
./scripts/migrate.sh --seed
./scripts/seed_all.sh

# 3. Chạy API
APP_ENV=development go run ./cmd/api

# 4. (Tuỳ chọn) Chạy Swagger UI ở terminal khác
docker run -d --name swagger-ui -p 8081:8080 \
  -e SWAGGER_JSON=/openapi.yaml \
  -v $(pwd)/docs/openapi.yaml:/openapi.yaml \
  swaggerapi/swagger-ui

# 5. (Tuỳ chọn) Auto test API (terminal khác)
newman run docs/Bookstore_API.postman_collection.json \
  --env-var base_url=http://localhost:8080 \
  --reporters cli
```

---

## 10. Troubleshooting nhanh

- **Port 5433/6380 bị chiếm**  
  → Kiểm tra:
  ```bash
  docker compose ps
  ```
  Đảm bảo không có Postgres/Redis khác chiếm 5432/6379 trên host.

- **API không start, lỗi JWT_SECRET**  
  → Đang chạy `APP_ENV=development` nên đã cho phép secret mặc định, nếu bạn đổi sang production thì đặt biến môi trường:
  ```bash
  export JWT_SECRET="some-strong-secret"
  export APP_ENV=production
  ```

- **Swagger báo lỗi duplicated key**  
  → Đã fix trong `docs/openapi.yaml`, nếu chỉnh sửa thêm, đảm bảo không lặp key trong cùng một block YAML.


