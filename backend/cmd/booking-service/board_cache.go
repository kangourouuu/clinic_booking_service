package main

import (
	"backend/pkg/constants"
	"context"
	"time"
	_ "time/tzdata"

	"github.com/sirupsen/logrus"
)

const (
	clinicTimeZone = "Asia/Ho_Chi_Minh"
	boardCacheTTL  = 5 * time.Second
	boardRowLimit  = 200
)

var clinicLocation = mustLoadLocation(clinicTimeZone)

type boardCache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, exp time.Duration) error
}

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return location
}

func clinicDayBounds(now time.Time) (from, to time.Time) {
	year, month, day := now.In(clinicLocation).Date()
	from = time.Date(year, month, day, 0, 0, 0, 0, clinicLocation)
	return from, from.AddDate(0, 0, 1)
}

func (h bookingHandlers) cachedBoard(ctx context.Context) ([]byte, bool) {
	if h.boardCache == nil {
		return nil, false
	}
	body, err := h.boardCache.Get(ctx, constants.QueueBoardCacheKey)
	if err != nil || body == "" {
		return nil, false
	}
	return []byte(body), true
}

func (h bookingHandlers) storeBoard(ctx context.Context, body []byte) {
	if h.boardCache == nil {
		return
	}
	if err := h.boardCache.Set(ctx, constants.QueueBoardCacheKey, body, boardCacheTTL); err != nil {
		logrus.Warnf("Failed to cache queue board: %v", err)
	}
}
