package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"
)

const paymentTestSecret = "payment-test-secret"
const webhookTestSecret = "whsec_test_correct"

func init() {
	gin.SetMode(gin.TestMode)
}

func paymentRouter() http.Handler {
	return newRouter(paymentHandlers{webhookSecret: webhookTestSecret})
}

func paymentToken(t *testing.T, sub, role string) string {
	t.Helper()
	claims := jwt.MapClaims{"sub": sub, "role": role, "exp": float64(time.Now().Add(time.Hour).Unix())}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(paymentTestSecret))
	assert.NoError(t, err)
	return signed
}

func postJSON(t *testing.T, path, bearer, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	paymentRouter().ServeHTTP(w, req)
	return w
}

func withStripeKey(t *testing.T, key string) {
	t.Helper()
	previous := stripe.Key
	stripe.Key = key
	t.Cleanup(func() { stripe.Key = previous })
}

func TestRefundRejectsUnauthenticated(t *testing.T) {
	t.Setenv("SECRET_KEY", paymentTestSecret)
	w := postJSON(t, "/api/v1/payments/refund", "", `{"payment_intent_id":"pi_1"}`, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRefundRejectsPatientRole(t *testing.T) {
	t.Setenv("SECRET_KEY", paymentTestSecret)
	w := postJSON(t, "/api/v1/payments/refund", paymentToken(t, "patient-1", "patient"), `{"payment_intent_id":"pi_1"}`, nil)
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRefundAdminPassesRoleGateButNeedsStripeKey(t *testing.T) {
	t.Setenv("SECRET_KEY", paymentTestSecret)
	withStripeKey(t, "")
	w := postJSON(t, "/api/v1/payments/refund", paymentToken(t, "admin-1", "admin"), `{"payment_intent_id":"pi_1"}`, nil)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

func TestWebhookRejectsUnsignedPayload(t *testing.T) {
	body := `{"id":"evt_1","type":"checkout.session.completed","data":{"object":{}}}`
	w := postJSON(t, "/api/v1/payments/webhook", "", body, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookRejectsSignatureFromWrongSecret(t *testing.T) {
	body := []byte(`{"id":"evt_2","type":"checkout.session.completed","data":{"object":{}}}`)
	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
		Payload:   body,
		Secret:    "whsec_attacker",
		Timestamp: time.Now(),
	})
	w := postJSON(t, "/api/payment/webhook", "", string(body), map[string]string{
		"Stripe-Signature": signed.Header,
	})
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookRejectsStaleSignature(t *testing.T) {
	body := []byte(`{"id":"evt_3","type":"checkout.session.completed","data":{"object":{}}}`)
	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
		Payload:   body,
		Secret:    webhookTestSecret,
		Timestamp: time.Now().Add(-2 * time.Hour),
	})
	w := postJSON(t, "/api/v1/payments/webhook", "", string(body), map[string]string{
		"Stripe-Signature": signed.Header,
	})
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCheckoutRejectsUnauthenticated(t *testing.T) {
	t.Setenv("SECRET_KEY", paymentTestSecret)
	withStripeKey(t, "sk_test_placeholder")
	w := postJSON(t, "/api/v1/payments/checkout", "", `{"service_id":"x"}`, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCheckoutRejectsMalformedServiceID(t *testing.T) {
	t.Setenv("SECRET_KEY", paymentTestSecret)
	withStripeKey(t, "sk_test_placeholder")
	w := postJSON(t, "/api/v1/payments/checkout", paymentToken(t, "patient-1", "patient"), `{"service_id":"not-a-uuid","cost":1}`, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCheckoutRejectsMalformedBody(t *testing.T) {
	t.Setenv("SECRET_KEY", paymentTestSecret)
	withStripeKey(t, "sk_test_placeholder")
	w := postJSON(t, "/api/v1/payments/checkout", paymentToken(t, "patient-1", "patient"), `{"service_id":`, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
