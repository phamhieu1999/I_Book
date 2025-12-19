-- Migration: Add performance indexes for common queries

-- Index for books search (author)
CREATE INDEX IF NOT EXISTS idx_books_author ON books(author);

-- Composite index for books price range queries
CREATE INDEX IF NOT EXISTS idx_books_price ON books(price);

-- Index for orders status queries (admin)
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at DESC);

-- Index for order_items book_id (for analytics)
CREATE INDEX IF NOT EXISTS idx_order_items_book_id ON order_items(book_id);

-- Index for users email (already unique, but explicit index for lookups)
-- Note: UNIQUE constraint already creates an index, but we can add a partial index if needed

-- Index for refresh_tokens lookups
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);

-- Index for wishlists queries
CREATE INDEX IF NOT EXISTS idx_wishlists_user_id ON wishlists(user_id);
CREATE INDEX IF NOT EXISTS idx_wishlists_book_id ON wishlists(book_id);

-- Index for payments status queries
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_created_at ON payments(created_at DESC);

-- Partial index for active coupons (most common query)
CREATE INDEX IF NOT EXISTS idx_coupons_active ON coupons(expires_at) 
WHERE expires_at IS NULL OR expires_at > NOW();

