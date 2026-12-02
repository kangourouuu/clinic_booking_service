package rabbitmq

import (
	dtoqueue "backend/internal/domain/dto/queue"
	"context"
	"fmt"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

const (
	ServiceRegisterEvent = "service.register"
	QueueName            = "booking_queue"
	ExchangeName         = "booking_exchange"
	DLXExchangeName      = "booking_dlx"
	DLQQueueName         = "booking_dlq"
	DLQRoutingKey        = "booking.dlq"
)

type MessageHandler func([]byte) error
type ManualAckHandler func(amqp.Delivery) error

type RabbitMQConnection interface {
	Connect() (*amqp.Connection, error)
	GetConnection() (*amqp.Connection, error)

	GetChannel(conn *amqp.Connection) (*amqp.Channel, error)
	CloseChannel(ch *amqp.Channel) error

	QueueDeclare(ch *amqp.Channel, queueName string) (amqp.Queue, error)
	QueueDeclareWithArgs(ch *amqp.Channel, queueName string, args amqp.Table) (amqp.Queue, error)
	QueueBind(ch *amqp.Channel, queueName, exchangeName, routingKey string) error

	ExchangeDeclare(ch *amqp.Channel, exchangeName, exchangeType string, durable bool) error

	PublishWithContext(ctx context.Context, ch *amqp.Channel, data *dtoqueue.BookingQueuePublish, queueName string) error
	PublishToExchange(ctx context.Context, ch *amqp.Channel, exchangeName, routingKey string, data interface{}) error
	Consume(ctx context.Context, ch *amqp.Channel, queueName string, msgHandler MessageHandler) error
	ConsumeManualAck(ctx context.Context, ch *amqp.Channel, queueName string, msgHandler ManualAckHandler) error
}

type RabbitConfig struct {
	User     string `json:"user,omitempty"`
	Password string `json:"password,omitempty"`
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	URL      string `json:"url,omitempty"`
}

type RabbitMQClient struct {
	RabbitConfig
	Connection *amqp.Connection
	mu         sync.Mutex
}

func NewRabbitMQ(rbcfg RabbitConfig) *RabbitMQClient {
	return &RabbitMQClient{RabbitConfig: rbcfg}
}

func (rbmq *RabbitMQClient) Connect() (*amqp.Connection, error) {
	return rbmq.GetConnection()
}

func (rbmq *RabbitMQClient) GetConnection() (*amqp.Connection, error) {
	rbmq.mu.Lock()
	defer rbmq.mu.Unlock()

	if rbmq.Connection != nil && !rbmq.Connection.IsClosed() {
		return rbmq.Connection, nil
	}
	return rbmq.dialLocked()
}

func (rbmq *RabbitMQClient) dialLocked() (*amqp.Connection, error) {
	address := rbmq.address()
	logrus.Info("Connecting to RabbitMQ")

	conn, err := amqp.Dial(address)
	if err != nil {
		logrus.Errorf("Failed to connect to RabbitMQ - %v", err)
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	logrus.Info("Successfully connected to RabbitMQ")
	rbmq.Connection = conn
	return conn, nil
}

func (rbmq *RabbitMQClient) address() string {
	if rbmq.URL != "" {
		return rbmq.URL
	}
	return fmt.Sprintf("amqp://%s:%s@%s:%d/", rbmq.User, rbmq.Password, rbmq.Host, rbmq.Port)
}

func (rbmq *RabbitMQClient) GetChannel(conn *amqp.Connection) (*amqp.Channel, error) {
	ch, err := conn.Channel()
	if err != nil {
		logrus.Error("Failed to open channel")
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}
	return ch, nil
}

func (rbmq *RabbitMQClient) CloseChannel(ch *amqp.Channel) error {
	return ch.Close()
}
