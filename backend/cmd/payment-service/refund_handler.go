package main

import (
	"backend/pkg/app_response/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/refund"
)

type refundRequest struct {
	PaymentIntentID string `json:"payment_intent_id"`
	Reason          string `json:"reason"`
}

func (h paymentHandlers) refund(c *gin.Context) {
	var req refundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid refund request"})
		return
	}

	if stripe.Key == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Stripe is not configured"})
		return
	}

	reason := string(stripe.RefundReasonDuplicate)
	if req.Reason != "" {
		reason = req.Reason
	}

	ref, err := refund.New(&stripe.RefundParams{
		PaymentIntent: stripe.String(req.PaymentIntentID),
		Reason:        stripe.String(reason),
	})
	if err != nil {
		logrus.Errorf("Stripe refund failed for %s: %v", req.PaymentIntentID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Refund failed: " + err.Error()})
		return
	}

	logrus.Infof("Stripe refund %s issued successfully for intent %s", ref.ID, req.PaymentIntentID)
	c.JSON(http.StatusOK, response.NewCustomSuccessResponse(http.StatusOK, gin.H{
		"refund_id": ref.ID,
		"status":    ref.Status,
		"amount":    ref.Amount,
	}, "Refund issued successfully"))
}
