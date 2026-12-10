package main

import (
	"backend/internal/domain/patient"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stripe/stripe-go/v82"
)

var paymentWindowDeadline = time.Unix(1_900_000_000, 0)

func pendingBookingWithDeadline(deadline time.Time) *fakeBookingQueueLookup {
	bq := pendingBookingFor(checkoutOwnerID)
	bq.PaymentDeadline = &deadline
	return &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{checkoutQueueID: bq}}
}

func completedCheckoutEventPaidAt(t *testing.T, paidAt time.Time) (string, string) {
	t.Helper()
	return signedStripeEventCreatedAt(t, string(stripe.EventTypeCheckoutSessionCompleted), paidAt, map[string]any{
		"id": refundTestSessionID, "object": "checkout.session", "metadata": checkoutSessionMetadata("42"), "payment_intent": refundTestIntentID,
	})
}

func TestCompletedPaymentAgainstDeadlineBoundary(t *testing.T) {
	cases := map[string]struct {
		paidAt   time.Time
		refunded bool
	}{
		"before deadline confirms":     {paymentWindowDeadline.Add(-time.Minute), false},
		"exactly at deadline confirms": {paymentWindowDeadline, false},
		"one second after refunds":     {paymentWindowDeadline.Add(time.Second), true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			refunds := &refundRecorder{}
			store := newRecordingEventStore()
			body, sig := completedCheckoutEventPaidAt(t, tc.paidAt)

			w := postWebhookTo(webhookRouterWith(pendingBookingWithDeadline(paymentWindowDeadline), store, refunds), body, sig)

			if tc.refunded {
				assert.Equal(t, http.StatusOK, w.Code)
				assert.Contains(t, w.Body.String(), "refunded")
				assert.Len(t, refunds.calls, 1)
				assert.Contains(t, store.processed, refundTestEventID)
				return
			}
			assert.Empty(t, refunds.calls)
			assert.Equal(t, http.StatusInternalServerError, w.Code)
			assert.Contains(t, w.Body.String(), "Failed to publish booking update")
			assert.Empty(t, store.processed)
		})
	}
}

func TestCompletedPaymentWithoutDeadlineIsRefunded(t *testing.T) {
	refunds := &refundRecorder{}
	lookup := &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{checkoutQueueID: pendingBookingFor(checkoutOwnerID)}}
	body, sig := completedCheckoutEventPaidAt(t, time.Now())

	w := postWebhookTo(webhookRouterWith(lookup, newRecordingEventStore(), refunds), body, sig)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Len(t, refunds.calls, 1)
	assert.Equal(t, "refund-"+refundTestEventID, stripe.StringValue(refunds.calls[0].IdempotencyKey))
}
