package main

import (
	"backend/internal/infrastructure/db"
	persistence "backend/internal/infrastructure/persistence/service_repository"
	"backend/internal/infrastructure/redis"
	messagequeue "backend/internal/usecase/message_queue"
	serviceusecase "backend/internal/usecase/service_usecase"
	"backend/pkg/config"
	dbinit "backend/pkg/db_init"
	"backend/pkg/distributed_lock"
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {
	_ = godotenv.Load()
	logrus.SetFormatter(&logrus.JSONFormatter{})

	if err := config.InitConfig(); err != nil {
		logrus.Fatalf("Failed to load config: %v", err)
	}

	if err := dbinit.InitDatabase(); err != nil {
		logrus.Fatalf("Failed to init database: %v", err)
	}

	dbClient := db.DatabaseClient.GetDB()

	rc, err := dbinit.InitRedis()
	var redisClient redis.RedisClient
	if err != nil || rc == nil {
		logrus.Warn("Redis connection not available, running without cache/pubsub")
	} else {
		redisClient = *rc
	}

	rabbitMQClient, err := dbinit.InitRabbitMQ()
	if err != nil {
		logrus.Fatalf("RabbitMQ connection not available: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "9003"
	}

	bookingRepo := persistence.NewBookingQueueRepository(dbClient)
	bookingUsecase := serviceusecase.NewBookingQueueUsecase(bookingRepo)
	locker := distributed_lock.NewRedisLocker(redisClient.Client)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	msgUsecase := messagequeue.NewRabbitMQUsecase(rabbitMQClient, bookingRepo, redisClient)
	if err := msgUsecase.StartBookingConsumer(ctx); err != nil {
		logrus.Fatalf("Booking consumer failed to start: %v", err)
	}

	go runPendingExpiry(ctx, bookingRepo)

	staffHub := newHub()
	publicHub := newHub()
	go staffHub.run()
	go publicHub.run()

	if redisClient.Client != nil {
		go subscribeQueueUpdates(ctx, redisClient.Client, bookingUsecase, staffHub, publicHub)
	}

	handlers := bookingHandlers{
		bookingRepo:    bookingRepo,
		bookingUsecase: bookingUsecase,
		locker:         locker,
		redisClient:    redisClient,
	}
	if redisClient.Client != nil {
		handlers.boardCache = &redisClient
	}
	r := newRouter(handlers, newWebSocketUpgrader(), staffHub, publicHub)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		logrus.Infof("Booking Service running on port :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Booking Service listen error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down Booking Service...")
	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelTimeout()
	_ = srv.Shutdown(ctxTimeout)
	logrus.Info("Booking Service stopped cleanly.")
}
