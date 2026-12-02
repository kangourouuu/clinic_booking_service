package main

import (
	"backend/internal/domain/patient"
	"backend/pkg/app_response/response"
	"backend/pkg/constants"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v82"
	"github.com/uptrace/bun"
)

var errBookingNotRefundable = errors.New("booking has no paid payment to refund")

var allowedRefundReasons = map[string]bool{
	string(stripe.RefundReasonDuplicate):           true,
	string(stripe.RefundReasonFraudulent):          true,
	string(stripe.RefundReasonRequestedByCustomer): true,
}

type refundRequest struct {
	QueueID int    `json:"queue_id"`
	Reason  string `json:"reason"`
}

type bookingRefundRecorder interface {
	MarkRefunded(ctx context.Context, queueID int) error
}

type bunBookingRefundRecorder struct {
	db *bun.DB
}

func (r bunBookingRefundRecorder) MarkRefunded(ctx context.Context, queueID int) error {
	res, err := r.db.NewUpdate().
		Model((*patient.BookingQueue)(nil)).
		Set("payment_status = ?", constants.PaymentStatusRefunded).
		Set("booking_status = ?", constants.BookingStatusCancelled).
		Where("queue_id = ?", queueID).
		Where("payment_status = ?", constants.PaymentStatusPaid).
		Exec(ctx)
	if err != nil {
		return err
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return errBookingNotRefundable
	}
	return nil
}

func (h paymentHandlers) refund(c *gin.Context) {
	var req refundRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.QueueID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "queue_id is required"})
		return
	}

	reason := string(stripe.RefundReasonRequestedByCustomer)
	if req.Reason != "" {
		reason = req.Reason
	}
	if !allowedRefundReasons[reason] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid refund reason"})
		return
	}

	if stripe.Key == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Stripe is not configured"})
		return
	}

	ctx := c.Request.Context()
	bq, err := h.bookingLookup.GetBookingQueue(ctx, req.QueueID)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found."})
		return
	}
	if err != nil {
		logrus.Errorf("Refund lookup failed for booking %d: %v", req.QueueID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load booking."})
		return
	}
	if bq.PaymentStatus != constants.PaymentStatusPaid || bq.PaymentIntentId == "" {
		c.JSON(http.StatusConflict, gin.H{"error": "Booking has no paid payment to refund."})
		return
	}

	params := &stripe.RefundParams{
		PaymentIntent: stripe.String(bq.PaymentIntentId),
		Reason:        stripe.String(reason),
	}
	params.SetIdempotencyKey(fmt.Sprintf("refund-admin-%d", bq.QueueId))
	if err := h.refundPayment(params); err != nil {
		logrus.Errorf("Stripe refund failed for booking %d: %v", bq.QueueId, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Refund failed"})
		return
	}

	if err := h.refunds.MarkRefunded(ctx, bq.QueueId); err != nil && !errors.Is(err, errBookingNotRefundable) {
		logrus.Errorf("Booking %d refunded in Stripe but state update failed: %v", bq.QueueId, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Refund issued but booking update failed; retry to reconcile."})
		return
	}

	logrus.Infof("Refund issued for booking %d", bq.QueueId)
	c.JSON(http.StatusOK, response.NewCustomSuccessResponse(http.StatusOK, gin.H{
		"queue_id":       bq.QueueId,
		"payment_status": constants.PaymentStatusRefunded,
		"booking_status": constants.BookingStatusCancelled,
	}, "Refund issued successfully"))
}
