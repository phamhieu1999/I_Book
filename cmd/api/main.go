package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"project1/internal/auth"
	"project1/internal/book"
	"project1/internal/cart"
	"project1/internal/config"
	httpTransport "project1/internal/http"
	"project1/internal/infra/mongo"
	"project1/internal/infra/postgres"
	"project1/internal/infra/redis"
	"project1/internal/inventory"
	"project1/internal/logger"
	"project1/internal/analytics"
	"project1/internal/coupon"
	"project1/internal/notification"
	"project1/internal/order"
	"project1/internal/payment"
	"project1/internal/ratelimit"
	"project1/internal/review"
	"project1/internal/user"
	"project1/internal/wishlist"
	"project1/internal/job"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.LoadAndValidate()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	appLogger, err := logger.New(os.Getenv("APP_ENV"))
	if err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer appLogger.Sync()

	pgPool, err := postgres.NewPool(ctx, postgres.Config{DSN: cfg.Postgres.DSN})
	if err != nil {
		log.Fatalf("failed to init postgres: %v", err)
	}
	defer pgPool.Close()

	mongoClient, err := mongo.NewClient(ctx, mongo.Config{
		URI:      cfg.Mongo.URI,
		Database: cfg.Mongo.Database,
	})
	if err != nil {
		log.Fatalf("failed to init mongo: %v", err)
	}
	defer func() {
		_ = mongoClient.Disconnect(context.Background())
	}()
	mongoDB := mongoClient.Database(cfg.Mongo.Database)

	redisClient := redis.NewClient(redis.Config{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("failed to close redis: %v", err)
		}
	}()

	jwtMgr := auth.NewJWTManager(cfg.Auth.JWTSecret, time.Duration(cfg.Auth.JWTTTLMinutes)*time.Minute)
	refreshStore := auth.NewPGRefreshStore(pgPool)
	authSvc := auth.NewService(jwtMgr, refreshStore, cfg.Auth.RefreshTTLDays)

	// domain wiring
	userRepo := user.NewPostgresRepo(pgPool)
	lockoutSvc := user.NewLockoutService(redisClient)
	userSvc := user.NewService(userRepo, func(ctx context.Context, userID int64, role string) (string, string, error) {
		return authSvc.GenerateTokens(ctx, userID, role)
	}, lockoutSvc)
	userHandler := user.NewHandler(userSvc)

	bookCoreRepo := book.NewPostgresRepo(pgPool)
	bookDetailRepo := book.NewMongoDetailRepo(mongoDB)
	bookCache := book.NewRedisCache(redisClient)
	reviewRepo := review.NewMongoRepo(mongoDB)
	reviewSvc := review.NewService(reviewRepo)
	bookSvc := book.NewService(bookCoreRepo, bookDetailRepo, bookCache, reviewSvc)
	bookHandler := book.NewHandler(bookSvc)
	bookAdminSvc := book.NewAdminService(bookCoreRepo, bookCache)
	bookAdminHandler := book.NewAdminHandler(bookAdminSvc)

	cartRepo := cart.NewPostgresRepo(pgPool)
	cartSvc := cart.NewService(cartRepo, bookCoreRepo)
	cartHandler := cart.NewHandler(cartSvc)

	couponRepo := coupon.NewPostgresRepo(pgPool)
	couponSvc := coupon.NewService(couponRepo)
	couponAdminHandler := coupon.NewAdminHandler(couponSvc)

	notificationSvc := notification.NewService()

	orderRepo := order.NewPostgresRepo(pgPool)
	// Create adapter to match order.CouponService interface
	couponAdapter := &order.CouponServiceAdapter{Svc: couponSvc}
	orderSvc := order.NewService(pgPool, orderRepo, bookCoreRepo, cartRepo, couponAdapter, userRepo, notificationSvc)
	orderHandler := order.NewHandler(orderSvc)
	orderAdminSvc := order.NewAdminService(orderRepo, userRepo, notificationSvc)
	orderAdminHandler := order.NewAdminHandler(orderAdminSvc)

	// rate limiters
	loginLimiter := ratelimit.NewLimiter(redisClient, "rl:login", 10, time.Minute)
	reviewLimiter := ratelimit.NewLimiter(redisClient, "rl:review", 30, time.Minute)

	reviewHandler := review.NewHandler(reviewSvc, reviewLimiter)
	authHandler := httpTransport.NewAuthHandler(authSvc)

	wishlistRepo := wishlist.NewPostgresRepo(pgPool)
	wishlistSvc := wishlist.NewService(wishlistRepo)
	wishlistHandler := wishlist.NewHandler(wishlistSvc)

	// Get version from build info or default
	version := os.Getenv("APP_VERSION")
	if version == "" {
		version = "1.0.0-dev"
	}
	healthHandler := httpTransport.NewHealthHandler(pgPool, redisClient, version)

	analyticsRepo := analytics.NewPostgresRepo(pgPool)
	analyticsCache := analytics.NewAnalyticsCache(redisClient, 30*time.Minute)
	analyticsSvc := analytics.NewService(analyticsRepo, analyticsCache)
	analyticsHandler := analytics.NewHandler(analyticsSvc)

	paymentRepo := payment.NewPostgresRepo(pgPool)
	paymentSvc := payment.NewService(paymentRepo)
	paymentHandler := payment.NewHandler(paymentSvc)

	inventorySvc := inventory.NewService(bookCoreRepo, notificationSvc)
	inventoryHandler := inventory.NewHandler(inventorySvc)

	// 2FA setup (after userRepo is created)
	totpStore := auth.NewTOTPStore(pgPool)
	totpSvc := auth.NewTOTPService(totpStore)
	totpHandler := auth.NewTOTPHandler(totpSvc, &auth.UserServiceAdapter{
		GetByIDFunc: func(ctx context.Context, userID int64) (*auth.UserInfo, error) {
			u, err := userRepo.GetByID(ctx, userID)
			if err != nil {
				return nil, err
			}
			return &auth.UserInfo{
				ID:    u.ID,
				Email: u.Email,
				Name:  u.Name,
			}, nil
		},
	})

	// Background jobs
	scheduler := job.NewScheduler(appLogger)
	scheduler.Register(job.NewCouponCleanupJob(pgPool, appLogger))
	scheduler.Register(job.NewCacheWarmingJob(pgPool, appLogger))
	scheduler.Register(job.NewAnalyticsRefreshJob(appLogger))
	scheduler.Start(ctx)

	router := httpTransport.NewRouter(cfg, appLogger, jwtMgr, authHandler, healthHandler, userHandler, bookHandler, bookAdminHandler, cartHandler, orderHandler, orderAdminHandler, reviewHandler, wishlistHandler, couponAdminHandler, analyticsHandler, paymentHandler, inventoryHandler, loginLimiter, totpHandler, redisClient)

	srv := &http.Server{
		Addr:    cfg.HTTP.Address,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctxShutdown, cancelShutdown := context.WithTimeout(ctx, 5*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(ctxShutdown); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
}


