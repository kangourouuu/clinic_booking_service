package persistence

import (
	"backend/internal/domain/patient"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

func offlineBoardQuery() string {
	db := bun.NewDB(sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN("postgres://u:p@127.0.0.1:1/none?sslmode=disable"))), pgdialect.New())
	defer db.Close()
	from := time.Date(2026, 12, 10, 0, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	var rows []*patient.BookingQueue
	return boardQuery(db, &rows, from, from.AddDate(0, 0, 1), 200).String()
}

func TestBoardQueryRestrictsToHalfOpenDayWindow(t *testing.T) {
	query := offlineBoardQuery()

	assert.Contains(t, query, `(appointment >= '2026-12-09 17:00:00+00:00') AND (appointment < '2026-12-10 17:00:00+00:00')`)
}

func TestBoardQueryExcludesPendingCancelledAndExpired(t *testing.T) {
	query := offlineBoardQuery()

	assert.Contains(t, query, `booking_status NOT IN ('pending payment', 'cancelled', 'expired')`)
}

func TestBoardQueryOrdersDeterministicallyAndBoundsRows(t *testing.T) {
	query := offlineBoardQuery()

	assert.Contains(t, query, "ORDER BY appointment ASC, queue_id ASC")
	assert.Contains(t, query, "LIMIT 200")
}
