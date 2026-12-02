package main

import (
	"backend/internal/domain/examination/service"
	"backend/internal/domain/patient"
	persistence "backend/internal/infrastructure/persistence/service_repository"
	"backend/pkg/constants"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v82"
)

type fakeServiceRepo struct {
	persistence.ServiceRepository
	service *service.Services
}

func (f fakeServiceRepo) GetServiceByServiceId(context.Context, uuid.UUID) (*service.Services, error) {
	return f.service, nil
}

type recordingSessions struct {
	params []*stripe.CheckoutSessionParams
	err    error
}

func (r *recordingSessions) create(params *stripe.CheckoutSessionParams) (*stripe.CheckoutSession, error) {
	r.params = append(r.params, params)
	if r.err != nil {
		return nil, r.err
	}
	return &stripe.CheckoutSession{ID: "cs_test", URL: "https://checkout.test/cs_test"}, nil
}

func checkoutServiceFixture() *service.Services {
	return &service.Services{ServiceName: "Kham tong quat", ServiceCode: "GEN", Cost: 150000}
}

func checkoutRequestBody(extraFields string) string {
	return fmt.Sprintf(`{"booking_queue_id":%d,"service_id":"%s"%s}`, checkoutQueueID, checkoutServiceID, extraFields)
}

func openPendingBooking() *fakeBookingQueueLookup {
	return &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{checkoutQueueID: pendingBookingFor(checkoutOwnerID)}}
}

func postCheckoutSession(t *testing.T, lookup *fakeBookingQueueLookup, sessions *recordingSessions, body string) *httptest.ResponseRecorder {
	t.Helper()
	t.Setenv("SECRET_KEY", paymentTestSecret)
	withStripeKey(t, "sk_test_placeholder")
	h := newRouter(paymentHandlers{
		webhookSecret: webhookTestSecret,
		bookingLookup: lookup,
		deadlines:     lookup,
		serviceRepo:   fakeServiceRepo{service: checkoutServiceFixture()},
		createSession: sessions.create,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/checkout", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+paymentToken(t, checkoutOwnerID, "patient"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestCheckoutFirstCallClaimsDeadlineAndUsesItAsSessionExpiry(t *testing.T) {
	lookup := openPendingBooking()
	sessions := &recordingSessions{}

	w := postCheckoutSession(t, lookup, sessions, checkoutRequestBody(""))

	require.Equal(t, http.StatusOK, w.Code)
	require.Len(t, sessions.params, 1)
	stored := lookup.rows[checkoutQueueID].PaymentDeadline
	require.NotNil(t, stored)
	assert.Equal(t, stored.Unix(), stripe.Int64Value(sessions.params[0].ExpiresAt))
	assert.GreaterOrEqual(t, stripe.Int64Value(sessions.params[0].ExpiresAt)-time.Now().Unix(), int64(30*60), "Stripe rejects expires_at less than 30 minutes after creation")
}

func TestCheckoutRetryWithinWindowReusesDeadlineWithIdenticalParams(t *testing.T) {
	lookup := openPendingBooking()
	sessions := &recordingSessions{}
	body := checkoutRequestBody("")

	first := postCheckoutSession(t, lookup, sessions, body)
	claimed := lookup.rows[checkoutQueueID].PaymentDeadline
	second := postCheckoutSession(t, lookup, sessions, body)

	require.Equal(t, http.StatusOK, first.Code)
	require.Equal(t, http.StatusOK, second.Code)
	require.Len(t, sessions.params, 2)
	assert.Equal(t, stripe.Int64Value(sessions.params[0].ExpiresAt), stripe.Int64Value(sessions.params[1].ExpiresAt))
	assert.Equal(t, stripe.StringValue(sessions.params[0].IdempotencyKey), stripe.StringValue(sessions.params[1].IdempotencyKey))
	assert.Equal(t, claimed, lookup.rows[checkoutQueueID].PaymentDeadline)
}

func TestCheckoutAfterDeadlineIsConflictAndCreatesNoSession(t *testing.T) {
	lookup := openPendingBooking()
	passed := time.Now().Add(-time.Minute)
	lookup.rows[checkoutQueueID].PaymentDeadline = &passed
	sessions := &recordingSessions{}

	w := postCheckoutSession(t, lookup, sessions, checkoutRequestBody(""))

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "Reopen the booking")
	assert.Empty(t, sessions.params)
}

func TestCheckoutIgnoresClientIdempotencyKey(t *testing.T) {
	lookup := openPendingBooking()
	sessions := &recordingSessions{}

	w := postCheckoutSession(t, lookup, sessions, checkoutRequestBody(`,"idempotency_key":"client-chosen"`))

	require.Equal(t, http.StatusOK, w.Code)
	require.Len(t, sessions.params, 1)
	deadline := lookup.rows[checkoutQueueID].PaymentDeadline
	require.NotNil(t, deadline)
	key := stripe.StringValue(sessions.params[0].IdempotencyKey)
	assert.Equal(t, checkoutIdempotencyKey(checkoutQueueID, *deadline), key)
	assert.NotEqual(t, "client-chosen", key)
}

func TestCheckoutIdempotencyKeyIsDerivedFromQueueAndDeadline(t *testing.T) {
	assert.Equal(t, "checkout:42:1900000000", checkoutIdempotencyKey(42, time.Unix(1_900_000_000, 0)))
}

func TestCheckoutPaymentWindowKeepsMarginAboveStripeMinimum(t *testing.T) {
	assert.GreaterOrEqual(t, checkoutPaymentWindow, 31*time.Minute)
}

func TestReusablePaymentDeadlineReturnsStoredDeadlineInsideWindow(t *testing.T) {
	deadline := time.Now().Add(time.Minute)
	bq := pendingBookingFor(checkoutOwnerID)
	bq.PaymentDeadline = &deadline

	got, err := reusablePaymentDeadline(bq, time.Now())

	require.NoError(t, err)
	assert.Equal(t, deadline, got)
}

func TestReusablePaymentDeadlineRejectsMissingOrPassedDeadline(t *testing.T) {
	now := time.Now()
	passed := now.Add(-time.Second)
	atNow := now
	cases := map[string]*time.Time{
		"no deadline": nil,
		"passed":      &passed,
		"exactly now": &atNow,
	}
	for name, deadline := range cases {
		t.Run(name, func(t *testing.T) {
			bq := pendingBookingFor(checkoutOwnerID)
			bq.PaymentDeadline = deadline

			_, err := reusablePaymentDeadline(bq, now)

			assert.ErrorIs(t, err, errPaymentWindowClosed)
		})
	}
}

func TestReusablePaymentDeadlineRejectsBookingThatIsNoLongerPending(t *testing.T) {
	deadline := time.Now().Add(time.Minute)
	bq := pendingBookingFor(checkoutOwnerID)
	bq.BookingStatus = patient.BookingStatus(constants.BookingStatusWaiting)
	bq.PaymentDeadline = &deadline

	_, err := reusablePaymentDeadline(bq, time.Now())

	assert.ErrorIs(t, err, errBookingNotPending)
}
