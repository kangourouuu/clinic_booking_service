package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const publishConfirmTimeout = 5 * time.Second

var (
	ErrPublishNacked         = errors.New("broker nacked the published message")
	ErrPublishReturned       = errors.New("broker returned the message as unroutable")
	ErrPublishConfirmTimeout = errors.New("timed out waiting for the broker publish confirmation")
	ErrPublishChannelClosed  = errors.New("channel closed before the broker confirmed the publish")
)

func publishOutcome(confirmation amqp.Confirmation, confirmOpen, returned, timedOut bool) error {
	switch {
	case returned:
		return ErrPublishReturned
	case timedOut:
		return ErrPublishConfirmTimeout
	case !confirmOpen:
		return ErrPublishChannelClosed
	case !confirmation.Ack:
		return ErrPublishNacked
	}
	return nil
}

func awaitPublishConfirm(ctx context.Context, confirms <-chan amqp.Confirmation, returns <-chan amqp.Return, timeout time.Duration) error {
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case confirmation, open := <-confirms:
		returned := false
		select {
		case _, returned = <-returns:
		default:
		}
		return publishOutcome(confirmation, open, returned, false)
	case _, open := <-returns:
		return publishOutcome(amqp.Confirmation{}, open, open, false)
	case <-timer.C:
		return publishOutcome(amqp.Confirmation{}, true, false, true)
	case <-ctx.Done():
		return fmt.Errorf("waiting for publish confirmation: %w", ctx.Err())
	}
}

func publishConfirmed(ctx context.Context, ch *amqp.Channel, exchangeName, routingKey string, body []byte) error {
	if err := ch.Confirm(false); err != nil {
		return fmt.Errorf("enable publisher confirms: %w", err)
	}
	confirms := ch.NotifyPublish(make(chan amqp.Confirmation, 1))
	returns := ch.NotifyReturn(make(chan amqp.Return, 1))

	if err := ch.PublishWithContext(ctx, exchangeName, routingKey, true, false, persistentJSON(body)); err != nil {
		return err
	}
	return awaitPublishConfirm(ctx, confirms, returns, publishConfirmTimeout)
}
