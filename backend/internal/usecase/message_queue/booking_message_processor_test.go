package messagequeue

import (
	dtoqueue "backend/internal/domain/dto/queue"
	persistence "backend/internal/infrastructure/persistence/service_repository"
	"backend/pkg/constants"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func paidMessage() *dtoqueue.BookingQueuePublish {
	return &dtoqueue.BookingQueuePublish{
		QueueId:       42,
		PatientId:     uuid.MustParse("3f2b8c1e-5d4a-4b6e-9a7f-1c2d3e4f5a6b"),
		PatientName:   "Nguyen Van A",
		ServiceId:     "7c9e6679-7425-40de-944b-e07fc1f90ae7",
		PaymentStatus: "paid",
		BookingStatus: "waiting",
	}
}

func TestValidateBookingPayloadAcceptsPaidMessage(t *testing.T) {
	assert.NoError(t, validateBookingPayload(paidMessage()))
}

func TestValidateBookingPayloadRejectsNilPatientID(t *testing.T) {
	msg := paidMessage()
	msg.PatientId = uuid.Nil

	err := validateBookingPayload(msg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing patient information")
}

func TestValidateBookingPayloadRejectsEmptyPatientName(t *testing.T) {
	msg := paidMessage()
	msg.PatientName = ""

	assert.Error(t, validateBookingPayload(msg))
}

func TestValidateBookingPayloadRejectsMissingServiceID(t *testing.T) {
	msg := paidMessage()
	msg.ServiceId = ""

	assert.Error(t, validateBookingPayload(msg))
}

func TestValidateBookingPayloadRejectsUnknownStatuses(t *testing.T) {
	msg := paidMessage()
	msg.PaymentStatus = "refund pending forever"
	assert.Error(t, validateBookingPayload(msg))

	msg = paidMessage()
	msg.BookingStatus = "teleported"
	assert.Error(t, validateBookingPayload(msg))
}

func TestValidateBookingPayloadAcceptsExpiredWithQueueID(t *testing.T) {
	msg := paidMessage()
	msg.PaymentStatus = ""
	msg.BookingStatus = constants.BookingStatusExpired

	assert.NoError(t, validateBookingPayload(msg))
}

func TestValidateBookingPayloadRejectsExpiredWithoutQueueID(t *testing.T) {
	msg := paidMessage()
	msg.QueueId = 0
	msg.PaymentStatus = ""
	msg.BookingStatus = constants.BookingStatusExpired

	assert.Error(t, validateBookingPayload(msg))
}

func TestProcessBookingMessageRejectsInvalidJSON(t *testing.T) {
	uc := &rabbitMQUsecase{}
	err := uc.processBookingMessage(context.Background(), []byte("{not json"))
	assert.Error(t, err)
}

func TestProcessBookingMessageRejectsNilPatientBeforeRepository(t *testing.T) {
	uc := &rabbitMQUsecase{}
	msg := paidMessage()
	msg.PatientId = uuid.Nil
	body, err := json.Marshal(msg)
	require.NoError(t, err)

	err = uc.processBookingMessage(context.Background(), body)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "validation error")
}

func TestRetryTransientSucceedsAfterTransientFailures(t *testing.T) {
	calls := 0
	err := retryTransient(context.Background(), 3, 0, isRetryableDBError, func() error {
		calls++
		if calls < 3 {
			return errors.New("connection reset")
		}
		return nil
	})
	assert.NoError(t, err)
	assert.Equal(t, 3, calls)
}

func TestRetryTransientGivesUpAfterAllAttempts(t *testing.T) {
	calls := 0
	err := retryTransient(context.Background(), 3, 0, isRetryableDBError, func() error {
		calls++
		return errors.New("db down")
	})
	assert.EqualError(t, err, "db down")
	assert.Equal(t, 3, calls)
}

func TestRetryTransientDoesNotRetryNotPendingBooking(t *testing.T) {
	calls := 0
	err := retryTransient(context.Background(), 3, 0, isRetryableDBError, func() error {
		calls++
		return persistence.ErrBookingNotPending
	})
	assert.ErrorIs(t, err, persistence.ErrBookingNotPending)
	assert.Equal(t, 1, calls)
}

func TestRetryTransientStopsWhenContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	err := retryTransient(ctx, 3, time.Hour, isRetryableDBError, func() error {
		calls++
		cancel()
		return errors.New("db slow")
	})
	assert.Error(t, err)
	assert.Equal(t, 1, calls)
}

func TestNextConsumerRetryDelayDoublesAndCapsAtMax(t *testing.T) {
	assert.Equal(t, 2*time.Second, nextConsumerRetryDelay(time.Second))
	assert.Equal(t, 16*time.Second, nextConsumerRetryDelay(8*time.Second))
	assert.Equal(t, consumerRetryMaxDelay, nextConsumerRetryDelay(20*time.Second))
	assert.Equal(t, consumerRetryMaxDelay, nextConsumerRetryDelay(consumerRetryMaxDelay))
}
