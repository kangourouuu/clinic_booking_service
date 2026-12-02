package main

import (
	"backend/internal/domain/patient"
	persistence "backend/internal/infrastructure/persistence/service_repository"
	"backend/pkg/app_response/response"
	"backend/pkg/constants"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const pgUniqueViolation = "23505"

func (h bookingHandlers) reopen(c *gin.Context) {
	patientUUID, ok := authenticatedPatientUUID(c)
	if !ok {
		return
	}

	queueID, err := strconv.Atoi(c.Param("id"))
	if err != nil || queueID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid queue ID"})
		return
	}

	ctx := c.Request.Context()
	now := time.Now()
	bq, err := h.bookingRepo.GetBookingQueueByID(ctx, queueID)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found."})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load booking."})
		return
	}
	if status, message := reopenRejection(bq, patientUUID, now); status != 0 {
		c.JSON(status, gin.H{"error": message})
		return
	}

	reopened, err := h.bookingRepo.ReopenExpiredBooking(ctx, queueID, now)
	switch {
	case isSlotConflict(err):
		c.JSON(http.StatusConflict, gin.H{"error": "This slot is no longer available. Please book again."})
	case errors.Is(err, persistence.ErrBookingNotExpired):
		c.JSON(http.StatusConflict, gin.H{"error": "Only expired bookings can be reopened."})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reopen booking."})
	default:
		c.JSON(http.StatusOK, response.NewCustomSuccessResponse(http.StatusOK, reopened, "Booking reopened for payment"))
	}
}

func reopenRejection(bq *patient.BookingQueue, callerID uuid.UUID, now time.Time) (int, string) {
	if bq.PatientId != callerID {
		return http.StatusForbidden, "Booking does not belong to you."
	}
	if bq.BookingStatus != constants.BookingStatusExpired {
		return http.StatusConflict, "Only expired bookings can be reopened."
	}
	if !bq.AppointmentDate.After(now) {
		return http.StatusConflict, "This appointment has already passed. Please book again."
	}
	return 0, ""
}

func isSlotConflict(err error) bool {
	var pgErr interface{ Field(byte) string }
	return errors.As(err, &pgErr) && pgErr.Field('C') == pgUniqueViolation
}
