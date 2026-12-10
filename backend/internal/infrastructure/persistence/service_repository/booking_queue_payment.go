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

var ErrBookingNotPending = errors.New("booking is not pending payment")

const PendingPaymentTTL = 30 * time.Minute

func (r *bookingQueueRepository) ConfirmPayment(ctx context.Context, queueId int, paymentIntentId string) (*patient.BookingQueue, error) {
	bq := &patient.BookingQueue{QueueId: queueId}
	err := r.db.NewUpdate().
		Model(bq).
		Set("payment_status = ?", constants.PaymentStatusPaid).
		Set("booking_status = ?", constants.BookingStatusWaiting).
		Set("payment_intent_id = ?", paymentIntentId).
		Where("queue_id = ?", queueId).
		Where("booking_status = ?", constants.BookingStatusPendingPayment).
		Returning("*").
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBookingNotPending
	}
	if err != nil {
		logrus.Errorf("Repository layer: %v", err)
		return nil, err
	}
	return bq, nil
}

func (r *bookingQueueRepository) IsPaymentRecorded(ctx context.Context, queueId int, paymentIntentId string) (bool, error) {
	return r.db.NewSelect().
		Model((*patient.BookingQueue)(nil)).
		Where("queue_id = ?", queueId).
		Where("payment_intent_id = ?", paymentIntentId).
		Where("payment_status = ?", constants.PaymentStatusPaid).
		Exists(ctx)
}

func (r *bookingQueueRepository) ExpirePendingBooking(ctx context.Context, queueId int) error {
	_, err := r.db.NewUpdate().
		Model((*patient.BookingQueue)(nil)).
		Set("booking_status = ?", constants.BookingStatusExpired).
		Where("queue_id = ?", queueId).
		Where("booking_status = ?", constants.BookingStatusPendingPayment).
		Where("payment_deadline IS NOT NULL AND payment_deadline <= now()").
		Exec(ctx)
	if err != nil {
		logrus.Errorf("Repository layer: %v", err)
	}
	return err
}

func (r *bookingQueueRepository) ExpireStalePendingBookings(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.db.NewUpdate().
		Model((*patient.BookingQueue)(nil)).
		Set("booking_status = ?", constants.BookingStatusExpired).
		Where("booking_status = ?", constants.BookingStatusPendingPayment).
		Where("COALESCE(payment_deadline, created_at + make_interval(secs => ?)) < ?", PendingPaymentTTL.Seconds(), now).
		Exec(ctx)
	if err != nil {
		logrus.Errorf("Repository layer: %v", err)
		return 0, err
	}
	return res.RowsAffected()
}
