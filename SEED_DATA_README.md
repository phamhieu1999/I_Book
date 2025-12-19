# 🌱 Seed Data Documentation

## Tổng quan

File seed data đầy đủ cho tất cả các bảng trong database, bao gồm cả PostgreSQL và MongoDB.

## 📊 Dữ liệu mẫu

### PostgreSQL

#### Users (6 records)
- **1 admin**: `admin@bookstore.com` (role: admin)
- **5 users**: john.doe, jane.smith, bob.wilson, alice.brown, charlie.davis
- **Password mặc định**: `Password123!` (bcrypt hash)
- **Note**: Tất cả users có cùng password để dễ test

#### Books (30 records)
- Classic literature: The Great Gatsby, 1984, Pride and Prejudice, etc.
- Modern fiction: Harry Potter, The Hunger Games, Gone Girl, etc.
- Science fiction: Dune, Foundation, Neuromancer, etc.
- Non-fiction: Sapiens
- **Price range**: $9.99 - $19.99
- **Stock**: 20-70 units
- **Status**: All active

#### Coupons (8 records)
- `WELCOME10`: 10% off, no minimum
- `SAVE20`: 20% off, min $50
- `FLAT5`: $5 off, min $25
- `SUMMER25`: 25% off, min $100
- `STUDENT15`: 15% off, min $30
- `FIRST50`: $50 off, min $200
- `WEEKEND20`: 20% off, min $40
- `EXPIRED10`: Expired coupon (for testing)

#### Orders (5 records)
- **Order 1**: John - completed, used WELCOME10
- **Order 2**: Jane - pending
- **Order 3**: Bob - processing, used SAVE20
- **Order 4**: Alice - shipped
- **Order 5**: John - delivered

#### Payments (5 records)
- Various methods: credit_card, cod, e_wallet
- Various statuses: completed, pending, processing
- Linked to orders

#### Wishlists (10 records)
- Multiple users with multiple wishlist items
- Covers various books

#### Cart Items (5 records)
- Active carts for 3 users
- Various quantities

#### Refresh Tokens (3 records)
- Active tokens for 3 users
- Expires in 7 days

#### TOTP Secrets (2 records)
- 2FA enabled for John and Jane
- **Note**: Only if `totp_secrets` table exists

### MongoDB

#### Book Details (15 records)
- Detailed information for first 15 books
- Includes: description, ISBN, pages, language, publisher, published_date
- Categories and tags for filtering
- Image URLs (placeholder)

#### Reviews (12 records)
- Reviews for various books
- Ratings: 3-5 stars
- Comments from different users
- Various creation dates

## 🚀 Cách sử dụng

### Option 1: Chạy từng file riêng

#### PostgreSQL
```bash
psql -h localhost -U postgres -d bookstore -f db/seed_complete.sql
```

#### MongoDB
```bash
mongosh bookstore mongo_seed_complete.js
```

### Option 2: Dùng script tự động

```bash
./scripts/seed_all.sh
```

Script sẽ:
1. Tự động parse connection strings từ environment variables
2. Seed PostgreSQL
3. Seed MongoDB
4. Hiển thị summary

### Option 3: Với Docker Compose

```bash
# PostgreSQL
docker-compose exec postgres psql -U postgres -d bookstore -f /path/to/seed_complete.sql

# MongoDB
docker-compose exec mongo mongosh bookstore /path/to/mongo_seed_complete.js
```

## 🔐 Credentials

### Users
- **Email**: `admin@bookstore.com` (admin)
- **Email**: `john.doe@example.com` (user)
- **Email**: `jane.smith@example.com` (user)
- **Email**: `bob.wilson@example.com` (user)
- **Email**: `alice.brown@example.com` (user)
- **Email**: `charlie.davis@example.com` (user)
- **Password**: `Password123!` (cho tất cả users)

### Coupons
- `WELCOME10` - 10% off
- `SAVE20` - 20% off (min $50)
- `FLAT5` - $5 off (min $25)
- `SUMMER25` - 25% off (min $100)
- `STUDENT15` - 15% off (min $30)

## ⚠️ Lưu ý

1. **Idempotent**: Seed data sử dụng `ON CONFLICT DO NOTHING`, có thể chạy lại nhiều lần an toàn
2. **Password**: Tất cả users có cùng password `Password123!` - **CHANGE IN PRODUCTION!**
3. **Stock**: Books stock được tự động trừ khi tạo orders
4. **Relationships**: Dữ liệu được tạo với đầy đủ relationships (foreign keys)
5. **Dates**: Sử dụng relative dates (NOW() - INTERVAL) để có dữ liệu realistic

## 📝 Customization

### Thay đổi số lượng records

Sửa trực tiếp trong file:
- `db/seed_complete.sql` - PostgreSQL
- `mongo_seed_complete.js` - MongoDB

### Thêm users mới

Thêm vào phần `USERS` trong `db/seed_complete.sql`:
```sql
INSERT INTO users (email, password_hash, name, role, created_at) VALUES
('newuser@example.com', '$2a$10$...', 'New User', 'user', NOW());
```

### Thêm books mới

Thêm vào phần `BOOKS` trong `db/seed_complete.sql`:
```sql
INSERT INTO books (title, author, price, stock, status, created_at) VALUES
('New Book', 'Author Name', 19.99, 50, 'active', NOW());
```

## 🔍 Verify Seed Data

Sau khi seed, chạy query để verify:

```sql
-- PostgreSQL
SELECT 
    'Users' as table_name, COUNT(*) as count FROM users
UNION ALL
SELECT 'Books', COUNT(*) FROM books
UNION ALL
SELECT 'Orders', COUNT(*) FROM orders
UNION ALL
SELECT 'Payments', COUNT(*) FROM payments;
```

```javascript
// MongoDB
db.book_details.countDocuments();
db.reviews.countDocuments();
```

## 🐛 Troubleshooting

### Lỗi foreign key constraint
- Đảm bảo chạy schema trước khi seed
- Kiểm tra thứ tự insert (users trước, sau đó orders, etc.)

### Lỗi duplicate key
- Seed data sử dụng `ON CONFLICT DO NOTHING`, sẽ skip nếu đã tồn tại
- Nếu muốn overwrite, xóa dữ liệu cũ trước

### Lỗi connection
- Kiểm tra database đang chạy
- Kiểm tra connection strings trong script

---

**Last Updated**: 2024-12-19

