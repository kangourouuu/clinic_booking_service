package main

import (
	"backend/internal/api/middleware"
	"backend/internal/domain/patient"
	persistence "backend/internal/infrastructure/persistence/service_repository"
	"backend/internal/infrastructure/redis"
	serviceusecase "backend/internal/usecase/service_usecase"
	"backend/pkg/app_response/response"
	"backend/pkg/common/pagination"
	"backend/pkg/constants"
	"backend/pkg/distributed_lock"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type bookingHandlers struct {
	bookingRepo    persistence.BookingQueuueRepository
	bookingUsecase serviceusecase.BookingQueueUseCase
	locker         distributed_lock.Locker
	redisClient    redis.RedisClient
	boardCache     boardCache
}

type createBookingRequest struct {
	PatientName     string    `json:"patient_name"`
	PatientEmail    string    `json:"patient_email"`
	PatientPhone    string    `json:"patient_phone"`
	ServiceID       string    `json:"service_id"`
	ServiceName     string    `json:"service_name"`
	ServiceCode     string    `json:"service_code"`
	ServiceCost     float64   `json:"service_cost"`
	DoctorID        string    `json:"doctor_id"`
	DoctorName      string    `json:"doctor_name"`
	AppointmentDate time.Time `json:"appointment_date"`
	TimeSlot        string    `json:"time_slot"`
	Notes           string    `json:"notes"`
}

func authenticatedPatientUUID(c *gin.Context) (uuid.UUID, bool) {
	userID, _, err := middleware.GetUserInfoFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required."})
		return uuid.Nil, false
	}
	patientUUID, err := uuid.Parse(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid patient UUID format"})
		return uuid.Nil, false
	}
	return patientUUID, true
}

func (h bookingHandlers) create(c *gin.Context) {
	var req createBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	patientUUID, ok := authenticatedPatientUUID(c)
	if !ok {
		return
	}

	lockKey := fmt.Sprintf("slot:%s:%s:%s", req.DoctorID, req.AppointmentDate.Format("2006-01-02"), req.TimeSlot)
	lockToken, acquired, err := h.locker.Acquire(c.Request.Context(), lockKey, 15*time.Second)
	if err != nil || !acquired {
		c.JSON(http.StatusConflict, gin.H{"error": "This appointment slot is currently being booked by another user. Please choose another slot."})
		return
	}
	defer func() {
		_ = h.locker.Release(context.Background(), lockKey, lockToken)
	}()

	var docUUID *uuid.UUID
	if req.DoctorID != "" {
		if d, err := uuid.Parse(req.DoctorID); err == nil {
			docUUID = &d
		}
	}

	queueNumber := fmt.Sprintf("A-%d", time.Now().Unix()%900+100)

	bq := &patient.BookingQueue{
		PatientId:          patientUUID,
		PatientName:        req.PatientName,
		PatientEmail:       req.PatientEmail,
		PatientPhoneNumber: req.PatientPhone,
		ServiceId:          req.ServiceID,
		ServiceName:        req.ServiceName,
		ServiceCode:        req.ServiceCode,
		ServiceCost:        req.ServiceCost,
		DoctorId:           docUUID,
		DoctorName:         req.DoctorName,
		TimeSlot:           req.TimeSlot,
		QueueNumber:        queueNumber,
		RoomNumber:         "Room 101",
		Notes:              req.Notes,
		PaymentStatus:      patient.PaymentStatus(constants.PaymentStatusPending),
		BookingStatus:      patient.BookingStatus(constants.BookingStatusPendingPayment),
		AppointmentDate:    req.AppointmentDate,
		CreatedAt:          time.Now(),
	}

	if err := h.bookingRepo.Create(c.Request.Context(), bq); err != nil {
		logrus.Errorf("Booking create failed for patient %s: %v", patientUUID, err)
		c.JSON(http.StatusConflict, gin.H{"error": "Slot already reserved or booking conflict"})
		return
	}

	if h.redisClient.Client != nil {
		_ = h.redisClient.PublishQueueUpdate(c.Request.Context(), "created")
	}

	c.JSON(http.StatusCreated, response.NewCustomSuccessResponse(http.StatusCreated, bq, "Booking created successfully"))
}

func (h bookingHandlers) history(c *gin.Context) {
	patientUUID, ok := authenticatedPatientUUID(c)
	if !ok {
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	pag := &pagination.Pagination{Page: page, PageSize: pageSize}

	list, err := h.bookingUsecase.GetHistoryQueuesByPatientId(c.Request.Context(), pag, patientUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, response.NewCustomSuccessResponse(http.StatusOK, list, "History retrieved"))
}

func (h bookingHandlers) detail(c *gin.Context) {
	queueID, err := strconv.Atoi(c.Query("queueId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid queue ID"})
		return
	}

	detail, err := h.bookingUsecase.GetDetailsBookingByQueueId(c.Request.Context(), queueID)
	if err != nil || detail == nil || !middleware.CanAccessPatientData(c, detail.PatientId.String()) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}
	c.JSON(http.StatusOK, response.NewCustomSuccessResponse(http.StatusOK, detail, "Booking details retrieved"))
}
