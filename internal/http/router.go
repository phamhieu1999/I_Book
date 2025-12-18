package http

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"project1/internal/auth"
	"project1/internal/book"
	"project1/internal/cart"
	"project1/internal/order"
	"project1/internal/review"
	"project1/internal/ratelimit"
	"project1/internal/user"
	"project1/internal/wishlist"
)

func NewRouter(
	logger *zap.Logger,
	jwtMgr *auth.JWTManager,
	authHandler *AuthHandler,
	healthHandler *HealthHandler,
	userHandler *user.Handler,
	bookHandler *book.Handler,
	cartHandler *cart.Handler,
	orderHandler *order.Handler,
	reviewHandler *review.Handler,
	wishlistHandler *wishlist.Handler,
	loginLimiter *ratelimit.Limiter,
) *gin.Engine {
	r := gin.New()
	r.Use(RequestIDMiddleware())
	r.Use(LoggingMiddleware(logger))
	r.Use(MetricsMiddleware())
	r.Use(gin.Recovery())

	api := r.Group("/api/v1")

	// user (public)
	api.POST("/users/register", userHandler.Register)
	api.POST("/users/login", RateLimitMiddleware(loginLimiter, "login", userHandler.Login))

	// auth (refresh/logout)
	api.POST("/auth/refresh", authHandler.Refresh)
	api.POST("/auth/logout", authHandler.Logout)

	// book (public)
	api.GET("/books", bookHandler.List)
	api.GET("/books/:id", bookHandler.GetByID)
	api.GET("/books/:id/reviews", reviewHandler.List)

	// authenticated routes
	authGroup := api.Group("/")
	authGroup.Use(AuthMiddleware(jwtMgr))

	// cart
	authGroup.GET("/cart", cartHandler.GetCart)
	authGroup.POST("/cart/items", cartHandler.AddItem)
	authGroup.DELETE("/cart", cartHandler.Clear)

	// review
	authGroup.POST("/books/:id/reviews", reviewHandler.Create)

	// order
	authGroup.POST("/orders/checkout", orderHandler.Checkout)
	authGroup.GET("/orders/:id", orderHandler.GetByID)

	// wishlist
	authGroup.GET("/wishlist", wishlistHandler.List)
	authGroup.POST("/wishlist", wishlistHandler.Add)
	authGroup.DELETE("/wishlist/:book_id", wishlistHandler.Remove)

	// metrics (Prometheus)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// health endpoints (liveness / readiness)
	r.GET("/healthz", healthHandler.Liveness)
	r.GET("/readyz", healthHandler.Readiness)

	return r
}



