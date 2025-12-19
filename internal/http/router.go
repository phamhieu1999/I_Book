package http

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"project1/internal/auth"
	"project1/internal/book"
	"project1/internal/cart"
	"project1/internal/config"
	"project1/internal/order"
	"project1/internal/review"
	"project1/internal/ratelimit"
	"project1/internal/user"
	"project1/internal/wishlist"
	"project1/internal/coupon"
	"project1/internal/analytics"
	"project1/internal/payment"
	"project1/internal/inventory"
)

func NewRouter(
	cfg config.Config,
	logger *zap.Logger,
	jwtMgr *auth.JWTManager,
	authHandler *AuthHandler,
	healthHandler *HealthHandler,
	userHandler *user.Handler,
	bookHandler *book.Handler,
	bookAdminHandler *book.AdminHandler,
	cartHandler *cart.Handler,
	orderHandler *order.Handler,
	orderAdminHandler *order.AdminHandler,
	reviewHandler *review.Handler,
	wishlistHandler *wishlist.Handler,
	couponAdminHandler *coupon.AdminHandler,
	analyticsHandler *analytics.Handler,
	paymentHandler *payment.Handler,
	inventoryHandler *inventory.Handler,
	loginLimiter *ratelimit.Limiter,
	totpHandler *auth.TOTPHandler,
	redisClient *redis.Client,
) *gin.Engine {
	r := gin.New()
	r.Use(RequestIDMiddleware())
	
	// Request timeout
	if cfg.HTTP.RequestTimeout > 0 {
		r.Use(TimeoutMiddleware(time.Duration(cfg.HTTP.RequestTimeout) * time.Second))
	}
	
	// Request size limit
	if cfg.HTTP.MaxRequestSize > 0 {
		r.Use(SizeLimitMiddleware(cfg.HTTP.MaxRequestSize))
	}
	
	// Body logging (only in development)
	r.Use(BodyLoggingMiddleware(logger, cfg.HTTP.EnableBodyLogging))
	
	r.Use(LoggingMiddleware(logger))
	r.Use(MetricsMiddleware())
	r.Use(CORSMiddleware()) // CORS support
	r.Use(CompressionMiddleware()) // Response compression
	r.Use(gin.Recovery())

	api := r.Group("/api/v1")

	// user (public)
	api.POST("/users/register", userHandler.Register)
	api.POST("/users/login", RateLimitMiddleware(loginLimiter, "login", userHandler.Login))

	// auth (refresh/logout)
	api.POST("/auth/refresh", authHandler.Refresh)
	api.POST("/auth/logout", authHandler.Logout)

	// Public endpoints with response caching
	publicGroup := api.Group("/")
	if redisClient != nil {
		// Cache public GET endpoints for 5 minutes
		publicGroup.Use(ResponseCacheMiddleware(redisClient, DefaultCacheTTL))
	}

	// book (public) - cached
	publicGroup.GET("/books", bookHandler.List)
	publicGroup.GET("/books/:id", bookHandler.GetByID)
	publicGroup.GET("/books/:id/reviews", reviewHandler.List)

	// authenticated routes
	authGroup := api.Group("/")
	authGroup.Use(AuthMiddleware(jwtMgr))

	// 2FA routes (authenticated)
	if totpHandler != nil {
		authGroup.POST("/auth/2fa/generate", totpHandler.Generate2FA)
		authGroup.POST("/auth/2fa/enable", totpHandler.Enable2FA)
		authGroup.POST("/auth/2fa/disable", totpHandler.Disable2FA)
		authGroup.POST("/auth/2fa/verify", totpHandler.Verify2FA)
	}

	// user profile
	authGroup.GET("/users/me", userHandler.GetProfile)
	authGroup.PUT("/users/me", userHandler.UpdateProfile)
	authGroup.PUT("/users/me/password", userHandler.ChangePassword)

	// cart
	authGroup.GET("/cart", cartHandler.GetCart)
	authGroup.POST("/cart/items", cartHandler.AddItem)
	authGroup.DELETE("/cart", cartHandler.Clear)

	// review
	authGroup.POST("/books/:id/reviews", reviewHandler.Create)

	// order
	authGroup.GET("/orders", orderHandler.List)
	authGroup.POST("/orders/checkout", orderHandler.Checkout)
	authGroup.GET("/orders/:id", orderHandler.GetByID)
	authGroup.POST("/orders/:id/cancel", orderHandler.Cancel)

	// payment
	authGroup.POST("/payments", paymentHandler.Create)
	authGroup.GET("/payments/:id", paymentHandler.GetByID)
	authGroup.GET("/orders/:id/payment", paymentHandler.GetByOrderID)
	authGroup.POST("/payments/:id/process", paymentHandler.Process)

	// wishlist
	authGroup.GET("/wishlist", wishlistHandler.List)
	authGroup.POST("/wishlist", wishlistHandler.Add)
	authGroup.DELETE("/wishlist/:book_id", wishlistHandler.Remove)

	// admin routes
	adminGroup := api.Group("/admin")
	adminGroup.Use(AuthMiddleware(jwtMgr))
	adminGroup.Use(AdminMiddleware())

	// admin books
	adminGroup.POST("/books", bookAdminHandler.Create)
	adminGroup.PUT("/books/:id", bookAdminHandler.Update)
	adminGroup.DELETE("/books/:id", bookAdminHandler.Delete)

	// admin coupons
	adminGroup.GET("/coupons", couponAdminHandler.List)
	adminGroup.GET("/coupons/stats", couponAdminHandler.GetStats)
	adminGroup.POST("/coupons", couponAdminHandler.Create)
	adminGroup.GET("/coupons/:id", couponAdminHandler.GetByID)
	adminGroup.PUT("/coupons/:id", couponAdminHandler.Update)
	adminGroup.DELETE("/coupons/:id", couponAdminHandler.Delete)

	// admin orders
	adminGroup.GET("/orders", orderAdminHandler.List)
	adminGroup.GET("/orders/:id", orderAdminHandler.GetByID)
	adminGroup.PUT("/orders/:id/status", orderAdminHandler.UpdateStatus)
	adminGroup.GET("/orders/export", orderAdminHandler.ExportCSV)

	// admin analytics
	adminGroup.GET("/analytics/revenue", analyticsHandler.GetRevenueStats)
	adminGroup.GET("/analytics/top-books", analyticsHandler.GetTopBooks)
	adminGroup.GET("/analytics/dashboard", analyticsHandler.GetDashboardStats)

	// admin inventory
	adminGroup.GET("/inventory/low-stock", inventoryHandler.CheckLowStock)
	adminGroup.POST("/inventory/check-out-of-stock", inventoryHandler.AutoDisableOutOfStock)

	// metrics (Prometheus)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// health endpoints (liveness / readiness)
	r.GET("/healthz", healthHandler.Liveness)
	r.GET("/readyz", healthHandler.Readiness)

	// admin dashboard (simple HTML page)
	r.GET("/admin", AdminDashboard)
	r.GET("/admin/dashboard", AdminDashboard)

	return r
}



