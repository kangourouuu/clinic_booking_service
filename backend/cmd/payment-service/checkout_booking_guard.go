package main

import (
	"backend/internal/domain/patient"
	"backend/pkg/constants"
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/uptrace/bun"
)

var (
	errInvalidPatientID     = errors.New("caller identity is not a valid patient id")
	errBookingQueueNotFound = errors.New("booking queue not found")
	errBookingNotOwned      = errors.New("booking queue belongs to another patient")
	errBookingNotPending    = errors.New("booking queue is not pending payment")
)

type bookingQueueLookup interface {
	GetBookingQueue(ctx context.Context, queueID int) (*patient.BookingQueue, error)
}

type bunBookingQueueLookup struct {
	db *bun.DB
}

func (l bunBookingQueueLookup) GetBookingQueue(ctx context.Context, queueID int) (*patient.BookingQueue, error) {
	bq := &patient.BookingQueue{}
	if err := l.db.NewSelect().Model(bq).Where("queue_id = ?", queueID).Scan(ctx); err != nil {
		return nil, err
	}
	return bq, nil
}

func verifyCheckoutBooking(ctx context.Context, lookup bookingQueueLookup, patientID string, queueID int) error {
	callerID, err := uuid.Parse(patientID)
	if err != nil {
		return errInvalidPatientID
	}

	bq, err := lookup.GetBookingQueue(ctx, queueID)
	if errors.Is(err, sql.ErrNoRows) {
		return errBookingQueueNotFound
	}
	if err != nil {
		return err
	}

	if bq.PatientId != callerID {
		return errBookingNotOwned
	}
	if bq.BookingStatus != constants.BookingStatusPendingPayment {
		return errBookingNotPending
	}
	return nil
}

func checkoutBookingRejection(err error) (int, string) {
	switch {
	case errors.Is(err, errInvalidPatientID):
		return http.StatusUnauthorized, "Authentication required."
	case errors.Is(err, errBookingQueueNotFound):
		return http.StatusNotFound, "Booking not found."
	case errors.Is(err, errBookingNotOwned):
		return http.StatusForbidden, "Booking does not belong to you."
	case errors.Is(err, errBookingNotPending):
		return http.StatusConflict, "Booking is not awaiting payment."
	case errors.Is(err, errPaymentWindowClosed):
		return http.StatusConflict, "Payment window has closed. Reopen the booking to pay."
	default:
		logrus.Errorf("Failed to verify checkout booking: %v", err)
		return http.StatusInternalServerError, "Failed to verify booking."
	}
}
