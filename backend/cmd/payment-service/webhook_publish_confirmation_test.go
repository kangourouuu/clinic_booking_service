package main

import (
	dtoqueue "backend/internal/domain/dto/queue"
	"backend/internal/infrastructure/rabbitmq"
	"context"
	"errors"
	"net/http"
	"testing"

	paymentusecase "backend/internal/usecase/payment_usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v82"
)

type scriptedBookingPublisher struct {
	results     []error
	store       *recordingEventStore
	calls       int
	queueIDs    []int
	processedAt []int
}

func (p *scriptedBookingPublisher) publish(_ context.Context, message *dtoqueue.BookingQueuePublish) error {
	p.queueIDs = append(p.queueIDs, message.QueueId)
	p.processedAt = append(p.processedAt, len(p.store.processed))
	result := p.results[p.calls]
	p.calls++
	return result
}

func confirmationRouter(store *recordingEventStore, publisher *scriptedBookingPublisher) http.Handler {
	publisher.store = store
	return newRouter(paymentHandlers{
		webhookSecret:    webhookTestSecret,
		eventStore:       store,
		paymentUsecase:   paymentusecase.NewPaymentMethods(),
		bookingLookup:    pendingCheckoutBooking(),
		refundPayment:    (&refundRecorder{}).refund,
		bookingPublisher: publisher.publish,
	})
}

func TestWebhookPublishFailuresReturn500AndLeaveEventUnprocessed(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"broker nack", rabbitmq.ErrPublishNacked},
		{"confirm timeout", rabbitmq.ErrPublishConfirmTimeout},
		{"unroutable return", rabbitmq.ErrPublishReturned},
		{"channel closed", rabbitmq.ErrPublishChannelClosed},
		{"unclassified broker error", errors.New("connection reset")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newRecordingEventStore()
			publisher := &scriptedBookingPublisher{results: []error{tc.err}}
			body, sig := completedCheckoutEvent(t, "42")

			w := postWebhookTo(confirmationRouter(store, publisher), body, sig)

			assert.Equal(t, http.StatusInternalServerError, w.Code)
			assert.Contains(t, w.Body.String(), "Failed to publish booking update")
			assert.Empty(t, store.processed)
			assert.Equal(t, 1, publisher.calls)
		})
	}
}

func TestWebhookConfirmedPublishMarksEventProcessedAfterPublishing(t *testing.T) {
	store := newRecordingEventStore()
	publisher := &scriptedBookingPublisher{results: []error{nil}}
	body, sig := completedCheckoutEvent(t, "42")

	w := postWebhookTo(confirmationRouter(store, publisher), body, sig)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, []int{42}, publisher.queueIDs)
	assert.Equal(t, []int{0}, publisher.processedAt)
	assert.Equal(t, string(stripe.EventTypeCheckoutSessionCompleted), store.processed[refundTestEventID])
}

func TestWebhookRetryAfterNackPublishesAgainAndThenProcesses(t *testing.T) {
	store := newRecordingEventStore()
	publisher := &scriptedBookingPublisher{results: []error{rabbitmq.ErrPublishNacked, nil}}
	router := confirmationRouter(store, publisher)
	body, sig := completedCheckoutEvent(t, "42")

	first := postWebhookTo(router, body, sig)
	require.Equal(t, http.StatusInternalServerError, first.Code)
	require.Empty(t, store.processed)

	second := postWebhookTo(router, body, sig)
	assert.Equal(t, http.StatusOK, second.Code)
	assert.Equal(t, 2, publisher.calls)
	assert.Contains(t, store.processed, refundTestEventID)
}

func TestWebhookProcessedEventIsNotPublishedAgain(t *testing.T) {
	store := newRecordingEventStore()
	publisher := &scriptedBookingPublisher{results: []error{nil, nil}}
	router := confirmationRouter(store, publisher)
	body, sig := completedCheckoutEvent(t, "42")

	require.Equal(t, http.StatusOK, postWebhookTo(router, body, sig).Code)
	again := postWebhookTo(router, body, sig)

	assert.Equal(t, http.StatusOK, again.Code)
	assert.Contains(t, again.Body.String(), "already_processed")
	assert.Equal(t, 1, publisher.calls)
}

func TestWebhookExpiredSessionNackReturns500AndLeavesEventUnprocessed(t *testing.T) {
	store := newRecordingEventStore()
	publisher := &scriptedBookingPublisher{results: []error{rabbitmq.ErrPublishConfirmTimeout}}
	body, sig := signedStripeEvent(t, string(stripe.EventTypeCheckoutSessionExpired), map[string]any{
		"id": "cs_expired", "object": "checkout.session", "metadata": checkoutSessionMetadata("42"),
	})

	w := postWebhookTo(confirmationRouter(store, publisher), body, sig)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Empty(t, store.processed)
}
