package redis

import (
	"backend/pkg/constants"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

type recordingTarget struct {
	calls      []string
	deletedKey string
	channel    string
	message    interface{}
	delErr     error
	publishErr error
}

func (r *recordingTarget) Del(_ context.Context, keys ...string) error {
	r.calls = append(r.calls, "del")
	r.deletedKey = keys[0]
	return r.delErr
}

func (r *recordingTarget) Publish(_ context.Context, channel string, message interface{}) error {
	r.calls = append(r.calls, "publish")
	r.channel = channel
	r.message = message
	return r.publishErr
}

func TestPublishQueueUpdateInvalidatesBoardCacheBeforePublishing(t *testing.T) {
	target := &recordingTarget{}

	err := PublishQueueUpdate(context.Background(), target, "updated")

	assert.NoError(t, err)
	assert.Equal(t, []string{"del", "publish"}, target.calls)
	assert.Equal(t, "queue:board:v1", target.deletedKey)
	assert.Equal(t, constants.CHANNEL_REDIS, target.channel)
	assert.Equal(t, "updated", target.message)
}

func TestPublishQueueUpdateStillPublishesWhenInvalidationFails(t *testing.T) {
	target := &recordingTarget{delErr: errors.New("del failed")}

	err := PublishQueueUpdate(context.Background(), target, "created")

	assert.ErrorIs(t, err, target.delErr)
	assert.Equal(t, []string{"del", "publish"}, target.calls)
}

func TestPublishQueueUpdateReportsPublishFailure(t *testing.T) {
	target := &recordingTarget{publishErr: errors.New("publish failed")}

	err := PublishQueueUpdate(context.Background(), target, "completed")

	assert.ErrorIs(t, err, target.publishErr)
	assert.Equal(t, []string{"del", "publish"}, target.calls)
}
