package distributed_lock

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestRedisLocker_NilClient(t *testing.T) {
	assertBypassesLock(t, NewRedisLocker(nil))
}

func TestRedisLocker_TypedNilClient(t *testing.T) {
	assertBypassesLock(t, NewRedisLocker((*redis.Client)(nil)))
}

func assertBypassesLock(t *testing.T, locker *RedisLocker) {
	ctx := context.Background()

	token, acquired, err := locker.Acquire(ctx, "test-resource", 5*time.Second)
	assert.NoError(t, err)
	assert.True(t, acquired)
	assert.NotEmpty(t, token)

	err = locker.Release(ctx, "test-resource", token)
	assert.NoError(t, err)
}
