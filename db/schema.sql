-- Schema Postgres cho web bán sách

CREATE TABLE IF NOT EXISTS users (
    id            SERIAL PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name          TEXT NOT NULL,
    role          TEXT NOT NULL DEFAULT 'user', -- 'user' or 'admin'
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS books (
    id         SERIAL PRIMARY KEY,
    title      TEXT NOT NULL,
    author     TEXT NOT NULL,
    price      BIGINT NOT NULL,
    stock      BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_books_title ON books USING GIN (to_tsvector('simple', title));

CREATE TABLE IF NOT EXISTS carts (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS cart_items (
    cart_user_id BIGINT NOT NULL REFERENCES carts(user_id) ON DELETE CASCADE,
    book_id      BIGINT NOT NULL REFERENCES books(id),
    quantity     BIGINT NOT NULL,
    price        BIGINT NOT NULL,
    PRIMARY KEY (cart_user_id, book_id)
);

-- Index cho query cart_items theo cart_user_id
CREATE INDEX IF NOT EXISTS idx_cart_items_user ON cart_items(cart_user_id);

CREATE TABLE IF NOT EXISTS orders (
    id           SERIAL PRIMARY KEY,
    user_id      BIGINT NOT NULL REFERENCES users(id),
    total_amount BIGINT NOT NULL,
    status       TEXT   NOT NULL,
    coupon_code  TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index cho query orders theo user_id (rất thường dùng)
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
-- Composite index cho query orders theo user_id + created_at (ORDER BY created_at DESC)
CREATE INDEX IF NOT EXISTS idx_orders_user_created ON orders(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS order_items (
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    book_id  BIGINT NOT NULL REFERENCES books(id),
    quantity BIGINT NOT NULL,
    price    BIGINT NOT NULL,
    PRIMARY KEY (order_id, book_id)
);

-- Index cho query order_items theo order_id
CREATE INDEX IF NOT EXISTS idx_order_items_order ON order_items(order_id);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token      TEXT   NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS wishlists (
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id    BIGINT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, book_id)
);

CREATE TABLE IF NOT EXISTS payments (
    id             BIGSERIAL PRIMARY KEY,
    order_id       BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    method         TEXT NOT NULL, -- 'cod', 'credit_card', 'e_wallet'
    amount         BIGINT NOT NULL,
    status         TEXT NOT NULL DEFAULT 'pending', -- 'pending', 'processing', 'completed', 'failed', 'cancelled'
    transaction_id TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payments_order_id ON payments(order_id);

CREATE TABLE IF NOT EXISTS coupons (
    id              SERIAL PRIMARY KEY,
    code            TEXT NOT NULL UNIQUE,
    discount_type   TEXT NOT NULL, -- 'percent' or 'fixed'
    discount_value  BIGINT NOT NULL, -- nếu percent: 10 = 10%, nếu fixed: 10000 = 10000 VND
    min_order_value BIGINT NOT NULL DEFAULT 0,
    max_usage       BIGINT, -- NULL = unlimited
    used_count      BIGINT NOT NULL DEFAULT 0,
    expires_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_coupons_code ON coupons(code);
CREATE INDEX IF NOT EXISTS idx_coupons_expires_at ON coupons(expires_at);

-- Thêm field coupon_code vào orders để lưu mã đã dùng
ALTER TABLE orders ADD COLUMN IF NOT EXISTS coupon_code TEXT;




