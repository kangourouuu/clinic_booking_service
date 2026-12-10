package redis

import (
	"backend/pkg/constants"
	"context"
	"errors"
)

type QueueUpdateTarget interface {
	Del(ctx context.Context, keys ...string) error
	Publish(ctx context.Context, channel string, message interface{}) error
}

func PublishQueueUpdate(ctx context.Context, target QueueUpdateTarget, event string) error {
	invalidateErr := target.Del(ctx, constants.QueueBoardCacheKey)
	publishErr := target.Publish(ctx, constants.CHANNEL_REDIS, event)
	return errors.Join(invalidateErr, publishErr)
}

func (r *RedisClient) PublishQueueUpdate(ctx context.Context, event string) error {
	return PublishQueueUpdate(ctx, r, event)
}
