package rabbitmq

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddressPrefersFullURL(t *testing.T) {
	client := NewRabbitMQ(RabbitConfig{URL: "amqps://user:pass@broker.example.test:5671/vhost", Host: "ignored", Port: 9999})
	assert.Equal(t, "amqps://user:pass@broker.example.test:5671/vhost", client.address())
}

func TestAddressBuildsFromComponentsWhenURLEmpty(t *testing.T) {
	client := NewRabbitMQ(RabbitConfig{User: "clinic", Password: "secret", Host: "rabbit", Port: 5672})
	assert.Equal(t, "amqp://clinic:secret@rabbit:5672/", client.address())
}

func TestGetConnectionReturnsErrorWhenBrokerUnreachable(t *testing.T) {
	client := NewRabbitMQ(RabbitConfig{URL: "amqp://guest:guest@127.0.0.1:1/", Host: "127.0.0.1", Port: 1})

	done := make(chan error, 1)
	go func() {
		_, err := client.GetConnection()
		done <- err
	}()

	select {
	case err := <-done:
		require.Error(t, err)
		assert.Nil(t, client.Connection)
	case <-time.After(15 * time.Second):
		t.Fatal("GetConnection did not return for an unreachable broker")
	}
}
