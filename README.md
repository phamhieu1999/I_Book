## Backend web bán sách – Go + Postgres + MongoDB + Redis

> 💡 **Gợi ý cải thiện**: Xem file `SUGGESTIONS.md` để biết các tính năng và cải thiện có thể thêm vào.

> 📬 **Postman Collection**: Import file `docs/Bookstore_API.postman_collection.json` vào Postman để test API dễ dàng.

> 📋 **Implementation Summary**: Xem file `IMPLEMENTATION_SUMMARY.md` để biết chi tiết các tính năng mới đã implement.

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

### 4. Tính năng chính

#### User & Authentication
- Đăng ký, đăng nhập (JWT + refresh token)
- Quản lý profile (get/update profile, đổi mật khẩu)
- Logout, refresh token

#### Book Catalog
- List sách (search, filter, pagination)
- Chi tiết sách (từ Postgres + MongoDB + cache Redis)
- Đánh giá sách (rate-limited)
- Admin CRUD sách

#### Shopping
- Giỏ hàng (add/remove items, clear)
- Checkout (với coupon, stock validation)
- Order management (list, detail, status tracking)
- Payment integration (mock: COD, credit card, e-wallet)
- Wishlist

#### Admin Features
- Quản lý sách (CRUD)
- Quản lý orders (list, update status, export CSV)
- Quản lý coupons (CRUD, stats)
- Dashboard & Analytics (revenue stats, top books)
- Inventory alerts (low stock, out of stock)

#### Notifications
- Order confirmation email (mock)
- Order status update email (mock)
- HTML email templates

### 5. Tạo schema & seed dữ liệu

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

**Lưu ý**: Nếu đã có database cũ, chạy migration:
```bash
psql "postgres://postgres:postgres@localhost:5432/bookstore?sslmode=disable" \
  -f db/migrations/001_add_payments_table.sql
```

### 6. Chạy API server

```bash
go run ./cmd/api
```

Server mặc định chạy trên `:8080` (có thể đổi qua env `HTTP_ADDRESS`).  
JWT secret đổi qua env `JWT_SECRET`.

### 7. API Documentation

**OpenAPI/Swagger Spec**: Xem file `docs/openapi.yaml` để có đầy đủ API documentation.

Để xem Swagger UI:
1. Cài đặt Swagger UI: `npm install -g swagger-ui-watcher` hoặc dùng Docker
2. Chạy: `swagger-ui-watcher docs/openapi.yaml` hoặc truy cập https://editor.swagger.io/ và paste nội dung file

### 8. Các API chính

Xem chi tiết đầy đủ tại `docs/openapi.yaml` và `docs/API_EXAMPLES.md`.

- **User (public)**  
  - `POST /api/v1/users/register` – Đăng ký user mới  
  - `POST /api/v1/users/login` → trả `{ user, access_token, refresh_token }`

- **Auth (public)**  
  - `POST /api/v1/auth/refresh` – Refresh access token  
  - `POST /api/v1/auth/logout` – Logout (revoke refresh token)

- **Book (public)**  
  - `GET /api/v1/books` – List sách (có search, filter, sort, pagination)  
  - `GET /api/v1/books/:id` – Chi tiết sách (có cache Redis)

- **Review (public + JWT)**  
  - `GET /api/v1/books/:id/reviews` – List reviews (public)  
  - `POST /api/v1/books/:id/reviews` – Tạo review (JWT, rate-limited)

- **Cart (cần JWT – header `Authorization: Bearer <token>`)**
  - `GET /api/v1/cart` – Lấy giỏ hàng  
  - `POST /api/v1/cart/items` – Thêm item: `{ "book_id": 1, "quantity": 2 }`  
  - `DELETE /api/v1/cart` – Xóa toàn bộ giỏ hàng

- **Order (cần JWT)**  
  - `GET /api/v1/orders` – List orders (cursor pagination: `?cursor=...&limit=20`)  
  - `POST /api/v1/orders/checkout` – Checkout: `{ "coupon_code": "..." }` (optional)  
  - `GET /api/v1/orders/:id` – Chi tiết order

- **Wishlist (cần JWT)**  
  - `GET /api/v1/wishlist` – List sách yêu thích  
  - `POST /api/v1/wishlist` – Thêm: `{ "book_id": 1 }`  
  - `DELETE /api/v1/wishlist/:book_id` – Xóa

- **Payment (cần JWT)**  
  - `POST /api/v1/payments` – Tạo payment  
  - `GET /api/v1/payments/:id` – Get payment  
  - `GET /api/v1/orders/:order_id/payment` – Get payment by order  
  - `POST /api/v1/payments/:id/process` – Process payment

- **Admin (cần JWT + role=admin)**  
  - **Books**: `POST /api/v1/admin/books`, `PUT /api/v1/admin/books/:id`, `DELETE /api/v1/admin/books/:id`  
  - **Coupons**: `GET /api/v1/admin/coupons`, `POST /api/v1/admin/coupons`, `GET /api/v1/admin/coupons/stats`, `PUT /api/v1/admin/coupons/:id`, `DELETE /api/v1/admin/coupons/:id`  
  - **Orders**: `GET /api/v1/admin/orders`, `GET /api/v1/admin/orders/:id`, `PUT /api/v1/admin/orders/:id/status`, `GET /api/v1/admin/orders/export`  
  - **Analytics**: `GET /api/v1/admin/analytics/revenue`, `GET /api/v1/admin/analytics/top-books`, `GET /api/v1/admin/analytics/dashboard`  
  - **Inventory**: `GET /api/v1/admin/inventory/low-stock`, `POST /api/v1/admin/inventory/check-out-of-stock`

### 9. Testing

```bash
make test
```

### 10. Environment Variables

Xem file `.env.example` để biết tất cả environment variables.

Chính:
- `HTTP_ADDRESS` - Server address (default: `:8080`)
- `POSTGRES_DSN` - PostgreSQL connection string
- `MONGO_URI` - MongoDB connection URI
- `MONGO_DB` - MongoDB database name
- `REDIS_ADDR` - Redis address
- `REDIS_PASSWORD` - Redis password
- `JWT_SECRET` - JWT secret key (CHANGE IN PRODUCTION!)
- `APP_ENV` - Environment (development/production)

### 11. Docker Deployment

Build và chạy với Docker:

```bash
# Build image
docker build -t bookstore-api:latest .

# Run với docker-compose
docker-compose up -d
```

Xem `DEPLOYMENT.md` để biết chi tiết về production deployment.

### 12. CI/CD

Project có GitHub Actions workflows:
- **CI**: Chạy tests, lint, build trên mỗi push/PR
- **CD**: Build và push Docker image khi push vào main branch

Xem `.github/workflows/` để biết chi tiết.


