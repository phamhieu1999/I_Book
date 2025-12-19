# API Examples

Tài liệu này cung cấp các ví dụ cụ thể về cách sử dụng API.

## 1. Authentication Flow

### Đăng ký user mới

```bash
curl -X POST http://localhost:8080/api/v1/users/register \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "user@example.com",
    "name": "John Doe",
    "password": "secret123"
  }'
```

Response:
```json
{
  "id": 1,
  "email": "user@example.com",
  "name": "John Doe",
  "role": "user",
  "created_at": "2024-01-01T00:00:00Z"
}
```

### Đăng nhập

```bash
curl -X POST http://localhost:8080/api/v1/users/login \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "user@example.com",
    "password": "secret123"
  }'
```

Response:
```json
{
  "user": {
    "id": 1,
    "email": "user@example.com",
    "name": "John Doe",
    "role": "user"
  },
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

### Refresh token

```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H 'Content-Type: application/json' \
  -d '{
    "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
  }'
```

## 2. Book Operations

### List books với search và filter

```bash
# Search "go", giá từ 100k-300k, sort theo giá tăng dần
curl "http://localhost:8080/api/v1/books?q=go&min_price=100000&max_price=300000&sort=price_asc&page=1&page_size=20"
```

### Get book detail

```bash
curl http://localhost:8080/api/v1/books/1
```

Response:
```json
{
  "id": 1,
  "title": "The Go Programming Language",
  "author": "Alan Donovan",
  "price": 200000,
  "stock": 50,
  "detail": {
    "book_id": 1,
    "description": "A comprehensive guide...",
    "tags": ["programming", "go"]
  },
  "review_summary": {
    "average": 4.5,
    "count": 10
  }
}
```

## 3. Cart Operations

### Add item to cart

```bash
curl -X POST http://localhost:8080/api/v1/cart/items \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <access_token>' \
  -d '{
    "book_id": 1,
    "quantity": 2
  }'
```

### Get cart

```bash
curl http://localhost:8080/api/v1/cart \
  -H 'Authorization: Bearer <access_token>'
```

## 4. Order Operations

### Checkout với voucher

```bash
curl -X POST http://localhost:8080/api/v1/orders/checkout \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <access_token>' \
  -d '{
    "coupon_code": "SAVE10"
  }'
```

Response:
```json
{
  "id": 1,
  "user_id": 1,
  "total_amount": 180000,
  "status": "created",
  "coupon_code": "SAVE10",
  "created_at": "2024-01-01T00:00:00Z",
  "items": [
    {
      "book_id": 1,
      "quantity": 2,
      "price": 200000
    }
  ]
}
```

### List orders (cursor pagination)

```bash
# Lần đầu
curl "http://localhost:8080/api/v1/orders?limit=20" \
  -H 'Authorization: Bearer <access_token>'

# Lần tiếp theo (dùng cursor từ response trước)
curl "http://localhost:8080/api/v1/orders?cursor=2024-01-01T00:00:00Z&limit=20" \
  -H 'Authorization: Bearer <access_token>'
```

Response:
```json
{
  "orders": [...],
  "next_cursor": "2024-01-01T00:00:00Z",
  "has_more": true
}
```

## 5. Review Operations

### Create review

```bash
curl -X POST http://localhost:8080/api/v1/books/1/reviews \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <access_token>' \
  -d '{
    "rating": 5,
    "content": "Excellent book!"
  }'
```

## 6. Wishlist Operations

### Add to wishlist

```bash
curl -X POST http://localhost:8080/api/v1/wishlist \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <access_token>' \
  -d '{
    "book_id": 1
  }'
```

### Get wishlist

```bash
curl http://localhost:8080/api/v1/wishlist \
  -H 'Authorization: Bearer <access_token>'
```

Response:
```json
[
  {
    "user_id": 1,
    "book_id": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "book": {
      "id": 1,
      "title": "The Go Programming Language",
      "author": "Alan Donovan",
      "price": 200000,
      "stock": 50
    }
  }
]
```

## 7. Admin Operations

### Create book (admin only)

```bash
curl -X POST http://localhost:8080/api/v1/admin/books \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <admin_access_token>' \
  -d '{
    "title": "New Book",
    "author": "Author Name",
    "price": 150000,
    "stock": 100
  }'
```

### Update book

```bash
curl -X PUT http://localhost:8080/api/v1/admin/books/1 \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <admin_access_token>' \
  -d '{
    "title": "Updated Title",
    "author": "Author Name",
    "price": 180000,
    "stock": 80
  }'
```

### Delete book

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/books/1 \
  -H 'Authorization: Bearer <admin_access_token>'
```

### Create coupon

Tạo coupon giảm giá 20% cho đơn hàng tối thiểu 100,000 VND, tối đa 100 lần sử dụng:

```bash
curl -X POST http://localhost:8080/api/v1/admin/coupons \
  -H 'Authorization: Bearer <admin_access_token>' \
  -H 'Content-Type: application/json' \
  -d '{
    "code": "SUMMER2024",
    "discount_type": "percent",
    "discount_value": 20,
    "min_order_value": 100000,
    "max_usage": 100,
    "expires_at": "2024-12-31T23:59:59Z"
  }'
```

Response:
```json
{
  "id": 1,
  "code": "SUMMER2024",
  "discount_type": "percent",
  "discount_value": 20,
  "min_order_value": 100000,
  "max_usage": 100,
  "used_count": 0,
  "expires_at": "2024-12-31T23:59:59Z",
  "created_at": "2024-01-15T10:30:00Z"
}
```

Tạo coupon giảm giá cố định 50,000 VND, không giới hạn số lần sử dụng:

```bash
curl -X POST http://localhost:8080/api/v1/admin/coupons \
  -H 'Authorization: Bearer <admin_access_token>' \
  -H 'Content-Type: application/json' \
  -d '{
    "code": "FLAT50K",
    "discount_type": "fixed",
    "discount_value": 50000,
    "min_order_value": 0,
    "max_usage": null,
    "expires_at": null
  }'
```

## Error Responses

Tất cả API trả về error theo format:

```json
{
  "error": "Error message",
  "code": "INVALID_INPUT",
  "message": "Detailed error message"
}
```

Common HTTP status codes:
- `400` - Bad Request (invalid input)
- `401` - Unauthorized (missing/invalid token)
- `403` - Forbidden (admin access required)
- `404` - Not Found
- `500` - Internal Server Error

