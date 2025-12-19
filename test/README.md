# Integration Tests

## Setup

Integration tests yêu cầu database thật để chạy. Setup như sau:

1. **Start test database:**
```bash
docker-compose -f docker-compose.test.yml up -d
```

2. **Run migrations:**
```bash
psql "postgres://postgres:postgres@localhost:5433/bookstore_test?sslmode=disable" \
  -f db/schema.sql
```

3. **Run tests:**
```bash
go test ./test -v
```

## Test Coverage

### User Flow
- ✅ Register → Login → Get Profile → Update Profile → Change Password

### Shopping Flow
- ✅ Add to Cart → Checkout → Create Payment → Get Order

### Admin Flow
- ✅ Create Coupon → List Coupons → Get Stats
- ✅ List Orders → Update Status → Export CSV
- ✅ Get Analytics → Get Top Books → Get Dashboard

## Notes

- Tests sử dụng test database riêng (port 5433)
- Mỗi test case cleanup data sau khi chạy
- Có thể chạy song song với `-parallel` flag

