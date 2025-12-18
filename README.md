## Backend web bán sách – Go + Postgres + MongoDB + Redis

### 1. Tech stack & kiến trúc

- **Ngôn ngữ**: Go 1.22  
- **Framework HTTP**: Gin  
- **DB chính (transaction)**: PostgreSQL – users, books, carts, orders  
- **DB document**: MongoDB – `book_details` (mô tả, tags)  
- **Cache / session**: Redis – cache book detail  
- **Auth**: JWT (HS256), middleware Gin bảo vệ route `cart`, `order`

### 2. Cấu trúc thư mục chính

- `cmd/api/main.go`: entrypoint, wiring tất cả module  
- `internal/config`: đọc config (env)  
- `internal/infra`: khởi tạo Postgres, MongoDB, Redis  
- `internal/http`: router + middleware JWT  
- `internal/user`: đăng ký, đăng nhập  
- `internal/book`: list/detail sách (Postgres + Mongo + Redis)  
- `internal/cart`: giỏ hàng (Postgres, cần JWT)  
- `internal/order`: checkout + xem chi tiết đơn hàng (Postgres, cần JWT)  
- `db/schema.sql`: schema Postgres  
- `db/seed.sql`: seed dữ liệu sách mẫu  
- `mongo_seed.js`: seed chi tiết sách trong MongoDB

### 3. Chạy hạ tầng

```bash
docker-compose up -d
```

Postgres: `localhost:5432` (user/pass: `postgres` / `postgres`, db `bookstore`)  
MongoDB: `localhost:27017`, db `bookstore`  
Redis: `localhost:6379`

### 4. Tạo schema & seed dữ liệu

```bash
# schema
psql "postgres://postgres:postgres@localhost:5432/bookstore?sslmode=disable" \
  -f db/schema.sql

# seed sách
psql "postgres://postgres:postgres@localhost:5432/bookstore?sslmode=disable" \
  -f db/seed.sql

# seed Mongo (book_details)
mongo --host localhost --port 27017 mongo_seed.js
```

### 5. Chạy API server

```bash
go run ./cmd/api
```

Server mặc định chạy trên `:8080` (có thể đổi qua env `HTTP_ADDRESS`).  
JWT secret đổi qua env `JWT_SECRET`.

### 6. Các API chính

- **User (public)**  
  - `POST /api/v1/users/register`  
  - `POST /api/v1/users/login` → trả `{ user, token }`

- **Book (public)**  
  - `GET /api/v1/books`  
  - `GET /api/v1/books/:id`

- **Cart (cần JWT – header `Authorization: Bearer <token>` )**  
  - `GET /api/v1/cart`  
  - `POST /api/v1/cart/items` – body: `{ "book_id": 1, "quantity": 2 }`  
  - `DELETE /api/v1/cart`

- **Order (cần JWT)**  
  - `POST /api/v1/orders/checkout`  
  - `GET /api/v1/orders/:id`


