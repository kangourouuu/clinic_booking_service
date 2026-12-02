package messagequeue

import (
	dtoqueue "backend/internal/domain/dto/queue"
	"backend/internal/domain/patient"
	"backend/pkg/constants"
	"context"
	"encoding/json"

	"github.com/sirupsen/logrus"
)

func (rbmq *rabbitMQUsecase) insertBooking(ctx context.Context, data *dtoqueue.BookingQueuePublish) error {
	paymentStatus := patient.PaymentStatus(data.PaymentStatus)
	if paymentStatus == "" {
		paymentStatus = patient.PaymentStatusPaid
	}
	bookingStatus := patient.BookingStatus(data.BookingStatus)
	if bookingStatus == "" {
		bookingStatus = patient.BookingStatusWaiting
	}

	bq := &patient.BookingQueue{
		PatientId:          data.PatientId,
		PatientName:        data.PatientName,
		PatientEmail:       data.PatientEmail,
		PatientPhoneNumber: data.PatientPhoneNumber,
		ServiceId:          data.ServiceId,
		ServiceCode:        data.ServiceCode,
		ServiceName:        data.ServiceName,
		ServiceCost:        data.Cost,
		PaymentStatus:      paymentStatus,
		BookingStatus:      bookingStatus,
		AppointmentDate:    data.AppointmentDate,
		CreatedAt:          data.CreatedAt,
		DoctorId:           data.DoctorId,
		DoctorName:         data.DoctorName,
		TimeSlot:           data.TimeSlot,
		RoomNumber:         data.RoomNumber,
		QueueNumber:        data.QueueNumber,
		PaymentIntentId:    data.PaymentIntentId,
		Notes:              data.Notes,
	}

	if err := rbmq.bqrepo.Create(ctx, bq); err != nil {
		logrus.Errorf("Failed to persist booking_queue in database: %v", err)
		return err
	}

	rbmq.cacheQueueEntry(ctx, bq)
	rbmq.publishQueueUpdate(ctx)
	return nil
}

func (rbmq *rabbitMQUsecase) cacheQueueEntry(ctx context.Context, bq *patient.BookingQueue) {
	if rbmq.redis.Client == nil {
		return
	}
	payload, err := json.Marshal(bq)
	if err != nil {
		logrus.Warnf("Failed to marshal queue %d for cache: %v", bq.QueueId, err)
		return
	}
	if _, err := rbmq.redis.HSet(ctx, "queue", bq.QueueId, payload); err != nil {
		logrus.Warnf("Failed to update queue cache in Redis: %v", err)
	}
}

func (rbmq *rabbitMQUsecase) publishQueueUpdate(ctx context.Context) {
	if rbmq.redis.Client == nil {
		return
	}
	if err := rbmq.redis.Publish(ctx, constants.CHANNEL_REDIS, "updated"); err != nil {
		logrus.Warnf("Publish to %s channel failed: %v", constants.CHANNEL_REDIS, err)
	}
}
