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
	"project1/internal/logger"
	"project1/internal/order"
	"project1/internal/ratelimit"
	"project1/internal/review"
	"project1/internal/user"
	"project1/internal/wishlist"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := config.Load()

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

	mongoClient, err := mongo.NewClient(ctx, cfg.Mongo)
	if err != nil {
		log.Fatalf("failed to init mongo: %v", err)
	}
	defer func() {
		_ = mongoClient.Disconnect(context.Background())
	}()
	mongoDB := mongoClient.Database(cfg.Mongo.Database)

	redisClient := redis.NewClient(cfg.Redis)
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
	userSvc := user.NewService(userRepo, authSvc.GenerateTokens)
	userHandler := user.NewHandler(userSvc)

	bookCoreRepo := book.NewPostgresRepo(pgPool)
	bookDetailRepo := book.NewMongoDetailRepo(mongoDB)
	bookCache := book.NewRedisCache(redisClient)
	reviewRepo := review.NewMongoRepo(mongoDB)
	reviewSvc := review.NewService(reviewRepo)
	bookSvc := book.NewService(bookCoreRepo, bookDetailRepo, bookCache, reviewSvc)
	bookHandler := book.NewHandler(bookSvc)

	cartRepo := cart.NewPostgresRepo(pgPool)
	cartSvc := cart.NewService(cartRepo, bookCoreRepo)
	cartHandler := cart.NewHandler(cartSvc)

	orderRepo := order.NewPostgresRepo(pgPool)
	orderSvc := order.NewService(pgPool, orderRepo, bookCoreRepo, cartRepo)
	orderHandler := order.NewHandler(orderSvc)

	// rate limiters
	loginLimiter := ratelimit.NewLimiter(redisClient, "rl:login", 10, time.Minute)
	reviewLimiter := ratelimit.NewLimiter(redisClient, "rl:review", 30, time.Minute)

	reviewHandler := review.NewHandler(reviewSvc, reviewLimiter)
	authHandler := httpTransport.NewAuthHandler(authSvc)

	wishlistRepo := wishlist.NewPostgresRepo(pgPool)
	wishlistSvc := wishlist.NewService(wishlistRepo)
	wishlistHandler := wishlist.NewHandler(wishlistSvc)

	healthHandler := httpTransport.NewHealthHandler(pgPool, redisClient)

	router := httpTransport.NewRouter(appLogger, jwtMgr, authHandler, healthHandler, userHandler, bookHandler, cartHandler, orderHandler, reviewHandler, wishlistHandler, loginLimiter)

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


