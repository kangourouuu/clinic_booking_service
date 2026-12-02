package main

import (
	dtoqueue "backend/internal/domain/dto/queue"
	"backend/internal/domain/patient"
	"backend/pkg/constants"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/refund"
)

type refundIssuer func(params *stripe.RefundParams) error

func issueStripeRefund(params *stripe.RefundParams) error {
	_, err := refund.New(params)
	return err
}

func paidWithinPaymentWindow(bq *patient.BookingQueue, paidAt time.Time) bool {
	return bq.BookingStatus == constants.BookingStatusPendingPayment &&
		bq.PaymentDeadline != nil &&
		!paidAt.After(*bq.PaymentDeadline)
}

func alreadyConfirmedWithIntent(bq *patient.BookingQueue, paymentIntentID string) bool {
	return paymentIntentID != "" && bq.PaymentIntentId == paymentIntentID
}

func (h paymentHandlers) refundUnlessPaidInWindow(ctx context.Context, event stripe.Event, message *dtoqueue.BookingQueuePublish) (bool, error) {
	bq, err := h.bookingLookup.GetBookingQueue(ctx, message.QueueId)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if err == nil && (alreadyConfirmedWithIntent(bq, message.PaymentIntentId) || paidWithinPaymentWindow(bq, time.Unix(event.Created, 0))) {
		return false, nil
	}

	params := &stripe.RefundParams{PaymentIntent: stripe.String(message.PaymentIntentId)}
	params.SetIdempotencyKey("refund-" + event.ID)
	if err := h.refundPayment(params); err != nil {
		return false, fmt.Errorf("refund payment intent %s: %w", message.PaymentIntentId, err)
	}
	return true, nil
}
