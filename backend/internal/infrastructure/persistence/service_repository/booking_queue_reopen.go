package persistence

import (
	"backend/internal/domain/patient"
	"backend/pkg/constants"
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/sirupsen/logrus"
)

var ErrBookingNotExpired = errors.New("booking is not expired")

func (r *bookingQueueRepository) GetBookingQueueByID(ctx context.Context, queueId int) (*patient.BookingQueue, error) {
	bq := &patient.BookingQueue{}
	if err := r.db.NewSelect().Model(bq).Where("queue_id = ?", queueId).Scan(ctx); err != nil {
		return nil, err
	}
	return bq, nil
}

func (r *bookingQueueRepository) ReopenExpiredBooking(ctx context.Context, queueId int, reopenedAt time.Time) (*patient.BookingQueue, error) {
	bq := &patient.BookingQueue{QueueId: queueId}
	err := r.db.NewUpdate().
		Model(bq).
		Set("booking_status = ?", constants.BookingStatusPendingPayment).
		Set("created_at = ?", reopenedAt).
		Set("payment_deadline = NULL").
		Where("queue_id = ?", queueId).
		Where("booking_status = ?", constants.BookingStatusExpired).
		Returning("*").
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBookingNotExpired
	}
	if err != nil {
		logrus.Errorf("Repository layer: %v", err)
		return nil, err
	}
	return bq, nil
}
