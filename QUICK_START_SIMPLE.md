# ⚡ Quick Start - Đơn giản nhất

Hướng dẫn nhanh để chạy hệ thống trong 5 phút.

## 🎯 3 Bước Đơn giản

### Bước 1: Start Databases

```bash
docker-compose up -d
```

### Bước 2: Setup Database & Data

```bash
# Chạy migrations và seed data
./scripts/migrate.sh
./scripts/seed_all.sh
```

### Bước 3: Start API

```bash
go run ./cmd/api/main.go
```

**Xong!** API đã chạy tại `http://localhost:8080`

---

## 🚀 Hoặc dùng Script Tự động

```bash
./scripts/start_dev.sh
```

Script sẽ tự động:
1. ✅ Check prerequisites
2. ✅ Start databases
3. ✅ Create database nếu chưa có
4. ✅ Run migrations
5. ✅ Seed data (optional)
6. ✅ Build và start API

---

## 🧪 Test Nhanh

```bash
# Health check
curl http://localhost:8080/healthz

# Login với user mẫu
curl -X POST http://localhost:8080/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john.doe@example.com","password":"Password123!"}'

# Get books
curl http://localhost:8080/api/v1/books
```

---

## 📝 Credentials Mẫu

- **Admin**: `admin@bookstore.com` / `Password123!`
- **User**: `john.doe@example.com` / `Password123!`
- **User**: `jane.smith@example.com` / `Password123!`

---

## 📖 Xem thêm

- [RUN_GUIDE.md](RUN_GUIDE.md) - Hướng dẫn chi tiết đầy đủ
- [README.md](README.md) - Overview project
- [QUICK_START.md](QUICK_START.md) - Quick start guide

---

**Troubleshooting?** Xem phần Troubleshooting trong [RUN_GUIDE.md](RUN_GUIDE.md)

