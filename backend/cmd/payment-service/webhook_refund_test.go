package main

import (
	"backend/internal/domain/patient"
	paymentusecase "backend/internal/usecase/payment_usecase"
	"backend/pkg/constants"
	"backend/pkg/idempotency"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v82"
)

const (
	refundTestEventID   = "evt_test_checkout.session.completed"
	refundTestIntentID  = "pi_42"
	refundTestSessionID = "cs_refund"
)

type refundRecorder struct {
	calls []*stripe.RefundParams
	err   error
}

func (r *refundRecorder) refund(params *stripe.RefundParams) error {
	r.calls = append(r.calls, params)
	return r.err
}

type recordingEventStore struct {
	processed map[string]string
}

func newRecordingEventStore() *recordingEventStore {
	return &recordingEventStore{processed: map[string]string{}}
}

func (s *recordingEventStore) InitSchema(context.Context) error { return nil }

func (s *recordingEventStore) IsEventProcessed(_ context.Context, eventID string) (bool, error) {
	_, ok := s.processed[eventID]
	return ok, nil
}

func (s *recordingEventStore) MarkEventProcessed(_ context.Context, eventID, eventType string) error {
	s.processed[eventID] = eventType
	return nil
}

func pendingCheckoutBooking() bookingQueueLookup {
	return pendingBookingWithDeadline(time.Now().Add(checkoutPaymentWindow))
}

func webhookRouterWith(lookup bookingQueueLookup, store idempotency.EventStore, refunds *refundRecorder) http.Handler {
	return newRouter(paymentHandlers{
		webhookSecret:  webhookTestSecret,
		eventStore:     store,
		paymentUsecase: paymentusecase.NewPaymentMethods(),
		bookingLookup:  lookup,
		refundPayment:  refunds.refund,
	})
}

func postWebhookTo(h http.Handler, body, signature string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/payment/webhook", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Stripe-Signature", signature)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func completedCheckoutEvent(t *testing.T, queueID string) (string, string) {
	t.Helper()
	return signedStripeEvent(t, string(stripe.EventTypeCheckoutSessionCompleted), map[string]any{
		"id": refundTestSessionID, "object": "checkout.session", "metadata": checkoutSessionMetadata(queueID), "payment_intent": refundTestIntentID,
	})
}

func TestCompletedPaymentForExpiredBookingIsRefundedWithoutPublishing(t *testing.T) {
	lookup := bookingWithStatus(patient.BookingStatus(constants.BookingStatusExpired))
	refunds := &refundRecorder{}
	store := newRecordingEventStore()
	body, sig := completedCheckoutEvent(t, "42")

	w := postWebhookTo(webhookRouterWith(lookup, store, refunds), body, sig)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "refunded")
	require.Len(t, refunds.calls, 1)
	assert.Equal(t, refundTestIntentID, stripe.StringValue(refunds.calls[0].PaymentIntent))
	assert.Equal(t, "refund-"+refundTestEventID, stripe.StringValue(refunds.calls[0].IdempotencyKey))
	assert.Contains(t, store.processed, refundTestEventID)
}

func TestCompletedPaymentForBookingNoLongerPendingIsRefunded(t *testing.T) {
	cases := map[string]struct {
		status         patient.BookingStatus
		bookedIntentID string
	}{
		"cancelled":                      {patient.BookingStatus(constants.BookingStatusCancelled), ""},
		"waiting on a different payment": {patient.BookingStatus(constants.BookingStatusWaiting), "pi_other"},
		"completed":                      {patient.BookingStatusCompleted, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			refunds := &refundRecorder{}
			lookup := bookingWithStatus(tc.status)
			lookup.rows[checkoutQueueID].PaymentIntentId = tc.bookedIntentID
			body, sig := completedCheckoutEvent(t, "42")

			w := postWebhookTo(webhookRouterWith(lookup, newRecordingEventStore(), refunds), body, sig)

			assert.Equal(t, http.StatusOK, w.Code)
			assert.Len(t, refunds.calls, 1)
		})
	}
}

func TestRedeliveredEventForAlreadyConfirmedPaymentIsNotRefunded(t *testing.T) {
	statuses := map[string]patient.BookingStatus{
		"waiting":   patient.BookingStatus(constants.BookingStatusWaiting),
		"completed": patient.BookingStatusCompleted,
	}
	for name, status := range statuses {
		t.Run(name, func(t *testing.T) {
			refunds := &refundRecorder{}
			store := newRecordingEventStore()
			lookup := bookingWithStatus(status)
			lookup.rows[checkoutQueueID].PaymentIntentId = refundTestIntentID
			body, sig := completedCheckoutEvent(t, "42")

			w := postWebhookTo(webhookRouterWith(lookup, store, refunds), body, sig)

			assert.Empty(t, refunds.calls)
			assert.Equal(t, http.StatusInternalServerError, w.Code)
			assert.Contains(t, w.Body.String(), "Failed to publish booking update")
			assert.Empty(t, store.processed)
		})
	}
}

func TestEventWithoutPaymentIntentNeverCountsAsAlreadyConfirmed(t *testing.T) {
	refunds := &refundRecorder{}
	lookup := bookingWithStatus(patient.BookingStatus(constants.BookingStatusWaiting))
	body, sig := signedStripeEvent(t, string(stripe.EventTypeCheckoutSessionCompleted), map[string]any{
		"id": refundTestSessionID, "object": "checkout.session", "metadata": checkoutSessionMetadata("42"),
	})

	w := postWebhookTo(webhookRouterWith(lookup, newRecordingEventStore(), refunds), body, sig)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Len(t, refunds.calls, 1)
}

func TestCompletedPaymentForMissingBookingIsRefunded(t *testing.T) {
	refunds := &refundRecorder{}
	lookup := &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{}}
	body, sig := completedCheckoutEvent(t, "42")

	w := postWebhookTo(webhookRouterWith(lookup, newRecordingEventStore(), refunds), body, sig)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Len(t, refunds.calls, 1)
}

func TestCompletedPaymentForPendingBookingIsPublishedNotRefunded(t *testing.T) {
	refunds := &refundRecorder{}
	store := newRecordingEventStore()
	body, sig := completedCheckoutEvent(t, "42")

	w := postWebhookTo(webhookRouterWith(pendingCheckoutBooking(), store, refunds), body, sig)

	assert.Empty(t, refunds.calls)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Failed to publish booking update")
	assert.Empty(t, store.processed)
}

func TestCompletedPaymentRefundFailureReturnsRetryableErrorWithoutMarkingProcessed(t *testing.T) {
	lookup := bookingWithStatus(patient.BookingStatus(constants.BookingStatusExpired))
	refunds := &refundRecorder{err: errors.New("stripe unavailable")}
	store := newRecordingEventStore()
	body, sig := completedCheckoutEvent(t, "42")

	w := postWebhookTo(webhookRouterWith(lookup, store, refunds), body, sig)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Failed to process payment")
	assert.Len(t, refunds.calls, 1)
	assert.Empty(t, store.processed)
}

func TestCompletedPaymentLookupFailureReturnsRetryableErrorWithoutRefund(t *testing.T) {
	lookup := &fakeBookingQueueLookup{err: errors.New("database unavailable")}
	refunds := &refundRecorder{}
	store := newRecordingEventStore()
	body, sig := completedCheckoutEvent(t, "42")

	w := postWebhookTo(webhookRouterWith(lookup, store, refunds), body, sig)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Empty(t, refunds.calls)
	assert.Empty(t, store.processed)
}
