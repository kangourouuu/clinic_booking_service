package paymenthandler

import (
	dtoqueue "backend/internal/domain/dto/queue"
	paymentusecase "backend/internal/usecase/payment_usecase"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v82/webhook"
)

const (
	configuredWebhookSecret = "whsec_configured_for_test"
	formerPublicConstant    = "your-webhook-secret-key"
)

type publishRecorder struct {
	published []*dtoqueue.BookingQueuePublish
}

func (p *publishRecorder) PublishBooking(_ context.Context, data *dtoqueue.BookingQueuePublish) error {
	p.published = append(p.published, data)
	return nil
}

func (p *publishRecorder) StartBookingConsumer(context.Context) error { return nil }
func (p *publishRecorder) SetupInfrastructure(context.Context) error  { return nil }

func completedCheckoutPayload(t *testing.T) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"id":          "evt_monolith_completed",
		"object":      "event",
		"api_version": "2025-06-30.basil",
		"created":     time.Now().Unix(),
		"type":        "checkout.session.completed",
		"data": map[string]any{"object": map[string]any{
			"id":             "cs_monolith",
			"object":         "checkout.session",
			"payment_intent": "pi_monolith",
			"metadata": map[string]string{
				"patient_id":       "5b1d3f0e-7c1a-4c53-9a34-7f9f1f6a2b10",
				"service_id":       "7c9e6679-7425-40de-944b-e07fc1f90ae7",
				"service_cost":     "150000.00",
				"appointment_date": "2026-12-05T09:00:00+07:00",
				"booking_queue_id": "42",
			},
		}},
	})
	require.NoError(t, err)
	return body
}

func postSigned(handler PaymentHandler, payload []byte, signingSecret string) *httptest.ResponseRecorder {
	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
		Payload:   payload,
		Secret:    signingSecret,
		Timestamp: time.Now(),
	})
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/payment/webhook", handler.HandleWebHook)
	req := httptest.NewRequest(http.MethodPost, "/api/payment/webhook", strings.NewReader(string(payload)))
	req.Header.Set("Stripe-Signature", signed.Header)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func handlerWithSecret(secret string, queue *publishRecorder) PaymentHandler {
	return PaymentHandler{
		rbmqUsecase:    queue,
		paymentUsecase: paymentusecase.NewPaymentMethods(),
		webhookSecret:  secret,
	}
}

func TestWebhookWithoutConfiguredSecretIsRejectedEvenWhenSignedWithEmptySecret(t *testing.T) {
	queue := &publishRecorder{}

	w := postSigned(handlerWithSecret("", queue), completedCheckoutPayload(t), "")

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Empty(t, queue.published)
}

func TestNewPaymentHandlerReadsSecretFromEnvironment(t *testing.T) {
	t.Setenv("STRIPE_WEBHOOK_SECRET", "")
	unset := NewPaymentHandler(&publishRecorder{}, paymentusecase.NewPaymentMethods())
	assert.Equal(t, http.StatusInternalServerError, postSigned(unset, completedCheckoutPayload(t), formerPublicConstant).Code)

	t.Setenv("STRIPE_WEBHOOK_SECRET", configuredWebhookSecret)
	queue := &publishRecorder{}
	configured := NewPaymentHandler(queue, paymentusecase.NewPaymentMethods())
	assert.Equal(t, http.StatusOK, postSigned(configured, completedCheckoutPayload(t), configuredWebhookSecret).Code)
	assert.Len(t, queue.published, 1)
}

func TestWebhookSignedWithFormerPublicConstantIsRejected(t *testing.T) {
	queue := &publishRecorder{}

	w := postSigned(handlerWithSecret(configuredWebhookSecret, queue), completedCheckoutPayload(t), formerPublicConstant)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Empty(t, queue.published)
}

func TestWebhookWithValidSignatureIsAcceptedAndPublished(t *testing.T) {
	queue := &publishRecorder{}

	w := postSigned(handlerWithSecret(configuredWebhookSecret, queue), completedCheckoutPayload(t), configuredWebhookSecret)

	assert.Equal(t, http.StatusOK, w.Code)
	require.Len(t, queue.published, 1)
	assert.Equal(t, 42, queue.published[0].QueueId)
	assert.Equal(t, "pi_monolith", queue.published[0].PaymentIntentId)
}
