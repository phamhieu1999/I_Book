## Kiến trúc backend web bán sách (Go + Postgres + MongoDB + Redis)

### 1. Tổng quan

Service được xây theo kiểu **modular monolith**, tách rõ:

- **Transport**: HTTP (Gin) – `internal/http`
- **Business logic**: service cho từng domain – `internal/user`, `book`, `cart`, `order`, `review`, `wishlist`, `coupon`, `payment`, `analytics`, `inventory`
- **Data access**: repository Postgres/Mongo/Redis – trong từng domain + `internal/infra`
- **Cross‑cutting**: auth/JWT, rate‑limit, logging, metrics, config, healthcheck, notification, email templates

### 2. Domain & luồng chính

#### 2.1. User & Auth

- Bảng `users` (Postgres) lưu thông tin user và password hash (`bcrypt`).
- Flow:
  - **Đăng ký**: `POST /api/v1/users/register`
    - Handler → `user.Service.Register` → `user.Repository.Create`.
  - **Đăng nhập**: `POST /api/v1/users/login`
    - Handler → `user.Service.Login`:
      - Lấy user theo email, so sánh password bằng `bcrypt`.
      - Gọi `auth.Service.GenerateTokens` → sinh **access token (JWT)** + **refresh token** (UUID, lưu DB).
    - Response: `{ user, access_token, refresh_token }`.
  - **Refresh token**: `POST /api/v1/auth/refresh`
    - Handler → `auth.Service.Refresh`:
      - Validate `refresh_tokens` (Postgres), revoke token cũ, sinh cặp token mới.
  - **Logout**: `POST /api/v1/auth/logout`
    - Handler → `auth.Service.Logout` → `revoked = TRUE` cho token.
  - **Get Profile**: `GET /api/v1/users/me`
    - Handler → `user.Service.GetProfile` → `user.Repository.GetByID`.
  - **Update Profile**: `PUT /api/v1/users/me`
    - Handler → `user.Service.UpdateProfile` → `user.Repository.Update` (name, email).
  - **Change Password**: `PUT /api/v1/users/me/password`
    - Handler → `user.Service.ChangePassword`:
      - Verify old password với `GetByIDWithHash`.
      - Hash new password bằng `bcrypt`.
      - Update password hash.

JWT được verify qua `AuthMiddleware`, set `userID` và `role` vào Gin context.

#### 2.2. Book & detail & review

- Bảng `books` (Postgres): dữ liệu core (title, author, price, stock,…).
- Collection `book_details` (MongoDB): description, tags, metadata linh hoạt.
- Collection `reviews` (MongoDB): review/rating theo sách.
- Redis cache:
  - Key `book:{id}` lưu `BookWithDetail` (core + detail + review summary).

Flow `GET /api/v1/books/:id`:

1. `book.Handler.GetByID` → `book.Service.GetByID`.
2. `BookService`:
   - Thử đọc cache Redis.
   - Nếu miss:
     - Lấy core từ Postgres (`BookCoreRepo`).
     - Lấy detail từ Mongo (`BookDetailRepo`).
     - Lấy `Summary` từ `review.Service.GetSummary` (aggregate Mongo).
     - Gộp thành `BookWithDetail` + set cache (TTL).

Flow review:

- `GET /api/v1/books/:id/reviews`: đọc list review từ Mongo (phân trang đơn giản).
- `POST /api/v1/books/:id/reviews` (JWT + rate‑limit theo user):
  - `review.Service.Create` validate rating và insert document Mongo.

#### 2.3. Cart & Order

- Postgres:
  - `carts(user_id PK)` + `cart_items(cart_user_id, book_id, quantity, price)`.
  - `orders(id, user_id, total_amount, status, created_at)` + `order_items(order_id, book_id, quantity, price)`.

Flow giỏ hàng:

- `GET /api/v1/cart`:
  - `cart.Service.GetCart` đọc từ `cart_items` theo user.
- `POST /api/v1/cart/items`:
  - `cart.Service.AddItem`:
    - Lấy book từ Postgres, check `stock >= qty`.
    - Gọi `CartRepository.AddOrUpdateItem` (UPSERT).
  - Không trừ stock ở bước này (chỉ khi checkout).

Flow checkout:

- `POST /api/v1/orders/checkout` (JWT):
  - `order.Service.Checkout`:
    1. Lấy giỏ hàng từ `cartRepo`.
    2. Với từng item:
       - Lấy book từ Postgres, validate stock.
       - Tính tổng tiền.
    3. **Apply coupon** (nếu có):
       - `coupon.Service.ValidateAndApply`:
         - Check expiration, usage limit, min order value.
         - Tính discount (percent hoặc fixed).
    4. Bắt đầu **transaction Postgres**:
       - Trừ stock trong `books` bằng `UPDATE ... WHERE id = $2 AND stock >= $1` (với `RowsAffected()` check).
       - Ghi `orders` + `order_items` (có `coupon_code`).
       - Xoá `cart_items` của user.
    5. Commit transaction.
    6. **After commit**:
       - Increment coupon usage (best-effort).
       - Send order confirmation email (async, `notification.Service`).

Stock và tiền vì thế luôn nhất quán trong Postgres.

#### 2.4. Payment

- Bảng `payments` (Postgres): `order_id`, `method`, `amount`, `status`, `transaction_id`.

Flow payment:

- `POST /api/v1/payments`:
  - `payment.Service.Create`:
    - Validate method (cod, credit_card, e_wallet).
    - Check duplicate payment cho order.
    - Tạo payment với status `pending` (hoặc `processing` cho COD).
    - **Auto-process COD** (async goroutine sau 2s).
- `POST /api/v1/payments/:id/process`:
  - `payment.Service.Process`:
    - Mock payment gateway (trong production sẽ gọi gateway thật).
    - Update status thành `completed` với `transaction_id`.

#### 2.5. Wishlist

- Bảng `wishlists` (Postgres): `user_id`, `book_id`, `created_at`.

Flow:
- `GET /api/v1/wishlist`: JOIN với `books` để lấy book details.
- `POST /api/v1/wishlist`: Add book to wishlist.
- `DELETE /api/v1/wishlist/:book_id`: Remove from wishlist.

#### 2.6. Coupon

- Bảng `coupons` (Postgres): `code`, `discount_type`, `discount_value`, `min_order_value`, `max_usage`, `used_count`, `expires_at`.

Flow:
- Admin tạo: `POST /api/v1/admin/coupons` → validate và insert.
- User apply: Trong checkout flow (xem 2.3).
- Admin quản lý: List, update, delete, stats.

#### 2.7. Admin Features

**Admin Orders:**
- `GET /api/v1/admin/orders`: List tất cả orders (filter theo status, user_id, date range).
- `GET /api/v1/admin/orders/:id`: Get order detail (không cần user_id check).
- `PUT /api/v1/admin/orders/:id/status`: Update status → gửi notification email.
- `GET /api/v1/admin/orders/export`: Export CSV.

**Admin Analytics:**
- `GET /api/v1/admin/analytics/revenue`: Revenue stats (day/week/month/all) với breakdown.
- `GET /api/v1/admin/analytics/top-books`: Top selling books (theo quantity, revenue).
- `GET /api/v1/admin/analytics/dashboard`: Tổng hợp stats (revenue, orders, users, top books).

**Admin Inventory:**
- `GET /api/v1/admin/inventory/low-stock`: Check books với stock <= threshold.
- `POST /api/v1/admin/inventory/check-out-of-stock`: Check và report out of stock books.

### 3. Hạ tầng & cross‑cutting

#### 3.1. Config & khởi tạo

- `internal/config`: đọc env cho HTTP, Postgres, Mongo, Redis, Auth (JWT secret, TTL, refresh TTL).
- `cmd/api/main.go`:
  - Khởi tạo:
    - Logger Zap (`internal/logger`).
    - Postgres (`internal/infra/postgres` – `pgxpool`).
    - MongoDB (`internal/infra/mongo`).
    - Redis (`internal/infra/redis`).
    - JWT manager + `auth.Service` (access + refresh token).
    - Notification service (mock email).
  - Wiring:
    - Repo Postgres/Mongo/Redis → Service (user, book, cart, order, review, wishlist, coupon, payment, analytics, inventory) → Handler → Router.
    - Dependency injection: `order.Service` nhận `couponSvc`, `userRepo`, `notificationSvc`.
    - `order.AdminService` nhận `userRepo`, `notificationSvc` để gửi email khi status thay đổi.

#### 3.2. HTTP middleware

- `RequestIDMiddleware`:
  - Lấy/gán `X-Request-ID`, lưu vào context, thêm vào log.
- `LoggingMiddleware`:
  - Dùng Zap log method, path, status, latency, userID, requestID.
- `MetricsMiddleware`:
  - Prometheus:
    - `http_requests_total{method, path, status}`.
    - `http_request_duration_seconds{method, path}`.
- `AuthMiddleware`:
  - Đọc header `Authorization: Bearer <token>`, verify JWT, set `userID` và `role` vào context.
- `AdminMiddleware`:
  - Check `role == "admin"` từ context, abort với 403 nếu không phải admin.
- `RateLimitMiddleware`:
  - Sử dụng Redis (`internal/ratelimit`) để INCR key theo IP/userID + window.
  - Áp dụng cho: login (10 req/min), review (30 req/min).

#### 3.3. Healthcheck & metrics

- `/healthz` (liveness): trả `{"status":"ok"}` – dùng k8s liveness probe.
- `/readyz` (readiness): ping Postgres + Redis, trả 200 nếu ok, 503 nếu degraded.
- `/metrics`: export metrics Prometheus.

### 4. Data store & vai trò

- **Postgres** – system of record:
  - User, book core, cart, order, refresh token, wishlist, coupons, payments.
  - Dùng transaction cho luồng tiền & stock.
  - Indexes: `books(title)` (GIN), `orders(user_id, created_at DESC)`, `cart_items(cart_user_id)`, `order_items(order_id)`, `payments(order_id)`.
- **MongoDB** – document linh hoạt:
  - `book_details`, `reviews`.
  - Hợp cho nội dung linh hoạt, query theo `book_id`.
- **Redis** – cache & rate‑limit:
  - Cache book detail (`book:{id}`) với TTL.
  - Rate‑limit: `rl:login` (10 req/min), `rl:review` (30 req/min).
  - Cache invalidation khi admin update/delete book.

### 5. Notification & Email

- `internal/notification`: Mock email service.
  - `SendOrderConfirmation`: Gửi khi checkout thành công.
  - `SendOrderStatusUpdate`: Gửi khi admin update order status.
  - Trong production: Tích hợp SendGrid, AWS SES, Mailgun.
- `internal/email`: HTML email templates.
  - `OrderConfirmationTemplate`: Template cho order confirmation.
  - `OrderStatusUpdateTemplate`: Template cho status update.
  - Render với Go `html/template`.

### 6. Testing & CI/CD

- **Unit test**:
  - `internal/user/service_test.go` – đăng ký, login, profile, change password.
  - `internal/cart/service_test.go` – AddItem với fake repo & book repo.
  - `internal/order/service_test.go` – checkout cart rỗng (fake tx).
  - `internal/coupon/service_test.go` – CRUD, validation, stats.
  - `internal/payment/service_test.go` – create, process, duplicate check.
- **Integration test**:
  - `test/integration_test.go` – Test templates cho các flow chính.
  - `test/api_test.go` – API test helpers.
- **Makefile**:
  - `make run`, `make test`, `make test-coverage`, `make build`, `make lint`.
- **CI/CD**:
  - `.github/workflows/ci.yml`:
    - Test với Postgres, MongoDB, Redis services.
    - Lint với golangci-lint.
    - Build binary.
    - Upload coverage.
  - `.github/workflows/cd.yml`:
    - Build Docker image.
    - Push to Docker Hub.
    - Deploy to production.

### 7. Deployment

- **Docker**:
  - `Dockerfile`: Multi-stage build (golang:1.22-alpine → alpine).
  - `docker-compose.prod.yml`: Production setup với nginx, health checks.
  - `nginx.conf`: Reverse proxy với SSL, rate limiting, security headers.
- **Health checks**:
  - `/healthz`: Liveness probe.
  - `/readyz`: Readiness probe (check DB, Redis).
  - Container health checks trong docker-compose.
- **Monitoring**:
  - Prometheus metrics tại `/metrics`.
  - Structured logging với Zap (JSON format trong production).
  - Request ID propagation cho tracing.
- Xem `DEPLOYMENT.md` để biết chi tiết deployment guide.


