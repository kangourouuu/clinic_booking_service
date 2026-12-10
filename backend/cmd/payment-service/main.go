package main

import (
	"backend/internal/api/middleware"
	"backend/internal/infrastructure/db"
	persistence "backend/internal/infrastructure/persistence/service_repository"
	paymentusecase "backend/internal/usecase/payment_usecase"
	"backend/pkg/config"
	dbinit "backend/pkg/db_init"
	"backend/pkg/idempotency"
	"backend/pkg/observability"
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v82"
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

	rabbitMQClient, err := dbinit.InitRabbitMQ()
	if err != nil {
		logrus.Warn("RabbitMQ connection not available for payment service: ", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "9004"
	}

	stripeKey := os.Getenv("STRIPE_SECRET_KEY")
	if stripeKey == "" {
		stripeKey = os.Getenv("STRIPE_API")
	}
	stripe.Key = stripeKey

	webhookSecret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	if webhookSecret == "" {
		logrus.Fatal("STRIPE_WEBHOOK_SECRET is required")
	}

	handlers := paymentHandlers{
		serviceRepo:      persistence.NewServiceRepository(dbClient),
		bookingLookup:    bunBookingQueueLookup{db: dbClient},
		eventStore:       idempotency.NewEventStore(dbClient),
		paymentUsecase:   paymentusecase.NewPaymentMethods(),
		bookingPublisher: rabbitMQBookingPublisher(rabbitMQClient),
		webhookSecret:    webhookSecret,
		refundPayment:    issueStripeRefund,
		refunds:          bunBookingRefundRecorder{db: dbClient},
		deadlines:        bunPaymentDeadlineClaimer{db: dbClient},
		createSession:    createStripeCheckoutSession,
	}

	r := newRouter(handlers)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		logrus.Infof("Payment Service running on port :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Payment Service listen error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down Payment Service...")
	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelTimeout()
	_ = srv.Shutdown(ctxTimeout)
	logrus.Info("Payment Service stopped cleanly.")
}

type paymentHandlers struct {
	serviceRepo      persistence.ServiceRepository
	bookingLookup    bookingQueueLookup
	eventStore       idempotency.EventStore
	paymentUsecase   paymentusecase.PaymentMethods
	bookingPublisher bookingMessagePublisher
	webhookSecret    string
	refundPayment    refundIssuer
	refunds          bookingRefundRecorder
	deadlines        paymentDeadlineClaimer
	createSession    checkoutSessionCreator
}

func newRouter(h paymentHandlers) *gin.Engine {
	r := gin.New()
	observability.Instrument(r, "payment-service")
	r.Use(gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "payment-service"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready", "service": "payment-service"})
	})

	apiGroup := r.Group("/api")
	apiGroup.POST("/v1/payments/checkout", middleware.AuthMiddleware(), middleware.RequireRole("patient"), h.checkout)
	apiGroup.POST("/payment/webhook", h.stripeWebhook)
	apiGroup.POST("/v1/payments/webhook", h.stripeWebhook)
	apiGroup.POST("/v1/payments/refund", middleware.AuthMiddleware(), middleware.RequireRole("admin"), h.refund)

	return r
}
