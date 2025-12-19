# Deployment Guide

## Production Deployment

### Prerequisites

- Docker & Docker Compose
- Domain name với SSL certificate
- Server với ít nhất 2GB RAM, 2 CPU cores

### 1. Environment Variables

Tạo file `.env.production`:

```bash
# HTTP
HTTP_ADDRESS=:8080

# Database
POSTGRES_DSN=postgres://postgres:STRONG_PASSWORD@postgres:5432/bookstore?sslmode=disable
POSTGRES_USER=postgres
POSTGRES_PASSWORD=STRONG_PASSWORD
POSTGRES_DB=bookstore

# MongoDB
MONGO_URI=mongodb://mongo:27017
MONGO_DB=bookstore

# Redis
REDIS_ADDR=redis:6379
REDIS_PASSWORD=STRONG_REDIS_PASSWORD

# JWT
JWT_SECRET=CHANGE_THIS_TO_VERY_STRONG_SECRET_KEY

# App
APP_ENV=production
```

### 2. SSL Certificate

Đặt SSL certificate vào thư mục `ssl/`:
- `ssl/cert.pem` - Certificate
- `ssl/key.pem` - Private key

Hoặc dùng Let's Encrypt:
```bash
certbot certonly --standalone -d api.bookstore.example.com
# Copy certs to ssl/
```

### 3. Build Docker Image

```bash
docker build -t bookstore-api:latest .
```

### 4. Initialize Database

```bash
# Start only database services
docker-compose -f docker-compose.prod.yml up -d postgres mongo redis

# Wait for services to be ready
sleep 10

# Run migrations
docker exec -i bookstore-postgres-prod psql -U postgres -d bookstore < db/schema.sql

# Seed data (optional)
docker exec -i bookstore-postgres-prod psql -U postgres -d bookstore < db/seed.sql
```

### 5. Start Services

```bash
docker-compose -f docker-compose.prod.yml --env-file .env.production up -d
```

### 6. Verify Deployment

```bash
# Check health
curl https://api.bookstore.example.com/healthz

# Check readiness
curl https://api.bookstore.example.com/readyz

# Check API
curl https://api.bookstore.example.com/api/v1/books
```

### 7. Monitoring

- **Health checks**: `/healthz` (liveness), `/readyz` (readiness)
- **Metrics**: `/metrics` (Prometheus format)
- **Logs**: `docker-compose -f docker-compose.prod.yml logs -f api`

### 8. Backup

#### PostgreSQL Backup
```bash
docker exec bookstore-postgres-prod pg_dump -U postgres bookstore > backup_$(date +%Y%m%d).sql
```

#### MongoDB Backup
```bash
docker exec bookstore-mongo-prod mongodump --out /data/backup
docker cp bookstore-mongo-prod:/data/backup ./mongo_backup_$(date +%Y%m%d)
```

### 9. Update Deployment

```bash
# Pull latest code
git pull

# Rebuild image
docker build -t bookstore-api:latest .

# Restart services
docker-compose -f docker-compose.prod.yml up -d --force-recreate api
```

### 10. Rollback

```bash
# Tag previous version
docker tag bookstore-api:previous bookstore-api:latest

# Restart
docker-compose -f docker-compose.prod.yml up -d --force-recreate api
```

## Scaling

### Horizontal Scaling

```yaml
# docker-compose.prod.yml
services:
  api:
    deploy:
      replicas: 3
```

### Load Balancer

Sử dụng nginx hoặc cloud load balancer để distribute traffic.

## Security Checklist

- [ ] Change all default passwords
- [ ] Use strong JWT secret (32+ characters)
- [ ] Enable SSL/TLS
- [ ] Configure firewall rules
- [ ] Set up rate limiting
- [ ] Enable CORS properly
- [ ] Regular security updates
- [ ] Database backups scheduled
- [ ] Monitor logs for suspicious activity

## Troubleshooting

### Service won't start
```bash
docker-compose -f docker-compose.prod.yml logs api
```

### Database connection issues
```bash
docker exec bookstore-postgres-prod psql -U postgres -d bookstore -c "SELECT 1;"
```

### High memory usage
- Check Redis cache size
- Review query performance
- Consider increasing server resources

