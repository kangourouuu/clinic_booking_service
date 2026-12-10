package rabbitmq

import (
	"context"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

const consumerPrefetchCount = 10

func (rbmq *RabbitMQClient) Consume(ctx context.Context, ch *amqp.Channel, queueName string, msgHandler MessageHandler) error {
	msgs, err := ch.Consume(queueName, "", true, false, false, false, nil)
	if err != nil {
		logrus.Errorf("Failed to register consumer for queue %s: %v", queueName, err)
		return fmt.Errorf("failed to register consumer for queue %s: %w", queueName, err)
	}

	logrus.Infof("Started consuming messages from queue %s", queueName)

	go func() {
		for {
			select {
			case <-ctx.Done():
				logrus.Infof("Context cancelled, stopping consumer for queue %s", queueName)
				return
			case msg, ok := <-msgs:
				if !ok {
					logrus.Warnf("Message channel closed for queue %s", queueName)
					return
				}
				if err := msgHandler(msg.Body); err != nil {
					logrus.Errorf("Failed to process message from queue %s: %v", queueName, err)
				}
			}
		}
	}()

	return nil
}

func (rbmq *RabbitMQClient) ConsumeManualAck(ctx context.Context, ch *amqp.Channel, queueName string, msgHandler ManualAckHandler) error {
	if err := ch.Qos(consumerPrefetchCount, 0, false); err != nil {
		logrus.Warnf("Failed to set QoS prefetch: %v", err)
	}

	msgs, err := ch.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		logrus.Errorf("Failed to register manual-ack consumer for queue %s: %v", queueName, err)
		return fmt.Errorf("failed to register consumer for queue %s: %w", queueName, err)
	}

	logrus.Infof("Started manual-ack consumer for queue %s", queueName)

	go func() {
		for {
			select {
			case <-ctx.Done():
				logrus.Infof("Context cancelled, stopping manual-ack consumer for queue %s", queueName)
				return
			case msg, ok := <-msgs:
				if !ok {
					logrus.Warnf("Message channel closed for queue %s", queueName)
					return
				}
				rbmq.settle(queueName, msg, msgHandler(msg))
			}
		}
	}()

	return nil
}

func (rbmq *RabbitMQClient) settle(queueName string, msg amqp.Delivery, handleErr error) {
	if handleErr != nil {
		logrus.Errorf("Error processing message from %s: %v. Rejecting to DLQ", queueName, handleErr)
		if nackErr := msg.Nack(false, false); nackErr != nil {
			logrus.Errorf("Failed to Nack message: %v", nackErr)
		}
		return
	}
	if ackErr := msg.Ack(false); ackErr != nil {
		logrus.Errorf("Failed to Ack message: %v", ackErr)
		return
	}
	logrus.Infof("Message acknowledged successfully from queue %s", queueName)
}
