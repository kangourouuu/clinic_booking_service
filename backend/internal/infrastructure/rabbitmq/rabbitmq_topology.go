package rabbitmq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

func (rbmq *RabbitMQClient) QueueDeclare(ch *amqp.Channel, queueName string) (amqp.Queue, error) {
	return rbmq.QueueDeclareWithArgs(ch, queueName, nil)
}

func (rbmq *RabbitMQClient) QueueDeclareWithArgs(ch *amqp.Channel, queueName string, args amqp.Table) (amqp.Queue, error) {
	q, err := ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		args,
	)
	if err != nil {
		logrus.Errorf("Failed to declare queue %s: %v", queueName, err)
		return amqp.Queue{}, fmt.Errorf("failed to declare queue %s: %w", queueName, err)
	}
	logrus.Infof("Successfully declared queue: %s", queueName)
	return q, nil
}

func (rbmq *RabbitMQClient) QueueBind(ch *amqp.Channel, queueName, exchangeName, routingKey string) error {
	err := ch.QueueBind(
		queueName,
		routingKey,
		exchangeName,
		false,
		nil,
	)
	if err != nil {
		logrus.Errorf("Failed to bind queue %s to exchange %s with routing key %s: %v", queueName, exchangeName, routingKey, err)
		return fmt.Errorf("failed to bind queue %s to exchange %s: %w", queueName, exchangeName, err)
	}
	logrus.Infof("Successfully bound queue %s to exchange %s with routing key %s", queueName, exchangeName, routingKey)
	return nil
}

func (rbmq *RabbitMQClient) ExchangeDeclare(ch *amqp.Channel, exchangeName, exchangeType string, durable bool) error {
	err := ch.ExchangeDeclare(
		exchangeName,
		exchangeType,
		durable,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		logrus.Errorf("Failed to declare exchange %s: %v", exchangeName, err)
		return fmt.Errorf("failed to declare exchange %s: %w", exchangeName, err)
	}
	logrus.Infof("Successfully declared exchange %s of type %s", exchangeName, exchangeType)
	return nil
}
