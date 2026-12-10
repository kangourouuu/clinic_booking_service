package main

import (
	"backend/internal/api/middleware"
	"backend/pkg/observability"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func newRouter(h bookingHandlers, upgrader *websocket.Upgrader, staffHub, publicHub *Hub) *gin.Engine {
	r := gin.New()
	observability.Instrument(r, "booking-service")
	r.Use(gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "booking-service"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready", "service": "booking-service"})
	})

	r.GET("/ws/queues", queueSocketHandler(upgrader, publicHub, h.bookingUsecase, publicQueueView))
	r.GET("/api/v1/queues/board", h.board)

	protected := r.Group("/api", middleware.AuthMiddleware())
	protected.GET("/nurse/queues", middleware.RequireRole("nurse"), queueSocketHandler(upgrader, staffHub, h.bookingUsecase, staffQueueView))
	protected.GET("/doctor/queues", middleware.RequireRole("doctor"), queueSocketHandler(upgrader, staffHub, h.bookingUsecase, staffQueueView))

	protected.POST("/v1/bookings", middleware.RequireRole("patient"), h.create)
	protected.POST("/v1/bookings/:id/reopen", middleware.RequireRole("patient"), h.reopen)
	protected.POST("/patient/register-service/:serviceId", middleware.RequireRole("patient"), h.create)
	protected.GET("/v1/bookings/history", h.history)
	protected.GET("/patient/history_booking", h.history)
	protected.GET("/patient/detail_booking", h.detail)

	protected.DELETE("/nurse/mark_complete", middleware.RequireRole("nurse", "doctor"), h.markComplete)
	protected.DELETE("/v1/queues/:id/complete", middleware.RequireRole("nurse", "doctor"), h.markComplete)

	return r
}
