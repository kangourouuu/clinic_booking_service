package rabbitmq

import (
	dtoqueue "backend/internal/domain/dto/queue"
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

func (rbmq *RabbitMQClient) PublishWithContext(ctx context.Context, ch *amqp.Channel, data *dtoqueue.BookingQueuePublish, queueName string) error {
	body, err := json.Marshal(data)
	if err != nil {
		logrus.Errorf("Failed to marshal booking data: %v", err)
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	err = ch.PublishWithContext(
		ctx,
		"",
		queueName,
		false,
		false,
		persistentJSON(body),
	)
	if err != nil {
		logrus.Errorf("Failed to publish message to queue %s: %v", queueName, err)
		return fmt.Errorf("failed to publish message to queue %s: %w", queueName, err)
	}

	logrus.Infof("Successfully published message to queue %s", queueName)
	return nil
}

func (rbmq *RabbitMQClient) PublishToExchange(ctx context.Context, ch *amqp.Channel, exchangeName, routingKey string, data interface{}) error {
	body, err := json.Marshal(data)
	if err != nil {
		logrus.Errorf("Failed to marshal data for exchange %s: %v", exchangeName, err)
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	err = ch.PublishWithContext(
		ctx,
		exchangeName,
		routingKey,
		false,
		false,
		persistentJSON(body),
	)
	if err != nil {
		logrus.Errorf("Failed to publish message to exchange %s: %v", exchangeName, err)
		return fmt.Errorf("failed to publish message to exchange %s: %w", exchangeName, err)
	}

	logrus.Infof("Successfully published message to exchange %s (%s)", exchangeName, routingKey)
	return nil
}

func persistentJSON(body []byte) amqp.Publishing {
	return amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	}
}
