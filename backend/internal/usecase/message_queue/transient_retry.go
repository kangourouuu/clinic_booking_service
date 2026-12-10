package messagequeue

import (
	"context"
	"time"
)

func retryTransient(ctx context.Context, attempts int, backoff time.Duration, retryable func(error) bool, op func() error) error {
	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		err = op()
		if err == nil || !retryable(err) || attempt == attempts {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(backoff * time.Duration(attempt)):
		}
	}
	return err
}
