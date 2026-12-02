package main

import (
	"backend/pkg/idempotency"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"
)

const webhookEventPatientID = "3f2b8c1e-5d4a-4b6e-9a7f-1c2d3e4f5a6b"
const stripeWebhookAPIVersion = "2025-06-30.basil"

func webhookEventRouter() http.Handler {
	return webhookRouterWith(pendingCheckoutBooking(), idempotency.NewEventStore(nil), &refundRecorder{})
}

func checkoutSessionMetadata(queueID string) map[string]string {
	return map[string]string{
		"patient_id":           webhookEventPatientID,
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

func signedStripeEvent(t *testing.T, eventType string, session map[string]any) (string, string) {
	t.Helper()
	return signedStripeEventCreatedAt(t, eventType, time.Now(), session)
}

func signedStripeEventCreatedAt(t *testing.T, eventType string, created time.Time, session map[string]any) (string, string) {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"id":          "evt_test_" + eventType,
		"object":      "event",
		"api_version": stripeWebhookAPIVersion,
		"created":     created.Unix(),
		"type":        eventType,
		"data":        map[string]any{"object": session},
	})
	require.NoError(t, err)
	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
		Payload:   body,
		Secret:    webhookTestSecret,
		Timestamp: time.Now(),
	})
	return string(body), signed.Header
}

func postWebhook(t *testing.T, body, signature string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/payment/webhook", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Stripe-Signature", signature)
	w := httptest.NewRecorder()
	webhookEventRouter().ServeHTTP(w, req)
	return w
}

func TestWebhookCompletedWithoutRabbitMQReturnsRetryable500(t *testing.T) {
	body, sig := signedStripeEvent(t, string(stripe.EventTypeCheckoutSessionCompleted), map[string]any{
		"id": "cs_1", "object": "checkout.session", "metadata": checkoutSessionMetadata("42"), "payment_intent": "pi_42",
	})

	w := postWebhook(t, body, sig)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.NotContains(t, w.Body.String(), "received")
}

func TestWebhookExpiredWithoutRabbitMQReturnsRetryable500(t *testing.T) {
	body, sig := signedStripeEvent(t, string(stripe.EventTypeCheckoutSessionExpired), map[string]any{
		"id": "cs_2", "object": "checkout.session", "metadata": checkoutSessionMetadata("42"),
	})

	w := postWebhook(t, body, sig)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestWebhookCompletedWithoutBookingQueueIDIsRejectedBeforePublish(t *testing.T) {
	body, sig := signedStripeEvent(t, string(stripe.EventTypeCheckoutSessionCompleted), map[string]any{
		"id": "cs_3", "object": "checkout.session", "metadata": checkoutSessionMetadata(""),
	})

	w := postWebhook(t, body, sig)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookCompletedWithUnparseableDateIsRejected(t *testing.T) {
	metadata := checkoutSessionMetadata("42")
	metadata["appointment_date"] = "someday"
	body, sig := signedStripeEvent(t, string(stripe.EventTypeCheckoutSessionCompleted), map[string]any{
		"id": "cs_4", "object": "checkout.session", "metadata": metadata,
	})

	w := postWebhook(t, body, sig)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookIgnoresUnhandledEventTypes(t *testing.T) {
	body, sig := signedStripeEvent(t, "payment_intent.created", map[string]any{
		"id": "pi_5", "object": "payment_intent",
	})

	w := postWebhook(t, body, sig)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestCheckoutRejectsMissingBookingQueueID(t *testing.T) {
	t.Setenv("SECRET_KEY", paymentTestSecret)
	token := paymentToken(t, webhookEventPatientID, "patient")
	withStripeKey(t, "sk_test_placeholder")

	w := postJSON(t, "/api/v1/payments/checkout", token, `{"service_id":"7c9e6679-7425-40de-944b-e07fc1f90ae7"}`, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "booking_queue_id is required")
}

func TestCheckoutRejectsNegativeBookingQueueID(t *testing.T) {
	t.Setenv("SECRET_KEY", paymentTestSecret)
	token := paymentToken(t, webhookEventPatientID, "patient")
	withStripeKey(t, "sk_test_placeholder")

	w := postJSON(t, "/api/v1/payments/checkout", token, `{"booking_queue_id":-1,"service_id":"7c9e6679-7425-40de-944b-e07fc1f90ae7"}`, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCheckoutRequiresAuthenticationBeforeBookingCheck(t *testing.T) {
	w := postJSON(t, "/api/v1/payments/checkout", "", `{"booking_queue_id":42}`, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestPublishBookingMessageFailsWithoutRabbitMQ(t *testing.T) {
	h := paymentHandlers{}
	err := h.publishBookingMessage(context.Background(), nil)
	assert.ErrorIs(t, err, errRabbitMQUnavailable)
}
