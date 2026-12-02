package main

import (
	"backend/internal/domain/patient"
	persistence "backend/internal/infrastructure/persistence/service_repository"
	"backend/pkg/constants"
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	reopenOwnerID = "3f2b8c1e-5d4a-4b6e-9a7f-1c2d3e4f5a6b"
	reopenOtherID = "9a1d2e3f-4b5c-4d6e-8f70-112233445566"
	reopenQueueID = 7
)

type fakeReopenRepo struct {
	persistence.BookingQueuueRepository
	rows        map[int]*patient.BookingQueue
	reopenErr   error
	reopenCalls []int
	reopenedAt  time.Time
}

func (f *fakeReopenRepo) GetBookingQueueByID(_ context.Context, queueID int) (*patient.BookingQueue, error) {
	bq, ok := f.rows[queueID]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return bq, nil
}

func (f *fakeReopenRepo) ReopenExpiredBooking(_ context.Context, queueID int, reopenedAt time.Time) (*patient.BookingQueue, error) {
	f.reopenCalls = append(f.reopenCalls, queueID)
	f.reopenedAt = reopenedAt
	if f.reopenErr != nil {
		return nil, f.reopenErr
	}
	bq := *f.rows[queueID]
	bq.BookingStatus = patient.BookingStatus(constants.BookingStatusPendingPayment)
	bq.CreatedAt = reopenedAt
	return &bq, nil
}

type sqlStateError string

func (e sqlStateError) Error() string { return "sql state " + string(e) }

func (e sqlStateError) Field(k byte) string {
	if k == 'C' {
		return string(e)
	}
	return ""
}

func bookingOwnedBy(ownerID, status string, createdAt time.Time) *patient.BookingQueue {
	return &patient.BookingQueue{
		QueueId:         reopenQueueID,
		PatientId:       uuid.MustParse(ownerID),
		BookingStatus:   patient.BookingStatus(status),
		AppointmentDate: time.Now().Add(24 * time.Hour),
		CreatedAt:       createdAt,
	}
}

func expiredBookingRepo(ownerID string) *fakeReopenRepo {
	return &fakeReopenRepo{rows: map[int]*patient.BookingQueue{
		reopenQueueID: bookingOwnedBy(ownerID, constants.BookingStatusExpired, time.Now().Add(-2*time.Hour)),
	}}
}

func postReopen(t *testing.T, repo *fakeReopenRepo, path, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	t.Setenv("SECRET_KEY", bookingTestSecret)
	req := httptest.NewRequest(http.MethodPost, path, nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	w := httptest.NewRecorder()
	newRouter(bookingHandlers{bookingRepo: repo}, newWebSocketUpgrader(), newHub(), newHub()).ServeHTTP(w, req)
	return w
}

func reopenPath(id string) string {
	return fmt.Sprintf("/api/v1/bookings/%s/reopen", id)
}

func TestReopenExpiredBookingForOwnerMovesCreatedAtForwardOutOfSweeperWindow(t *testing.T) {
	repo := expiredBookingRepo(reopenOwnerID)
	originalCreatedAt := repo.rows[reopenQueueID].CreatedAt

	w := postReopen(t, repo, reopenPath("7"), tokenFor(t, reopenOwnerID, "patient"))

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, []int{reopenQueueID}, repo.reopenCalls)
	assert.True(t, repo.reopenedAt.After(originalCreatedAt))
	assert.False(t, repo.reopenedAt.Before(time.Now().Add(-persistence.PendingPaymentTTL)), "reopened booking must not fall inside the sweeper cutoff")
	assert.Contains(t, w.Body.String(), constants.BookingStatusPendingPayment)
}

func TestReopenRejectsNonOwnerWithoutTouchingBooking(t *testing.T) {
	repo := expiredBookingRepo(reopenOwnerID)

	w := postReopen(t, repo, reopenPath("7"), tokenFor(t, reopenOtherID, "patient"))

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Empty(t, repo.reopenCalls)
}

func TestReopenRejectsBookingsThatAreNotExpired(t *testing.T) {
	cases := map[string]string{
		"pending payment": constants.BookingStatusPendingPayment,
		"waiting":         constants.BookingStatusWaiting,
		"completed":       constants.BookingStatusCompleted,
		"cancelled":       constants.BookingStatusCancelled,
	}
	for name, status := range cases {
		t.Run(name, func(t *testing.T) {
			repo := &fakeReopenRepo{rows: map[int]*patient.BookingQueue{
				reopenQueueID: bookingOwnedBy(reopenOwnerID, status, time.Now()),
			}}

			w := postReopen(t, repo, reopenPath("7"), tokenFor(t, reopenOwnerID, "patient"))

			assert.Equal(t, http.StatusConflict, w.Code)
			assert.Empty(t, repo.reopenCalls)
		})
	}
}

func TestReopenUnknownBookingReturnsNotFound(t *testing.T) {
	repo := &fakeReopenRepo{rows: map[int]*patient.BookingQueue{}}

	w := postReopen(t, repo, reopenPath("7"), tokenFor(t, reopenOwnerID, "patient"))

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Empty(t, repo.reopenCalls)
}

func TestReopenRejectsMalformedQueueIDs(t *testing.T) {
	for _, id := range []string{"abc", "0", "-3"} {
		t.Run(id, func(t *testing.T) {
			repo := expiredBookingRepo(reopenOwnerID)

			w := postReopen(t, repo, reopenPath(id), tokenFor(t, reopenOwnerID, "patient"))

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Empty(t, repo.reopenCalls)
		})
	}
}

func TestReopenRequiresAuthentication(t *testing.T) {
	repo := expiredBookingRepo(reopenOwnerID)

	w := postReopen(t, repo, reopenPath("7"), "")

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Empty(t, repo.reopenCalls)
}
