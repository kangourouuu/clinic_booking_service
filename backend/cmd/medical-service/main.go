package main

import (
	"backend/internal/infrastructure/db"
	persistence "backend/internal/infrastructure/persistence/service_repository"
	doctorrepository "backend/internal/infrastructure/persistence/staff_repository/doctor_repository"
	doctorusecase "backend/internal/usecase/doctor_usecase"
	serviceusecase "backend/internal/usecase/service_usecase"
	"backend/pkg/config"
	dbinit "backend/pkg/db_init"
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

	port := os.Getenv("PORT")
	if port == "" {
		port = "9005"
	}

	receiptRepo := doctorrepository.NewDrugReceiptRepository(dbClient)
	doctorRepo := doctorrepository.NewDoctorRepo(dbClient)
	bookingRepo := persistence.NewBookingQueueRepository(dbClient)

	doctorUsecase := doctorusecase.NewDoctorUsecase(doctorRepo, receiptRepo)
	bookingUsecase := serviceusecase.NewBookingQueueUsecase(bookingRepo)

	r := newRouter(dbClient, doctorUsecase, bookingUsecase)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		logrus.Infof("Medical Service running on port :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Medical Service listen error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down Medical Service...")
	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelTimeout()
	_ = srv.Shutdown(ctxTimeout)
	logrus.Info("Medical Service stopped cleanly.")
}
