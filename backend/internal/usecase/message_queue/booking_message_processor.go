package messagequeue

import (
	dtoqueue "backend/internal/domain/dto/queue"
	"backend/internal/domain/patient"
	persistence "backend/internal/infrastructure/persistence/service_repository"
	"backend/pkg/constants"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

const (
	bookingProcessTimeout = 10 * time.Second
	dbRetryAttempts       = 3
	dbRetryBackoff        = 500 * time.Millisecond
)

var validPaymentStatuses = map[string]bool{
	string(patient.PaymentStatusInProgess): true,
	string(patient.PaymentStatusPaid):      true,
	constants.PaymentStatusFailed:          true,
	constants.PaymentStatusRefunded:        true,
}

var validBookingStatuses = map[string]bool{
	string(patient.BookingStatusInProgress): true,
	string(patient.BookingStatusWaiting):    true,
	string(patient.BookingStatusReceipt):    true,
	string(patient.BookingStatusCompleted):  true,
	constants.BookingStatusPendingPayment:   true,
	constants.BookingStatusCancelled:        true,
	constants.BookingStatusExpired:          true,
}

func (rbmq *rabbitMQUsecase) processBookingMessage(ctx context.Context, messageBody []byte) error {
	var bookingData dtoqueue.BookingQueuePublish
	if err := json.Unmarshal(messageBody, &bookingData); err != nil {
		return fmt.Errorf("unmarshal error: %w", err)
	}

	if err := validateBookingPayload(&bookingData); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

	processCtx, cancel := context.WithTimeout(ctx, bookingProcessTimeout)
	defer cancel()

	if err := rbmq.processBookingBusinessLogic(processCtx, &bookingData); err != nil {
		return fmt.Errorf("business logic error: %w", err)
	}

	logrus.Infof("Booking processed successfully for patient: %s (Service: %s)", bookingData.PatientName, bookingData.ServiceName)
	return nil
}

func validateBookingPayload(data *dtoqueue.BookingQueuePublish) error {
	if data.PatientId == uuid.Nil || data.PatientName == "" {
		return fmt.Errorf("missing patient information")
	}
	if data.ServiceId == "" {
		return fmt.Errorf("missing service ID")
	}

	pStatus := strings.ToLower(strings.TrimSpace(data.PaymentStatus))
	if pStatus != "" && !validPaymentStatuses[pStatus] {
		return fmt.Errorf("unrecognized payment status: '%s'", data.PaymentStatus)
	}

	bStatus := strings.ToLower(strings.TrimSpace(data.BookingStatus))
	if bStatus != "" && !validBookingStatuses[bStatus] {
		return fmt.Errorf("unrecognized booking status: '%s'", data.BookingStatus)
	}

	if bStatus == constants.BookingStatusExpired && data.QueueId == 0 {
		return fmt.Errorf("expired booking requires a queue ID")
	}
	return nil
}

func (rbmq *rabbitMQUsecase) processBookingBusinessLogic(ctx context.Context, data *dtoqueue.BookingQueuePublish) error {
	switch {
	case data.QueueId == 0:
		return rbmq.insertBooking(ctx, data)
	case strings.ToLower(strings.TrimSpace(data.BookingStatus)) == constants.BookingStatusExpired:
		return rbmq.expirePendingBooking(ctx, data.QueueId)
	default:
		return rbmq.confirmPayment(ctx, data)
	}
}

func (rbmq *rabbitMQUsecase) confirmPayment(ctx context.Context, data *dtoqueue.BookingQueuePublish) error {
	var confirmed *patient.BookingQueue
	err := retryTransient(ctx, dbRetryAttempts, dbRetryBackoff, isRetryableDBError, func() error {
		var err error
		confirmed, err = rbmq.bqrepo.ConfirmPayment(ctx, data.QueueId, data.PaymentIntentId)
		return err
	})
	if errors.Is(err, persistence.ErrBookingNotPending) {
		return rbmq.acknowledgeIfAlreadyPaid(ctx, data)
	}
	if err != nil {
		return fmt.Errorf("confirm payment for queue %d: %w", data.QueueId, err)
	}

	rbmq.cacheQueueEntry(ctx, confirmed)
	rbmq.publishQueueUpdate(ctx)
	return nil
}

func (rbmq *rabbitMQUsecase) acknowledgeIfAlreadyPaid(ctx context.Context, data *dtoqueue.BookingQueuePublish) error {
	recorded := false
	if data.PaymentIntentId != "" {
		var err error
		recorded, err = rbmq.bqrepo.IsPaymentRecorded(ctx, data.QueueId, data.PaymentIntentId)
		if err != nil {
			return fmt.Errorf("check recorded payment for queue %d: %w", data.QueueId, err)
		}
	}
	if !recorded {
		return fmt.Errorf("queue %d is not pending payment and payment %q is not recorded", data.QueueId, data.PaymentIntentId)
	}
	logrus.Infof("Payment %s for queue %d already recorded, acknowledging redelivery", data.PaymentIntentId, data.QueueId)
	return nil
}

func (rbmq *rabbitMQUsecase) expirePendingBooking(ctx context.Context, queueID int) error {
	err := retryTransient(ctx, dbRetryAttempts, dbRetryBackoff, isRetryableDBError, func() error {
		return rbmq.bqrepo.ExpirePendingBooking(ctx, queueID)
	})
	if err != nil {
		return fmt.Errorf("expire booking for queue %d: %w", queueID, err)
	}

	rbmq.publishQueueUpdate(ctx)
	return nil
}

func isRetryableDBError(err error) bool {
	return !errors.Is(err, persistence.ErrBookingNotPending)
}
