package main

import (
	"backend/internal/domain/patient"
	"backend/pkg/constants"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v82"
)

type bookingStateRecorder struct {
	lookup *fakeBookingQueueLookup
	err    error
	calls  []int
}

func (r *bookingStateRecorder) MarkRefunded(_ context.Context, queueID int) error {
	r.calls = append(r.calls, queueID)
	if r.err != nil {
		return r.err
	}
	bq := r.lookup.rows[queueID]
	if bq.PaymentStatus != patient.PaymentStatus(constants.PaymentStatusPaid) {
		return errBookingNotRefundable
	}
	bq.PaymentStatus = patient.PaymentStatus(constants.PaymentStatusRefunded)
	bq.BookingStatus = patient.BookingStatus(constants.BookingStatusCancelled)
	return nil
}

func paidBooking() *fakeBookingQueueLookup {
	bq := pendingBookingFor(checkoutOwnerID)
	bq.BookingStatus = patient.BookingStatus(constants.BookingStatusWaiting)
	bq.PaymentStatus = patient.PaymentStatus(constants.PaymentStatusPaid)
	bq.PaymentIntentId = "pi_booked_42"
	return &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{checkoutQueueID: bq}}
}

func postAdminRefund(t *testing.T, lookup *fakeBookingQueueLookup, issuer *refundRecorder, state *bookingStateRecorder, body string) *httptest.ResponseRecorder {
	t.Helper()
	t.Setenv("SECRET_KEY", paymentTestSecret)
	withStripeKey(t, "sk_test_placeholder")
	h := newRouter(paymentHandlers{
		webhookSecret: webhookTestSecret,
		bookingLookup: lookup,
		refundPayment: issuer.refund,
		refunds:       state,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/refund", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+paymentToken(t, "admin-1", "admin"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestAdminRefundRefundsBookedIntentAndCancelsBooking(t *testing.T) {
	lookup := paidBooking()
	issuer := &refundRecorder{}
	state := &bookingStateRecorder{lookup: lookup}

	w := postAdminRefund(t, lookup, issuer, state, `{"queue_id":42,"payment_intent_id":"pi_attacker_chosen"}`)

	require.Equal(t, http.StatusOK, w.Code)
	require.Len(t, issuer.calls, 1)
	assert.Equal(t, "pi_booked_42", stripe.StringValue(issuer.calls[0].PaymentIntent), "the intent comes from the booking row, never the body")
	assert.Equal(t, "refund-admin-42", stripe.StringValue(issuer.calls[0].IdempotencyKey))
	assert.Equal(t, string(stripe.RefundReasonRequestedByCustomer), stripe.StringValue(issuer.calls[0].Reason))
	bq := lookup.rows[checkoutQueueID]
	assert.Equal(t, constants.PaymentStatusRefunded, string(bq.PaymentStatus))
	assert.Equal(t, constants.BookingStatusCancelled, string(bq.BookingStatus))
}

func TestAdminRefundSecondCallDoesNotRefundTwice(t *testing.T) {
	lookup := paidBooking()
	issuer := &refundRecorder{}
	state := &bookingStateRecorder{lookup: lookup}

	first := postAdminRefund(t, lookup, issuer, state, `{"queue_id":42}`)
	second := postAdminRefund(t, lookup, issuer, state, `{"queue_id":42}`)

	require.Equal(t, http.StatusOK, first.Code)
	assert.Equal(t, http.StatusConflict, second.Code)
	assert.Len(t, issuer.calls, 1)
}

func TestAdminRefundRejectsBookingsThatWereNeverPaid(t *testing.T) {
	cases := map[string]func(*patient.BookingQueue){
		"waiting for payment": func(bq *patient.BookingQueue) {
			bq.PaymentStatus = patient.PaymentStatus(constants.PaymentStatusPending)
		},
		"already refunded": func(bq *patient.BookingQueue) {
			bq.PaymentStatus = patient.PaymentStatus(constants.PaymentStatusRefunded)
		},
		"paid but no intent recorded": func(bq *patient.BookingQueue) { bq.PaymentIntentId = "" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			lookup := paidBooking()
			mutate(lookup.rows[checkoutQueueID])
			issuer := &refundRecorder{}
			state := &bookingStateRecorder{lookup: lookup}

			w := postAdminRefund(t, lookup, issuer, state, `{"queue_id":42}`)

			assert.Equal(t, http.StatusConflict, w.Code)
			assert.Empty(t, issuer.calls)
			assert.Empty(t, state.calls)
		})
	}
}

func TestAdminRefundValidatesInput(t *testing.T) {
	cases := map[string]struct {
		body string
		want int
	}{
		"missing queue id":      {`{}`, http.StatusBadRequest},
		"negative queue id":     {`{"queue_id":-1}`, http.StatusBadRequest},
		"free-text reason":      {`{"queue_id":42,"reason":"because"}`, http.StatusBadRequest},
		"unknown booking":       {`{"queue_id":999}`, http.StatusNotFound},
		"valid fraud reason":    {`{"queue_id":42,"reason":"fraudulent"}`, http.StatusOK},
		"malformed json":        {`{"queue_id":`, http.StatusBadRequest},
		"queue id as a string":  {`{"queue_id":"42"}`, http.StatusBadRequest},
		"requested by customer": {`{"queue_id":42,"reason":"requested_by_customer"}`, http.StatusOK},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			lookup := paidBooking()
			w := postAdminRefund(t, lookup, &refundRecorder{}, &bookingStateRecorder{lookup: lookup}, tc.body)
			assert.Equal(t, tc.want, w.Code)
		})
	}
}

func TestAdminRefundStripeFailureLeavesBookingUntouched(t *testing.T) {
	lookup := paidBooking()
	issuer := &refundRecorder{err: errors.New("stripe unavailable")}
	state := &bookingStateRecorder{lookup: lookup}

	w := postAdminRefund(t, lookup, issuer, state, `{"queue_id":42}`)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Empty(t, state.calls)
	assert.Equal(t, constants.PaymentStatusPaid, string(lookup.rows[checkoutQueueID].PaymentStatus))
}

func TestAdminRefundStateUpdateFailureCanBeRetriedWithSameIdempotencyKey(t *testing.T) {
	lookup := paidBooking()
	issuer := &refundRecorder{}
	state := &bookingStateRecorder{lookup: lookup, err: errors.New("db down")}

	first := postAdminRefund(t, lookup, issuer, state, `{"queue_id":42}`)
	state.err = nil
	second := postAdminRefund(t, lookup, issuer, state, `{"queue_id":42}`)

	assert.Equal(t, http.StatusInternalServerError, first.Code)
	require.Equal(t, http.StatusOK, second.Code)
	require.Len(t, issuer.calls, 2)
	assert.Equal(t, stripe.StringValue(issuer.calls[0].IdempotencyKey), stripe.StringValue(issuer.calls[1].IdempotencyKey))
	assert.Equal(t, constants.PaymentStatusRefunded, string(lookup.rows[checkoutQueueID].PaymentStatus))
}

func TestAdminRefundLookupFailureIsServerError(t *testing.T) {
	lookup := &fakeBookingQueueLookup{err: errors.New("connection refused")}
	issuer := &refundRecorder{}

	w := postAdminRefund(t, lookup, issuer, &bookingStateRecorder{lookup: lookup}, `{"queue_id":42}`)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Empty(t, issuer.calls)
}
