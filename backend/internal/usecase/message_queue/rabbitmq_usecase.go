package messagequeue

import (
	dtoqueue "backend/internal/domain/dto/queue"
	persistence "backend/internal/infrastructure/persistence/service_repository"
	"backend/internal/infrastructure/rabbitmq"
	"backend/internal/infrastructure/redis"
	"context"
	"fmt"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

const (
	consumerRetryInitialDelay = time.Second
	consumerRetryMaxDelay     = 30 * time.Second
)

type RabbitMQUsecase interface {
	PublishBooking(ctx context.Context, data *dtoqueue.BookingQueuePublish) error
	StartBookingConsumer(ctx context.Context) error
	SetupInfrastructure(ctx context.Context) error
}

type rabbitMQUsecase struct {
	uc     rabbitmq.RabbitMQConnection
	bqrepo persistence.BookingQueuueRepository
	redis  redis.RedisClient
}

func NewRabbitMQUsecase(rabbitConn rabbitmq.RabbitMQConnection, bqrepo persistence.BookingQueuueRepository, redis redis.RedisClient) RabbitMQUsecase {
	return &rabbitMQUsecase{
		uc:     rabbitConn,
		bqrepo: bqrepo,
		redis:  redis,
	}
}

func (rbmq *rabbitMQUsecase) setupInfrastructure() (*amqp091.Channel, error) {
	conn, err := rbmq.uc.GetConnection()
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	ch, err := rbmq.uc.GetChannel(conn)
	if err != nil {
		return nil, err
	}

	if err := rbmq.declareBookingTopology(ch); err != nil {
		_ = rbmq.uc.CloseChannel(ch)
		return nil, err
	}
	return ch, nil
}

func (rbmq *rabbitMQUsecase) declareBookingTopology(ch *amqp091.Channel) error {
	if err := rbmq.uc.ExchangeDeclare(ch, rabbitmq.DLXExchangeName, "direct", true); err != nil {
		return fmt.Errorf("failed to declare DLX: %w", err)
	}

	if _, err := rbmq.uc.QueueDeclare(ch, rabbitmq.DLQQueueName); err != nil {
		return fmt.Errorf("failed to declare DLQ: %w", err)
	}

	if err := rbmq.uc.QueueBind(ch, rabbitmq.DLQQueueName, rabbitmq.DLXExchangeName, rabbitmq.DLQRoutingKey); err != nil {
		return fmt.Errorf("failed to bind DLQ to DLX: %w", err)
	}

	if err := rbmq.uc.ExchangeDeclare(ch, rabbitmq.ExchangeName, "direct", true); err != nil {
		return fmt.Errorf("failed to declare main exchange: %w", err)
	}

	dlxArgs := amqp091.Table{
		"x-dead-letter-exchange":    rabbitmq.DLXExchangeName,
		"x-dead-letter-routing-key": rabbitmq.DLQRoutingKey,
	}
	if _, err := rbmq.uc.QueueDeclareWithArgs(ch, rabbitmq.QueueName, dlxArgs); err != nil {
		return fmt.Errorf("failed to declare booking queue with DLX arguments, apply the one-time DLX policy migration: %w", err)
	}

	if err := rbmq.uc.QueueBind(ch, rabbitmq.QueueName, rabbitmq.ExchangeName, rabbitmq.ServiceRegisterEvent); err != nil {
		return err
	}
	return nil
}

func (rbmq *rabbitMQUsecase) SetupInfrastructure(ctx context.Context) error {
	ch, err := rbmq.setupInfrastructure()
	if err != nil {
		logrus.Errorf("Failed to setup RabbitMQ infrastructure: %v", err)
		return fmt.Errorf("failed to setup RabbitMQ infrastructure: %w", err)
	}
	return rbmq.uc.CloseChannel(ch)
}

func (rbmq *rabbitMQUsecase) PublishBooking(ctx context.Context, data *dtoqueue.BookingQueuePublish) error {
	ch, err := rbmq.setupInfrastructure()
	if err != nil {
		return fmt.Errorf("failed to setup infrastructure: %w", err)
	}
	defer func() { _ = rbmq.uc.CloseChannel(ch) }()

	if err := rbmq.uc.PublishWithContext(ctx, ch, data, rabbitmq.QueueName); err != nil {
		logrus.Errorf("Failed to publish booking: %v", err)
		return fmt.Errorf("failed to publish booking: %w", err)
	}
	return nil
}

func (rbmq *rabbitMQUsecase) StartBookingConsumer(ctx context.Context) error {
	closed, err := rbmq.openBookingConsumer(ctx)
	if err != nil {
		logrus.Errorf("Failed to start booking consumer: %v", err)
		return fmt.Errorf("failed to start booking consumer: %w", err)
	}

	go rbmq.superviseBookingConsumer(ctx, closed)
	return nil
}

func (rbmq *rabbitMQUsecase) openBookingConsumer(ctx context.Context) (<-chan *amqp091.Error, error) {
	ch, err := rbmq.setupInfrastructure()
	if err != nil {
		return nil, fmt.Errorf("failed to setup infrastructure for consumer: %w", err)
	}

	closed := ch.NotifyClose(make(chan *amqp091.Error, 1))
	err = rbmq.uc.ConsumeManualAck(ctx, ch, rabbitmq.QueueName, func(msg amqp091.Delivery) error {
		return rbmq.processBookingMessage(ctx, msg.Body)
	})
	if err != nil {
		_ = rbmq.uc.CloseChannel(ch)
		return nil, err
	}
	return closed, nil
}

func (rbmq *rabbitMQUsecase) superviseBookingConsumer(ctx context.Context, closed <-chan *amqp091.Error) {
	for {
		select {
		case <-ctx.Done():
			return
		case amqpErr := <-closed:
			logrus.Warnf("Booking consumer channel closed (%v). Reopening", amqpErr)
		}

		next, ok := rbmq.reopenBookingConsumer(ctx)
		if !ok {
			return
		}
		closed = next
	}
}

func (rbmq *rabbitMQUsecase) reopenBookingConsumer(ctx context.Context) (<-chan *amqp091.Error, bool) {
	delay := consumerRetryInitialDelay
	for {
		closed, err := rbmq.openBookingConsumer(ctx)
		if err == nil {
			return closed, true
		}

		logrus.Errorf("Booking consumer reopen failed: %v. Retrying in %s", err, delay)
		select {
		case <-ctx.Done():
			return nil, false
		case <-time.After(delay):
		}
		delay = nextConsumerRetryDelay(delay)
	}
}

func nextConsumerRetryDelay(current time.Duration) time.Duration {
	return min(current*2, consumerRetryMaxDelay)
}
