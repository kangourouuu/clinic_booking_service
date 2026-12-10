package rabbitmq

import (
	"context"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
)

func TestPublishOutcomeDecisions(t *testing.T) {
	cases := []struct {
		name         string
		confirmation amqp.Confirmation
		confirmOpen  bool
		returned     bool
		timedOut     bool
		want         error
	}{
		{"ack is success", amqp.Confirmation{Ack: true}, true, false, false, nil},
		{"nack is an error", amqp.Confirmation{Ack: false}, true, false, false, ErrPublishNacked},
		{"returned beats ack", amqp.Confirmation{Ack: true}, true, true, false, ErrPublishReturned},
		{"timeout is an error", amqp.Confirmation{}, true, false, true, ErrPublishConfirmTimeout},
		{"closed confirms are an error", amqp.Confirmation{}, false, false, false, ErrPublishChannelClosed},
		{"closed confirms never read as ack", amqp.Confirmation{Ack: true}, false, false, false, ErrPublishChannelClosed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := publishOutcome(tc.confirmation, tc.confirmOpen, tc.returned, tc.timedOut)
			assert.ErrorIs(t, err, tc.want)
			if tc.want == nil {
				assert.NoError(t, err)
			}
		})
	}
}

func confirmChannel(values ...amqp.Confirmation) chan amqp.Confirmation {
	ch := make(chan amqp.Confirmation, len(values)+1)
	for _, v := range values {
		ch <- v
	}
	return ch
}

func returnChannel(values ...amqp.Return) chan amqp.Return {
	ch := make(chan amqp.Return, len(values)+1)
	for _, v := range values {
		ch <- v
	}
	return ch
}

func TestAwaitPublishConfirmAckSucceeds(t *testing.T) {
	err := awaitPublishConfirm(context.Background(), confirmChannel(amqp.Confirmation{Ack: true}), returnChannel(), time.Second)
	assert.NoError(t, err)
}

func TestAwaitPublishConfirmNackFails(t *testing.T) {
	err := awaitPublishConfirm(context.Background(), confirmChannel(amqp.Confirmation{Ack: false}), returnChannel(), time.Second)
	assert.ErrorIs(t, err, ErrPublishNacked)
}

func TestAwaitPublishConfirmReturnedBeforeAckFails(t *testing.T) {
	for i := 0; i < 50; i++ {
		confirms := confirmChannel(amqp.Confirmation{Ack: true})
		returns := returnChannel(amqp.Return{ReplyCode: 312, ReplyText: "NO_ROUTE"})
		err := awaitPublishConfirm(context.Background(), confirms, returns, time.Second)
		assert.ErrorIs(t, err, ErrPublishReturned)
	}
}

func TestAwaitPublishConfirmReturnedWithoutAckYetFails(t *testing.T) {
	err := awaitPublishConfirm(context.Background(), confirmChannel(), returnChannel(amqp.Return{ReplyCode: 312}), time.Second)
	assert.ErrorIs(t, err, ErrPublishReturned)
}

func TestAwaitPublishConfirmSilentBrokerTimesOut(t *testing.T) {
	start := time.Now()
	err := awaitPublishConfirm(context.Background(), confirmChannel(), returnChannel(), 30*time.Millisecond)
	assert.ErrorIs(t, err, ErrPublishConfirmTimeout)
	assert.GreaterOrEqual(t, time.Since(start), 30*time.Millisecond)
}

func TestAwaitPublishConfirmClosedChannelFails(t *testing.T) {
	confirms := confirmChannel()
	returns := returnChannel()
	close(confirms)
	close(returns)
	err := awaitPublishConfirm(context.Background(), confirms, returns, time.Second)
	assert.ErrorIs(t, err, ErrPublishChannelClosed)
}

func TestAwaitPublishConfirmClosedReturnsChannelFails(t *testing.T) {
	returns := returnChannel()
	close(returns)
	err := awaitPublishConfirm(context.Background(), confirmChannel(), returns, time.Second)
	assert.ErrorIs(t, err, ErrPublishChannelClosed)
}

func TestAwaitPublishConfirmCancelledContextFails(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := awaitPublishConfirm(ctx, confirmChannel(), returnChannel(), time.Second)
	assert.ErrorIs(t, err, context.Canceled)
}
