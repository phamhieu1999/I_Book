# Changelog

## [1.0.0] - 2024-12-19

### Added

#### Core Features
- User registration and authentication (JWT + refresh token)
- Book catalog with search, filter, pagination
- Shopping cart management
- Order checkout with coupon support
- Book reviews and ratings (rate-limited)
- Wishlist functionality

#### Admin Features
- Book CRUD operations
- Coupon management (CRUD, stats)
- Order management (list, update status, export CSV)
- Analytics dashboard (revenue stats, top books)
- Inventory alerts (low stock, out of stock)

#### User Features
- Profile management (get/update profile)
- Change password
- Order history with cursor-based pagination
- Payment integration (mock: COD, credit card, e-wallet)

#### Infrastructure
- Structured logging with Zap
- Prometheus metrics
- Health checks (liveness/readiness)
- Request ID propagation
- Rate limiting (Redis-based)
- Error handling with custom error types
- Database transactions for critical operations
- Redis caching for book details

#### Notifications
- Order confirmation email (mock)
- Order status update email (mock)
- HTML email templates

#### Testing
- Unit tests for core services
- Integration test templates
- Test coverage reporting

#### CI/CD
- GitHub Actions CI workflow
- GitHub Actions CD workflow
- Docker support
- Production deployment guide

#### Documentation
- OpenAPI/Swagger specification
- API examples with curl commands
- Architecture documentation
- Deployment guide

### Technical Details

- **Language**: Go 1.22
- **Framework**: Gin
- **Databases**: PostgreSQL 16, MongoDB 7
- **Cache**: Redis 7
- **Architecture**: Modular monolith
- **Pattern**: Layered architecture (Handler → Service → Repository)

### Security

- JWT authentication with HS256
- Bcrypt password hashing
- Refresh token rotation
- Role-based access control (admin/user)
- Rate limiting for sensitive endpoints
- Input validation
- SQL injection prevention (parameterized queries)

### Performance

- Redis caching for book details
- Database indexes for common queries
- Cursor-based pagination for orders
- Async email notifications
- Connection pooling (Postgres, MongoDB)

