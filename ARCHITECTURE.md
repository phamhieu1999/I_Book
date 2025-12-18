## Kiến trúc backend web bán sách (Go + Postgres + MongoDB + Redis)

### 1. Tổng quan

Service được xây theo kiểu **modular monolith**, tách rõ:

- **Transport**: HTTP (Gin) – `internal/http`
- **Business logic**: service cho từng domain – `internal/user`, `book`, `cart`, `order`, `review`
- **Data access**: repository Postgres/Mongo/Redis – trong từng domain + `internal/infra`
- **Cross‑cutting**: auth/JWT, rate‑limit, logging, metrics, config, healthcheck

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

JWT được verify qua `AuthMiddleware`, set `userID` vào Gin context.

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
    3. Bắt đầu **transaction Postgres**:
       - Trừ stock trong `books` bằng `UPDATE ... WHERE id = $2 AND stock >= $1`.
       - Ghi `orders` + `order_items`.
       - Xoá `cart_items` của user.
    4. Commit transaction.

Stock và tiền vì thế luôn nhất quán trong Postgres.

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
  - Wiring:
    - Repo Postgres/Mongo/Redis → Service (user, book, cart, order, review) → Handler → Router.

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
  - Đọc header `Authorization: Bearer <token>`, verify JWT, set `userID` vào context.
- `RateLimitMiddleware`:
  - Sử dụng Redis (`internal/ratelimit`) để INCR key theo IP + window (login).

#### 3.3. Healthcheck & metrics

- `/healthz` (liveness): trả `{"status":"ok"}` – dùng k8s liveness probe.
- `/readyz` (readiness): ping Postgres + Redis, trả 200 nếu ok, 503 nếu degraded.
- `/metrics`: export metrics Prometheus.

### 4. Data store & vai trò

- **Postgres** – system of record:
  - User, book core, cart, order, refresh token.
  - Dùng transaction cho luồng tiền & stock.
- **MongoDB** – document linh hoạt:
  - `book_details`, `reviews`.
  - Hợp cho nội dung linh hoạt, query theo `book_id`.
- **Redis** – cache & rate‑limit:
  - Cache book detail (`book:{id}`).
  - Rate‑limit login (`rl:login`) và review (`rl:review`).

### 5. Testing & CI/CD

- Unit test:
  - `internal/user/service_test.go` – đăng ký & login với fake repo.
  - `internal/cart/service_test.go` – AddItem với fake repo & book repo.
  - `internal/order/service_test.go` – checkout cart rỗng (fake tx).
- Makefile:
  - `make run`, `make test`, `make lint`.
- GitHub Actions:
  - `.github/workflows/ci.yml` – chạy `docker-compose up -d` + `make test` trên mỗi push/PR.


