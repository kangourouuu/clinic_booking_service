package paymentusecase

import (
	"backend/pkg/constants"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v82"
)

const testPatientID = "3f2b8c1e-5d4a-4b6e-9a7f-1c2d3e4f5a6b"

func checkoutMetadata(queueID string) map[string]string {
	return map[string]string{
		"patient_id":           testPatientID,
		"patient_name":         "Nguyen Van A",
		"patient_email":        "patient@example.test",
		"patient_phone_number": "0900000000",
		"service_id":           "7c9e6679-7425-40de-944b-e07fc1f90ae7",
		"service_name":         "Kham tong quat",
		"service_code":         "GEN",
		"service_cost":         "150000.00",
		"appointment_date":     "2026-12-05T09:00:00+07:00",
		"booking_queue_id":     queueID,
	}
}

func checkoutEvent(t *testing.T, eventType stripe.EventType, metadata map[string]string, paymentIntent string) stripe.Event {
	t.Helper()
	session := map[string]any{"id": "cs_test_1", "object": "checkout.session", "metadata": metadata}
	if paymentIntent != "" {
		session["payment_intent"] = paymentIntent
	}
	raw, err := json.Marshal(session)
	require.NoError(t, err)
	return stripe.Event{Type: eventType, Data: &stripe.EventData{Raw: raw}}
}

func TestWebhookBuildsPaidBookingForQueue(t *testing.T) {
	uc := NewPaymentMethods()
	event := checkoutEvent(t, stripe.EventTypeCheckoutSessionCompleted, checkoutMetadata("42"), "pi_test_42")

	msg, err := uc.WebhookCheckAndSolving(event)
	require.NoError(t, err)

	assert.Equal(t, 42, msg.QueueId)
	assert.Equal(t, testPatientID, msg.PatientId.String())
	assert.Equal(t, "paid", msg.PaymentStatus)
	assert.Equal(t, constants.BookingStatusWaiting, msg.BookingStatus)
	assert.Equal(t, "pi_test_42", msg.PaymentIntentId)
	assert.Equal(t, 150000.0, msg.Cost)

	want, err := time.Parse(time.RFC3339, "2026-12-05T09:00:00+07:00")
	require.NoError(t, err)
	assert.True(t, want.Equal(msg.AppointmentDate), "appointment %v", msg.AppointmentDate)
}

func TestWebhookPaidBookingWithoutPaymentIntentLeavesItEmpty(t *testing.T) {
	uc := NewPaymentMethods()
	msg, err := uc.WebhookCheckAndSolving(checkoutEvent(t, stripe.EventTypeCheckoutSessionCompleted, checkoutMetadata("42"), ""))
	require.NoError(t, err)
	assert.Empty(t, msg.PaymentIntentId)
}

func TestWebhookAcceptsLegacyDateFormatWithoutQueueID(t *testing.T) {
	uc := NewPaymentMethods()
	metadata := checkoutMetadata("")
	metadata["appointment_date"] = "05/12/2026"

	msg, err := uc.WebhookCheckAndSolving(checkoutEvent(t, stripe.EventTypeCheckoutSessionCompleted, metadata, ""))
	require.NoError(t, err)
	assert.Equal(t, 0, msg.QueueId)
	assert.Equal(t, 2026, msg.AppointmentDate.Year())
	assert.Equal(t, time.December, msg.AppointmentDate.Month())
	assert.Equal(t, 5, msg.AppointmentDate.Day())
}

func TestWebhookRejectsUnparseableAppointmentDate(t *testing.T) {
	uc := NewPaymentMethods()
	metadata := checkoutMetadata("42")
	metadata["appointment_date"] = "next tuesday"

	_, err := uc.WebhookCheckAndSolving(checkoutEvent(t, stripe.EventTypeCheckoutSessionCompleted, metadata, ""))
	assert.Error(t, err)
}

func TestWebhookRejectsMalformedBookingQueueID(t *testing.T) {
	uc := NewPaymentMethods()
	for _, raw := range []string{"abc", "0", "-3", "4.5"} {
		_, err := uc.WebhookCheckAndSolving(checkoutEvent(t, stripe.EventTypeCheckoutSessionCompleted, checkoutMetadata(raw), ""))
		assert.Error(t, err, "booking_queue_id %q must be rejected", raw)
	}
}

func TestWebhookRejectsMissingPatientID(t *testing.T) {
	uc := NewPaymentMethods()
	metadata := checkoutMetadata("42")
	metadata["patient_id"] = ""

	_, err := uc.WebhookCheckAndSolving(checkoutEvent(t, stripe.EventTypeCheckoutSessionCompleted, metadata, ""))
	assert.Error(t, err)
}

func TestExpiredCheckoutBookingMarksBookingExpiredWithoutPayment(t *testing.T) {
	uc := NewPaymentMethods()
	msg, err := uc.ExpiredCheckoutBooking(checkoutEvent(t, stripe.EventTypeCheckoutSessionExpired, checkoutMetadata("42"), ""))
	require.NoError(t, err)

	assert.Equal(t, 42, msg.QueueId)
	assert.Equal(t, constants.BookingStatusExpired, msg.BookingStatus)
	assert.Empty(t, msg.PaymentStatus)
	assert.Empty(t, msg.PaymentIntentId)
	assert.Equal(t, testPatientID, msg.PatientId.String())
}

func TestExpiredCheckoutBookingRejectsMissingPatientID(t *testing.T) {
	uc := NewPaymentMethods()
	metadata := checkoutMetadata("42")
	delete(metadata, "patient_id")

	_, err := uc.ExpiredCheckoutBooking(checkoutEvent(t, stripe.EventTypeCheckoutSessionExpired, metadata, ""))
	assert.Error(t, err)
}
