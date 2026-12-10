package main

import (
	"backend/internal/domain/patient"
	"backend/pkg/constants"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/uptrace/bun"
)

const checkoutPaymentWindow = 31 * time.Minute

var errPaymentWindowClosed = errors.New("payment window has closed")

type paymentDeadlineClaimer interface {
	ClaimPaymentDeadline(ctx context.Context, queueID int) (*time.Time, error)
	ReleasePaymentDeadline(ctx context.Context, queueID int, deadline time.Time) error
}

type bunPaymentDeadlineClaimer struct {
	db *bun.DB
}

func (c bunPaymentDeadlineClaimer) ClaimPaymentDeadline(ctx context.Context, queueID int) (*time.Time, error) {
	bq := &patient.BookingQueue{QueueId: queueID}
	err := c.db.NewUpdate().
		Model(bq).
		Set("payment_deadline = now() + make_interval(secs => ?)", checkoutPaymentWindow.Seconds()).
		Where("queue_id = ?", queueID).
		Where("booking_status = ?", constants.BookingStatusPendingPayment).
		Where("payment_deadline IS NULL").
		Returning("*").
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return bq.PaymentDeadline, nil
}

func (c bunPaymentDeadlineClaimer) ReleasePaymentDeadline(ctx context.Context, queueID int, deadline time.Time) error {
	_, err := c.db.NewUpdate().
		Model((*patient.BookingQueue)(nil)).
		Set("payment_deadline = NULL").
		Where("queue_id = ?", queueID).
		Where("payment_deadline = ?", deadline).
		Exec(ctx)
	return err
}

func (h paymentHandlers) paymentDeadlineFor(ctx context.Context, queueID int, now time.Time) (time.Time, bool, error) {
	claimed, err := h.deadlines.ClaimPaymentDeadline(ctx, queueID)
	if err != nil {
		return time.Time{}, false, err
	}
	if claimed != nil {
		return *claimed, true, nil
	}

	bq, err := h.bookingLookup.GetBookingQueue(ctx, queueID)
	if err != nil {
		return time.Time{}, false, err
	}
	deadline, err := reusablePaymentDeadline(bq, now)
	return deadline, false, err
}

func (h paymentHandlers) releaseUnusedDeadline(ctx context.Context, queueID int, deadline time.Time) {
	if err := h.deadlines.ReleasePaymentDeadline(context.WithoutCancel(ctx), queueID, deadline); err != nil {
		logrus.Errorf("Failed to release payment deadline for booking %d: %v", queueID, err)
	}
}

func reusablePaymentDeadline(bq *patient.BookingQueue, now time.Time) (time.Time, error) {
	if bq.BookingStatus != constants.BookingStatusPendingPayment {
		return time.Time{}, errBookingNotPending
	}
	if bq.PaymentDeadline == nil || !now.Before(*bq.PaymentDeadline) {
		return time.Time{}, errPaymentWindowClosed
	}
	return *bq.PaymentDeadline, nil
}

func checkoutIdempotencyKey(queueID int, deadline time.Time) string {
	return fmt.Sprintf("checkout:%d:%d", queueID, deadline.Unix())
}
