-- Complete Seed Data for Bookstore Database
-- This file contains sample data for all tables

-- Clear existing data (optional, comment out if you want to keep existing data)
-- TRUNCATE TABLE order_items, orders, cart_items, payments, coupons, wishlists, refresh_tokens, totp_secrets, books, users CASCADE;

-- ============================================
-- USERS
-- ============================================
-- Password for all users: "Password123!" (bcrypt hash)
-- You can generate new hashes using: https://bcrypt-generator.com/
INSERT INTO users (email, password_hash, name, role, created_at) VALUES
('admin@bookstore.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Admin User', 'admin', NOW() - INTERVAL '30 days'),
('john.doe@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'John Doe', 'user', NOW() - INTERVAL '25 days'),
('jane.smith@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Jane Smith', 'user', NOW() - INTERVAL '20 days'),
('bob.wilson@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Bob Wilson', 'user', NOW() - INTERVAL '15 days'),
('alice.brown@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Alice Brown', 'user', NOW() - INTERVAL '10 days'),
('charlie.davis@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Charlie Davis', 'user', NOW() - INTERVAL '5 days')
ON CONFLICT (email) DO NOTHING;

-- ============================================
-- BOOKS
-- ============================================
INSERT INTO books (title, author, price, stock, status, created_at) VALUES
('The Great Gatsby', 'F. Scott Fitzgerald', 12.99, 50, 'active', NOW() - INTERVAL '60 days'),
('To Kill a Mockingbird', 'Harper Lee', 14.99, 30, 'active', NOW() - INTERVAL '55 days'),
('1984', 'George Orwell', 13.99, 45, 'active', NOW() - INTERVAL '50 days'),
('Pride and Prejudice', 'Jane Austen', 11.99, 25, 'active', NOW() - INTERVAL '45 days'),
('The Catcher in the Rye', 'J.D. Salinger', 10.99, 20, 'active', NOW() - INTERVAL '40 days'),
('Lord of the Flies', 'William Golding', 12.49, 35, 'active', NOW() - INTERVAL '35 days'),
('The Hobbit', 'J.R.R. Tolkien', 15.99, 60, 'active', NOW() - INTERVAL '30 days'),
('Animal Farm', 'George Orwell', 9.99, 40, 'active', NOW() - INTERVAL '25 days'),
('Brave New World', 'Aldous Huxley', 13.49, 28, 'active', NOW() - INTERVAL '20 days'),
('Fahrenheit 451', 'Ray Bradbury', 11.49, 32, 'active', NOW() - INTERVAL '15 days'),
('The Chronicles of Narnia', 'C.S. Lewis', 16.99, 55, 'active', NOW() - INTERVAL '10 days'),
('The Alchemist', 'Paulo Coelho', 14.49, 42, 'active', NOW() - INTERVAL '5 days'),
('Sapiens', 'Yuval Noah Harari', 18.99, 38, 'active', NOW() - INTERVAL '3 days'),
('The Da Vinci Code', 'Dan Brown', 15.49, 48, 'active', NOW() - INTERVAL '2 days'),
('Harry Potter and the Philosopher''s Stone', 'J.K. Rowling', 17.99, 70, 'active', NOW() - INTERVAL '1 day'),
('The Hunger Games', 'Suzanne Collins', 13.99, 33, 'active', NOW()),
('The Book Thief', 'Markus Zusak', 12.99, 27, 'active', NOW()),
('The Kite Runner', 'Khaled Hosseini', 14.99, 29, 'active', NOW()),
('Life of Pi', 'Yann Martel', 13.49, 31, 'active', NOW()),
('The Fault in Our Stars', 'John Green', 12.49, 26, 'active', NOW()),
('Gone Girl', 'Gillian Flynn', 15.99, 36, 'active', NOW()),
('The Girl with the Dragon Tattoo', 'Stieg Larsson', 14.49, 34, 'active', NOW()),
('The Help', 'Kathryn Stockett', 13.99, 28, 'active', NOW()),
('The Shining', 'Stephen King', 16.49, 41, 'active', NOW()),
('It', 'Stephen King', 17.49, 39, 'active', NOW()),
('The Stand', 'Stephen King', 18.49, 37, 'active', NOW()),
('Dune', 'Frank Herbert', 19.99, 44, 'active', NOW()),
('Foundation', 'Isaac Asimov', 15.99, 46, 'active', NOW()),
('Neuromancer', 'William Gibson', 14.99, 30, 'active', NOW()),
('Snow Crash', 'Neal Stephenson', 16.99, 32, 'active', NOW())
ON CONFLICT DO NOTHING;

-- ============================================
-- COUPONS
-- ============================================
INSERT INTO coupons (code, discount_type, discount_value, min_order_value, max_usage, used_count, expires_at, created_at) VALUES
('WELCOME10', 'percentage', 10.00, 0.00, 100, 5, NOW() + INTERVAL '30 days', NOW() - INTERVAL '10 days'),
('SAVE20', 'percentage', 20.00, 50.00, 50, 12, NOW() + INTERVAL '15 days', NOW() - INTERVAL '5 days'),
('FLAT5', 'fixed', 5.00, 25.00, 200, 45, NOW() + INTERVAL '60 days', NOW() - INTERVAL '20 days'),
('SUMMER25', 'percentage', 25.00, 100.00, 30, 8, NOW() + INTERVAL '7 days', NOW() - INTERVAL '3 days'),
('STUDENT15', 'percentage', 15.00, 30.00, 1000, 156, NOW() + INTERVAL '90 days', NOW() - INTERVAL '30 days'),
('FIRST50', 'fixed', 50.00, 200.00, 10, 2, NOW() + INTERVAL '5 days', NOW() - INTERVAL '1 day'),
('WEEKEND20', 'percentage', 20.00, 40.00, 100, 23, NOW() + INTERVAL '3 days', NOW() - INTERVAL '1 day'),
('EXPIRED10', 'percentage', 10.00, 0.00, 50, 0, NOW() - INTERVAL '1 day', NOW() - INTERVAL '30 days')
ON CONFLICT (code) DO NOTHING;

-- ============================================
-- ORDERS (with order_items)
-- ============================================
-- Get user IDs (assuming they exist)
DO $$
DECLARE
    admin_id INT;
    john_id INT;
    jane_id INT;
    bob_id INT;
    alice_id INT;
    book1_id INT;
    book2_id INT;
    book3_id INT;
    book4_id INT;
    book5_id INT;
    order1_id INT;
    order2_id INT;
    order3_id INT;
    order4_id INT;
    order5_id INT;
BEGIN
    -- Get user IDs
    SELECT id INTO admin_id FROM users WHERE email = 'admin@bookstore.com';
    SELECT id INTO john_id FROM users WHERE email = 'john.doe@example.com';
    SELECT id INTO jane_id FROM users WHERE email = 'jane.smith@example.com';
    SELECT id INTO bob_id FROM users WHERE email = 'bob.wilson@example.com';
    SELECT id INTO alice_id FROM users WHERE email = 'alice.brown@example.com';
    
    -- Get book IDs
    SELECT id INTO book1_id FROM books WHERE title = 'The Great Gatsby';
    SELECT id INTO book2_id FROM books WHERE title = '1984';
    SELECT id INTO book3_id FROM books WHERE title = 'The Hobbit';
    SELECT id INTO book4_id FROM books WHERE title = 'Pride and Prejudice';
    SELECT id INTO book5_id FROM books WHERE title = 'The Catcher in the Rye';
    
    -- Order 1: John's order (completed)
    INSERT INTO orders (user_id, total_amount, status, coupon_code, created_at)
    VALUES (john_id, 38.97, 'completed', 'WELCOME10', NOW() - INTERVAL '20 days')
    RETURNING id INTO order1_id;
    
    INSERT INTO order_items (order_id, book_id, quantity, price) VALUES
    (order1_id, book1_id, 2, 12.99),
    (order1_id, book2_id, 1, 13.99);
    
    -- Order 2: Jane's order (pending)
    INSERT INTO orders (user_id, total_amount, status, created_at)
    VALUES (jane_id, 27.98, 'pending', NOW() - INTERVAL '15 days')
    RETURNING id INTO order2_id;
    
    INSERT INTO order_items (order_id, book_id, quantity, price) VALUES
    (order2_id, book3_id, 1, 15.99),
    (order2_id, book4_id, 1, 11.99);
    
    -- Order 3: Bob's order (processing)
    INSERT INTO orders (user_id, total_amount, status, coupon_code, created_at)
    VALUES (bob_id, 45.47, 'processing', 'SAVE20', NOW() - INTERVAL '10 days')
    RETURNING id INTO order3_id;
    
    INSERT INTO order_items (order_id, book_id, quantity, price) VALUES
    (order3_id, book1_id, 1, 12.99),
    (order3_id, book2_id, 2, 13.99),
    (order3_id, book5_id, 1, 10.99);
    
    -- Order 4: Alice's order (shipped)
    INSERT INTO orders (user_id, total_amount, status, created_at)
    VALUES (alice_id, 15.99, 'shipped', NOW() - INTERVAL '5 days')
    RETURNING id INTO order4_id;
    
    INSERT INTO order_items (order_id, book_id, quantity, price) VALUES
    (order4_id, book3_id, 1, 15.99);
    
    -- Order 5: John's second order (delivered)
    INSERT INTO orders (user_id, total_amount, status, created_at)
    VALUES (john_id, 11.99, 'delivered', NOW() - INTERVAL '3 days')
    RETURNING id INTO order5_id;
    
    INSERT INTO order_items (order_id, book_id, quantity, price) VALUES
    (order5_id, book4_id, 1, 11.99);
    
    -- Update book stock (subtract ordered quantities)
    UPDATE books SET stock = stock - 2 WHERE id = book1_id;
    UPDATE books SET stock = stock - 3 WHERE id = book2_id;
    UPDATE books SET stock = stock - 2 WHERE id = book3_id;
    UPDATE books SET stock = stock - 2 WHERE id = book4_id;
    UPDATE books SET stock = stock - 1 WHERE id = book5_id;
END $$;

-- ============================================
-- PAYMENTS
-- ============================================
DO $$
DECLARE
    order1_id INT;
    order2_id INT;
    order3_id INT;
    order4_id INT;
    order5_id INT;
BEGIN
    SELECT id INTO order1_id FROM orders WHERE status = 'completed' ORDER BY created_at DESC LIMIT 1;
    SELECT id INTO order2_id FROM orders WHERE status = 'pending' ORDER BY created_at DESC LIMIT 1;
    SELECT id INTO order3_id FROM orders WHERE status = 'processing' ORDER BY created_at DESC LIMIT 1;
    SELECT id INTO order4_id FROM orders WHERE status = 'shipped' ORDER BY created_at DESC LIMIT 1;
    SELECT id INTO order5_id FROM orders WHERE status = 'delivered' ORDER BY created_at DESC LIMIT 1;
    
    -- Payment for order 1 (completed)
    INSERT INTO payments (order_id, method, amount, status, transaction_id, created_at, updated_at) VALUES
    (order1_id, 'credit_card', 38.97, 'completed', 'txn_cc_001', NOW() - INTERVAL '20 days', NOW() - INTERVAL '20 days');
    
    -- Payment for order 2 (pending)
    INSERT INTO payments (order_id, method, amount, status, created_at) VALUES
    (order2_id, 'cod', 27.98, 'pending', NOW() - INTERVAL '15 days');
    
    -- Payment for order 3 (processing)
    INSERT INTO payments (order_id, method, amount, status, transaction_id, created_at) VALUES
    (order3_id, 'e_wallet', 45.47, 'processing', 'txn_ew_001', NOW() - INTERVAL '10 days');
    
    -- Payment for order 4 (completed)
    INSERT INTO payments (order_id, method, amount, status, transaction_id, created_at, updated_at) VALUES
    (order4_id, 'credit_card', 15.99, 'completed', 'txn_cc_002', NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days');
    
    -- Payment for order 5 (completed)
    INSERT INTO payments (order_id, method, amount, status, transaction_id, created_at, updated_at) VALUES
    (order5_id, 'cod', 11.99, 'completed', 'txn_cod_001', NOW() - INTERVAL '3 days', NOW() - INTERVAL '2 days');
END $$;

-- ============================================
-- WISHLISTS
-- ============================================
DO $$
DECLARE
    john_id INT;
    jane_id INT;
    bob_id INT;
    alice_id INT;
    book1_id INT;
    book2_id INT;
    book3_id INT;
    book4_id INT;
    book5_id INT;
    book6_id INT;
    book7_id INT;
BEGIN
    SELECT id INTO john_id FROM users WHERE email = 'john.doe@example.com';
    SELECT id INTO jane_id FROM users WHERE email = 'jane.smith@example.com';
    SELECT id INTO bob_id FROM users WHERE email = 'bob.wilson@example.com';
    SELECT id INTO alice_id FROM users WHERE email = 'alice.brown@example.com';
    
    SELECT id INTO book1_id FROM books WHERE title = 'The Great Gatsby';
    SELECT id INTO book2_id FROM books WHERE title = '1984';
    SELECT id INTO book3_id FROM books WHERE title = 'The Hobbit';
    SELECT id INTO book4_id FROM books WHERE title = 'Pride and Prejudice';
    SELECT id INTO book5_id FROM books WHERE title = 'The Catcher in the Rye';
    SELECT id INTO book6_id FROM books WHERE title = 'Lord of the Flies';
    SELECT id INTO book7_id FROM books WHERE title = 'Animal Farm';
    
    INSERT INTO wishlists (user_id, book_id, created_at) VALUES
    (john_id, book3_id, NOW() - INTERVAL '18 days'),
    (john_id, book6_id, NOW() - INTERVAL '12 days'),
    (jane_id, book1_id, NOW() - INTERVAL '14 days'),
    (jane_id, book2_id, NOW() - INTERVAL '14 days'),
    (jane_id, book7_id, NOW() - INTERVAL '8 days'),
    (bob_id, book4_id, NOW() - INTERVAL '9 days'),
    (bob_id, book5_id, NOW() - INTERVAL '9 days'),
    (alice_id, book1_id, NOW() - INTERVAL '6 days'),
    (alice_id, book3_id, NOW() - INTERVAL '4 days'),
    (alice_id, book6_id, NOW() - INTERVAL '2 days')
    ON CONFLICT (user_id, book_id) DO NOTHING;
END $$;

-- ============================================
-- CART ITEMS
-- ============================================
DO $$
DECLARE
    john_id INT;
    jane_id INT;
    bob_id INT;
    book1_id INT;
    book2_id INT;
    book3_id INT;
    book4_id INT;
    book8_id INT;
BEGIN
    SELECT id INTO john_id FROM users WHERE email = 'john.doe@example.com';
    SELECT id INTO jane_id FROM users WHERE email = 'jane.smith@example.com';
    SELECT id INTO bob_id FROM users WHERE email = 'bob.wilson@example.com';
    
    SELECT id INTO book1_id FROM books WHERE title = 'The Great Gatsby';
    SELECT id INTO book2_id FROM books WHERE title = '1984';
    SELECT id INTO book3_id FROM books WHERE title = 'The Hobbit';
    SELECT id INTO book4_id FROM books WHERE title = 'Pride and Prejudice';
    SELECT id INTO book8_id FROM books WHERE title = 'Animal Farm';
    
    INSERT INTO cart_items (cart_user_id, book_id, quantity, created_at) VALUES
    (john_id, book1_id, 1, NOW() - INTERVAL '2 days'),
    (john_id, book8_id, 2, NOW() - INTERVAL '1 day'),
    (jane_id, book2_id, 1, NOW() - INTERVAL '3 days'),
    (jane_id, book3_id, 1, NOW() - INTERVAL '2 days'),
    (bob_id, book4_id, 3, NOW() - INTERVAL '1 day')
    ON CONFLICT (cart_user_id, book_id) DO UPDATE SET quantity = EXCLUDED.quantity;
END $$;

-- ============================================
-- REFRESH TOKENS (sample active tokens)
-- ============================================
DO $$
DECLARE
    john_id INT;
    jane_id INT;
    bob_id INT;
BEGIN
    SELECT id INTO john_id FROM users WHERE email = 'john.doe@example.com';
    SELECT id INTO jane_id FROM users WHERE email = 'jane.smith@example.com';
    SELECT id INTO bob_id FROM users WHERE email = 'bob.wilson@example.com';
    
    -- Note: In real implementation, tokens are generated by the auth service
    -- These are just placeholder examples
    INSERT INTO refresh_tokens (user_id, token, expires_at, created_at) VALUES
    (john_id, 'sample_refresh_token_john_' || gen_random_uuid()::text, NOW() + INTERVAL '7 days', NOW() - INTERVAL '1 day'),
    (jane_id, 'sample_refresh_token_jane_' || gen_random_uuid()::text, NOW() + INTERVAL '7 days', NOW() - INTERVAL '2 days'),
    (bob_id, 'sample_refresh_token_bob_' || gen_random_uuid()::text, NOW() + INTERVAL '7 days', NOW() - INTERVAL '3 days')
    ON CONFLICT DO NOTHING;
END $$;

-- ============================================
-- TOTP SECRETS (2FA for some users)
-- ============================================
-- Note: Table name is user_2fa (from migration 002_add_2fa_table.sql)
DO $$
DECLARE
    john_id INT;
    jane_id INT;
    table_exists BOOLEAN;
BEGIN
    -- Check if user_2fa table exists
    SELECT EXISTS (
        SELECT FROM information_schema.tables 
        WHERE table_schema = 'public' 
        AND table_name = 'user_2fa'
    ) INTO table_exists;
    
    IF table_exists THEN
        SELECT id INTO john_id FROM users WHERE email = 'john.doe@example.com';
        SELECT id INTO jane_id FROM users WHERE email = 'jane.smith@example.com';
        
        -- Sample TOTP secrets (in production, these are generated by the TOTP service)
        INSERT INTO user_2fa (user_id, secret, enabled, created_at, updated_at) VALUES
        (john_id, 'JBSWY3DPEHPK3PXP', true, NOW() - INTERVAL '10 days', NOW() - INTERVAL '10 days'),
        (jane_id, 'MFRGG43FMZQXEZLT', true, NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days')
        ON CONFLICT (user_id) DO NOTHING;
    END IF;
END $$;

-- ============================================
-- Summary
-- ============================================
SELECT 
    'Users' as table_name, COUNT(*) as record_count FROM users
UNION ALL
SELECT 'Books', COUNT(*) FROM books
UNION ALL
SELECT 'Coupons', COUNT(*) FROM coupons
UNION ALL
SELECT 'Orders', COUNT(*) FROM orders
UNION ALL
SELECT 'Order Items', COUNT(*) FROM order_items
UNION ALL
SELECT 'Payments', COUNT(*) FROM payments
UNION ALL
SELECT 'Wishlists', COUNT(*) FROM wishlists
UNION ALL
SELECT 'Cart Items', COUNT(*) FROM cart_items
UNION ALL
SELECT 'Refresh Tokens', COUNT(*) FROM refresh_tokens
UNION ALL
SELECT 'TOTP Secrets (user_2fa)', 
    CASE 
        WHEN EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'user_2fa') 
        THEN (SELECT COUNT(*) FROM user_2fa)
        ELSE 0
    END;

