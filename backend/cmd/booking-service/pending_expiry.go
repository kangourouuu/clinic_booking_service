package main

import (
	persistence "backend/internal/infrastructure/persistence/service_repository"
	"context"
	"time"

	"github.com/sirupsen/logrus"
)

const pendingExpiryInterval = time.Minute

func runPendingExpiry(ctx context.Context, repo persistence.BookingQueuueRepository) {
	ticker := time.NewTicker(pendingExpiryInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			expireStalePending(ctx, repo, now)
		}
	}
}

func expireStalePending(ctx context.Context, repo persistence.BookingQueuueRepository, now time.Time) {
	expired, err := repo.ExpireStalePendingBookings(ctx, now)
	if err != nil {
		logrus.Errorf("Failed to expire unpaid bookings: %v", err)
		return
	}
	if expired > 0 {
		logrus.Infof("Expired %d unpaid bookings", expired)
	}
}
