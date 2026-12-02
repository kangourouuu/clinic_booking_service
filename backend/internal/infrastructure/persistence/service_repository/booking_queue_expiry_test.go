package persistence

import (
	"backend/internal/domain/patient"
	"backend/pkg/constants"
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

func openExpiryTestRepo(t *testing.T) BookingQueuueRepository {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set: Postgres expiry rules not run")
	}
	db := bun.NewDB(sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn))), pgdialect.New())
	t.Cleanup(func() { _ = db.Close() })
	return NewBookingQueueRepository(db)
}

func insertPendingBooking(t *testing.T, repo BookingQueuueRepository, createdAt time.Time, deadline *time.Time) int {
	t.Helper()
	bq := &patient.BookingQueue{
		PatientId:       uuid.New(),
		PatientName:     "expiry test",
		ServiceId:       uuid.NewString(),
		BookingStatus:   patient.BookingStatus(constants.BookingStatusPendingPayment),
		AppointmentDate: time.Now().Add(48 * time.Hour),
		CreatedAt:       createdAt,
		PaymentDeadline: deadline,
	}
	require.NoError(t, repo.Create(context.Background(), bq))
	t.Cleanup(func() { _ = repo.DeleteBookingById(context.Background(), bq.QueueId) })
	return bq.QueueId
}

func TestExpireStalePendingBookingsHonorsPaymentDeadline(t *testing.T) {
	repo := openExpiryTestRepo(t)
	now := time.Now()
	liveDeadline := now.Add(10 * time.Minute)
	passedDeadline := now.Add(-time.Minute)

	cases := map[string]struct {
		createdAt time.Time
		deadline  *time.Time
		expired   bool
	}{
		"live deadline survives past thirty minutes": {now.Add(-40 * time.Minute), &liveDeadline, false},
		"passed deadline expires":                    {now.Add(-5 * time.Minute), &passedDeadline, true},
		"no deadline expires at thirty minutes":      {now.Add(-31 * time.Minute), nil, true},
		"no deadline inside thirty minutes survives": {now.Add(-29 * time.Minute), nil, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			queueID := insertPendingBooking(t, repo, tc.createdAt, tc.deadline)

			_, err := repo.ExpireStalePendingBookings(context.Background(), now)
			require.NoError(t, err)

			got, err := repo.GetBookingQueueByID(context.Background(), queueID)
			require.NoError(t, err)
			if tc.expired {
				assert.Equal(t, constants.BookingStatusExpired, string(got.BookingStatus))
			} else {
				assert.Equal(t, constants.BookingStatusPendingPayment, string(got.BookingStatus))
			}
		})
	}
}

func TestExpirePendingBookingOnlyExpiresAfterDeadlinePassed(t *testing.T) {
	repo := openExpiryTestRepo(t)
	now := time.Now()
	passedDeadline := now.Add(-time.Minute)
	liveDeadline := now.Add(10 * time.Minute)

	cases := map[string]struct {
		deadline *time.Time
		expired  bool
	}{
		"reopened booking without deadline is left pending": {nil, false},
		"live deadline is left pending":                     {&liveDeadline, false},
		"passed deadline expires":                           {&passedDeadline, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			queueID := insertPendingBooking(t, repo, now.Add(-time.Hour), tc.deadline)

			require.NoError(t, repo.ExpirePendingBooking(context.Background(), queueID))

			got, err := repo.GetBookingQueueByID(context.Background(), queueID)
			require.NoError(t, err)
			if tc.expired {
				assert.Equal(t, constants.BookingStatusExpired, string(got.BookingStatus))
			} else {
				assert.Equal(t, constants.BookingStatusPendingPayment, string(got.BookingStatus))
			}
		})
	}
}

func TestExpirePendingBookingNeverTouchesPaidBooking(t *testing.T) {
	repo := openExpiryTestRepo(t)
	passedDeadline := time.Now().Add(-time.Minute)
	queueID := insertPendingBooking(t, repo, time.Now().Add(-time.Hour), &passedDeadline)
	_, err := repo.ConfirmPayment(context.Background(), queueID, "pi_paid")
	require.NoError(t, err)

	require.NoError(t, repo.ExpirePendingBooking(context.Background(), queueID))

	got, err := repo.GetBookingQueueByID(context.Background(), queueID)
	require.NoError(t, err)
	assert.Equal(t, constants.BookingStatusWaiting, string(got.BookingStatus))
}
