package main

import (
	"backend/internal/api/middleware"
	doctorusecase "backend/internal/usecase/doctor_usecase"
	serviceusecase "backend/internal/usecase/service_usecase"
	"backend/pkg/observability"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
)

func newRouter(dbClient *bun.DB, doctorUsecase doctorusecase.DoctorUsecase, bookingUsecase serviceusecase.BookingQueueUseCase) *gin.Engine {
	r := gin.New()
	observability.Instrument(r, "medical-service")
	r.Use(gin.Recovery())
	r.Use(middleware.AllowCORS())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "medical-service"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready", "service": "medical-service"})
	})

	apiGroup := r.Group("/api")
	apiGroup.Use(middleware.AuthMiddleware())
	createReceipt := createReceiptHandler(doctorUsecase, bookingUsecase)
	apiGroup.POST("/doctor/create-receipt", middleware.RequireRole("doctor"), createReceipt)
	apiGroup.POST("/v1/prescriptions", middleware.RequireRole("doctor"), createReceipt)
	apiGroup.GET("/v1/prescriptions/:id", getPrescriptionHandler(dbClient))
	apiGroup.POST("/v1/medical/examinations", middleware.RequireRole("doctor"), createExamHandler(dbClient))
	apiGroup.GET("/v1/medical/records/:patientId", getRecordsHandler(dbClient))

	return r
}
