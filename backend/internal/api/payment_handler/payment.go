package paymenthandler

import (
	messagequeue "backend/internal/usecase/message_queue"
	paymentusecase "backend/internal/usecase/payment_usecase"
	errorsresponse "backend/pkg/app_response/errors_response"
	"io"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v82/webhook"
)

type PaymentHandler struct {
	rbmqUsecase    messagequeue.RabbitMQUsecase
	paymentUsecase paymentusecase.PaymentMethods
	webhookSecret  string
}

func NewPaymentHandler(rbmqUsecase messagequeue.RabbitMQUsecase, paymentUsecase paymentusecase.PaymentMethods) PaymentHandler {
	return PaymentHandler{rbmqUsecase: rbmqUsecase,
		paymentUsecase: paymentUsecase,
		webhookSecret:  os.Getenv("STRIPE_WEBHOOK_SECRET")}
}

func (h *PaymentHandler) HandleWebHook(ctx *gin.Context) {
	if h.webhookSecret == "" {
		logrus.Error("STRIPE_WEBHOOK_SECRET is not configured; rejecting webhook")
		ctx.JSON(http.StatusInternalServerError, errorsresponse.NewCustomErrResponse(http.StatusInternalServerError, "webhook is not configured"))
		return
	}
	const MaxBodyBytes = int64(65536)
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, MaxBodyBytes)
	payload, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorsresponse.NewCustomErrResponse(http.StatusInternalServerError, "failed to read webhook payload"))
		return
	}

	sigHeader := ctx.Request.Header.Get("Stripe-Signature")
	event, err := webhook.ConstructEventWithOptions(payload, sigHeader, h.webhookSecret, webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorsresponse.NewCustomErrResponse(http.StatusBadRequest, "invalid Signature"))
		logrus.Info(sigHeader)
		logrus.Error(err)
		return
	}

	switch event.Type {
	case "checkout.session.completed":
		bookingQueuePublish, err := h.paymentUsecase.WebhookCheckAndSolving(event)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, errorsresponse.NewCustomErrResponse(http.StatusInternalServerError, "Failed to process payment"))
			return
		}

		// Only publish to RabbitMQ if it's available
		if h.rbmqUsecase != nil {
			err = h.rbmqUsecase.PublishBooking(ctx, bookingQueuePublish)
			if err != nil {
				logrus.Warnf("Failed to publish booking queue to RabbitMQ: %v", err)
				// Don't return error - payment was successful, just log the warning
			}
		} else {
			logrus.Warn("RabbitMQ not available, skipping booking queue publish")
		}
	}

}
