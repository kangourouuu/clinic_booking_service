package main

import (
	dtoqueue "backend/internal/domain/dto/queue"
	"backend/internal/infrastructure/rabbitmq"
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"
)

const maxWebhookBodyBytes = int64(65536)

var errRabbitMQUnavailable = errors.New("rabbitmq is not connected")

func (h paymentHandlers) stripeWebhook(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxWebhookBodyBytes)
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error reading request body"})
		return
	}

	event, err := webhook.ConstructEvent(payload, c.GetHeader("Stripe-Signature"), h.webhookSecret)
	if err != nil {
		logrus.Warnf("Webhook signature verification failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid signature: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	if processed, err := h.eventStore.IsEventProcessed(ctx, event.ID); err == nil && processed {
		logrus.Infof("Webhook event %s already processed. Returning 200 OK (Idempotent)", event.ID)
		c.JSON(http.StatusOK, gin.H{"status": "already_processed"})
		return
	}

	message, err := h.bookingMessageForEvent(event)
	if err != nil {
		logrus.Errorf("Error parsing checkout session data for event %s: %v", event.ID, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error parsing session data"})
		return
	}
	if message == nil {
		c.JSON(http.StatusOK, gin.H{"received": true})
		return
	}
	if message.QueueId == 0 {
		logrus.Errorf("Webhook event %s carries no booking_queue_id; refusing to publish", event.ID)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Checkout session has no booking_queue_id"})
		return
	}

	if event.Type == stripe.EventTypeCheckoutSessionCompleted {
		refunded, err := h.refundUnlessPaidInWindow(ctx, event, message)
		if err != nil {
			logrus.Errorf("Webhook event %s: booking check or refund failed, Stripe will retry: %v", event.ID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process payment"})
			return
		}
		if refunded {
			logrus.Warnf("Webhook event %s: booking %d is not payable within its window, payment refunded", event.ID, message.QueueId)
			h.markWebhookProcessed(c, event, gin.H{"status": "refunded"})
			return
		}
	}

	if err := h.publishBookingMessage(ctx, message); err != nil {
		logrus.Errorf("Webhook event %s not published, Stripe will retry: %v", event.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to publish booking update"})
		return
	}

	logrus.Infof("Webhook event %s: booking %d published to RabbitMQ", event.ID, message.QueueId)
	h.markWebhookProcessed(c, event, gin.H{"received": true})
}

func (h paymentHandlers) markWebhookProcessed(c *gin.Context, event stripe.Event, body gin.H) {
	if err := h.eventStore.MarkEventProcessed(c.Request.Context(), event.ID, string(event.Type)); err != nil {
		logrus.Errorf("Webhook event %s handled but not marked processed, Stripe will retry: %v", event.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record webhook event"})
		return
	}
	c.JSON(http.StatusOK, body)
}

func (h paymentHandlers) bookingMessageForEvent(event stripe.Event) (*dtoqueue.BookingQueuePublish, error) {
	switch event.Type {
	case stripe.EventTypeCheckoutSessionCompleted:
		return h.paymentUsecase.WebhookCheckAndSolving(event)
	case stripe.EventTypeCheckoutSessionExpired:
		return h.paymentUsecase.ExpiredCheckoutBooking(event)
	default:
		return nil, nil
	}
}

type bookingMessagePublisher func(ctx context.Context, message *dtoqueue.BookingQueuePublish) error

func (h paymentHandlers) publishBookingMessage(ctx context.Context, message *dtoqueue.BookingQueuePublish) error {
	if h.bookingPublisher == nil {
		return errRabbitMQUnavailable
	}
	return h.bookingPublisher(ctx, message)
}

func rabbitMQBookingPublisher(client *rabbitmq.RabbitMQClient) bookingMessagePublisher {
	return func(ctx context.Context, message *dtoqueue.BookingQueuePublish) error {
		if client == nil {
			return errRabbitMQUnavailable
		}

		conn, err := client.GetConnection()
		if err != nil {
			return err
		}

		ch, err := client.GetChannel(conn)
		if err != nil {
			return err
		}
		defer func() { _ = client.CloseChannel(ch) }()

		return client.PublishWithContext(ctx, ch, message, rabbitmq.QueueName)
	}
}
