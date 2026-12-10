package persistence

import (
	"backend/internal/domain/patient"
	"backend/pkg/constants"
	"context"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/uptrace/bun"
)

var boardHiddenStatuses = []string{
	constants.BookingStatusPendingPayment,
	constants.BookingStatusCancelled,
	constants.BookingStatusExpired,
}

func boardQuery(db *bun.DB, rows *[]*patient.BookingQueue, from, to time.Time, limit int) *bun.SelectQuery {
	return db.NewSelect().
		Model(rows).
		Where("appointment >= ?", from).
		Where("appointment < ?", to).
		Where("booking_status NOT IN (?)", bun.In(boardHiddenStatuses)).
		OrderExpr("appointment ASC, queue_id ASC").
		Limit(limit)
}

func (r *bookingQueueRepository) GetBoardQueues(ctx context.Context, from, to time.Time, limit int) ([]*patient.BookingQueue, error) {
	var rows []*patient.BookingQueue
	if err := boardQuery(r.db, &rows, from, to, limit).Scan(ctx); err != nil {
		logrus.Errorf("Repository layer: %v", err)
		return nil, err
	}
	return rows, nil
}
