package main

import (
	"backend/internal/domain/patient"
	"backend/pkg/constants"
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	checkoutOwnerID    = "3f2b8c1e-5d4a-4b6e-9a7f-1c2d3e4f5a6b"
	checkoutOtherID    = "9a1d2e3f-4b5c-4d6e-8f70-112233445566"
	checkoutServiceID  = "7c9e6679-7425-40de-944b-e07fc1f90ae7"
	checkoutQueueID    = 42
	checkoutMissingQID = 999
)

type fakeBookingQueueLookup struct {
	rows map[int]*patient.BookingQueue
	err  error
}

func (f *fakeBookingQueueLookup) GetBookingQueue(_ context.Context, queueID int) (*patient.BookingQueue, error) {
	if f.err != nil {
		return nil, f.err
	}
	row, ok := f.rows[queueID]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return row, nil
}

func (f *fakeBookingQueueLookup) ClaimPaymentDeadline(_ context.Context, queueID int) (*time.Time, error) {
	if f.err != nil {
		return nil, f.err
	}
	bq, ok := f.rows[queueID]
	if !ok || bq.BookingStatus != constants.BookingStatusPendingPayment || bq.PaymentDeadline != nil {
		return nil, nil
	}
	deadline := time.Now().Add(checkoutPaymentWindow)
	bq.PaymentDeadline = &deadline
	return &deadline, nil
}

func (f *fakeBookingQueueLookup) ReleasePaymentDeadline(_ context.Context, queueID int, deadline time.Time) error {
	if f.err != nil {
		return f.err
	}
	if bq, ok := f.rows[queueID]; ok && bq.PaymentDeadline != nil && bq.PaymentDeadline.Equal(deadline) {
		bq.PaymentDeadline = nil
	}
	return nil
}

func pendingBookingFor(patientID string) *patient.BookingQueue {
	return &patient.BookingQueue{
		QueueId:            checkoutQueueID,
		PatientId:          uuid.MustParse(patientID),
		PatientName:        "Nguyen Van A",
		PatientEmail:       "a@example.com",
		PatientPhoneNumber: "0900000000",
		ServiceId:          checkoutServiceID,
		AppointmentDate:    time.Date(2027, 1, 15, 8, 30, 0, 0, time.UTC),
		BookingStatus:      patient.BookingStatus(constants.BookingStatusPendingPayment),
	}
}

func bookingWithStatus(status patient.BookingStatus) *fakeBookingQueueLookup {
	bq := pendingBookingFor(checkoutOwnerID)
	bq.BookingStatus = status
	return &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{checkoutQueueID: bq}}
}

func checkoutRouter(lookup *fakeBookingQueueLookup) http.Handler {
	return newRouter(paymentHandlers{webhookSecret: webhookTestSecret, bookingLookup: lookup, deadlines: lookup})
}

func postCheckout(t *testing.T, lookup *fakeBookingQueueLookup, sub, role string, queueID int) *httptest.ResponseRecorder {
	t.Helper()
	t.Setenv("SECRET_KEY", paymentTestSecret)
	withStripeKey(t, "sk_test_placeholder")
	body := `{"booking_queue_id":` + strconv.Itoa(queueID) + `,"service_id":"` + checkoutServiceID + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/checkout", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+paymentToken(t, sub, role))
	w := httptest.NewRecorder()
	checkoutRouter(lookup).ServeHTTP(w, req)
	return w
}

func TestCheckoutOwnerOfPendingBookingPassesGuard(t *testing.T) {
	lookup := &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{checkoutQueueID: pendingBookingFor(checkoutOwnerID)}}
	bq, err := verifyCheckoutBooking(context.Background(), lookup, checkoutOwnerID, checkoutQueueID, "")
	require.NoError(t, err)
	assert.Equal(t, checkoutServiceID, bq.ServiceId)
}

func TestCheckoutOtherPatientCannotPayForBooking(t *testing.T) {
	lookup := &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{checkoutQueueID: pendingBookingFor(checkoutOwnerID)}}
	w := postCheckout(t, lookup, checkoutOtherID, "patient", checkoutQueueID)
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestCheckoutUnknownBookingQueueIsNotFound(t *testing.T) {
	lookup := &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{}}
	w := postCheckout(t, lookup, checkoutOwnerID, "patient", checkoutMissingQID)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestCheckoutRejectsBookingAlreadyPastPendingPayment(t *testing.T) {
	cases := map[string]patient.BookingStatus{
		"already paid and waiting": patient.BookingStatus(constants.BookingStatusWaiting),
		"expired":                  patient.BookingStatus(constants.BookingStatusExpired),
		"cancelled":                patient.BookingStatus(constants.BookingStatusCancelled),
	}
	for name, status := range cases {
		t.Run(name, func(t *testing.T) {
			w := postCheckout(t, bookingWithStatus(status), checkoutOwnerID, "patient", checkoutQueueID)
			assert.Equal(t, http.StatusConflict, w.Code)
		})
	}
}

func TestCheckoutStaffRolesAreDenied(t *testing.T) {
	lookup := &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{checkoutQueueID: pendingBookingFor(checkoutOwnerID)}}
	for _, role := range []string{"doctor", "nurse", "admin"} {
		t.Run(role, func(t *testing.T) {
			w := postCheckout(t, lookup, checkoutOwnerID, role, checkoutQueueID)
			assert.Equal(t, http.StatusForbidden, w.Code)
		})
	}
}

func TestCheckoutNonUUIDSubCannotOwnAnyBooking(t *testing.T) {
	lookup := &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{checkoutQueueID: pendingBookingFor(checkoutOwnerID)}}
	w := postCheckout(t, lookup, "patient-1", "patient", checkoutQueueID)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCheckoutLookupFailureIsServerError(t *testing.T) {
	lookup := &fakeBookingQueueLookup{err: errors.New("connection refused")}
	w := postCheckout(t, lookup, checkoutOwnerID, "patient", checkoutQueueID)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestCheckoutGuardReturnsSentinelForWrongOwner(t *testing.T) {
	lookup := &fakeBookingQueueLookup{rows: map[int]*patient.BookingQueue{checkoutQueueID: pendingBookingFor(checkoutOwnerID)}}
	_, err := verifyCheckoutBooking(context.Background(), lookup, checkoutOtherID, checkoutQueueID, "")
	require.ErrorIs(t, err, errBookingNotOwned)
}
