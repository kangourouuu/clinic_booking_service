package main

import (
	"backend/internal/domain/patient"
	persistence "backend/internal/infrastructure/persistence/service_repository"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	logrustest "github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const slotConstraintViolationText = `ERROR: duplicate key value violates unique constraint "booking_queue_active_slot_idx" (SQLSTATE 23505)`

type failingCreateRepo struct {
	persistence.BookingQueuueRepository
	err error
}

func (f failingCreateRepo) Create(context.Context, *patient.BookingQueue) error { return f.err }

type grantingLocker struct{}

func (grantingLocker) Acquire(context.Context, string, time.Duration) (string, bool, error) {
	return "token", true, nil
}

func (grantingLocker) Release(context.Context, string, string) error { return nil }

func TestCreateBookingConflictHidesDatabaseErrorFromClientAndLogsIt(t *testing.T) {
	t.Setenv("SECRET_KEY", bookingTestSecret)
	hook := logrustest.NewGlobal()
	handlers := bookingHandlers{
		bookingRepo: failingCreateRepo{err: errors.New(slotConstraintViolationText)},
		locker:      grantingLocker{},
	}
	body := `{"service_id":"7c9e6679-7425-40de-944b-e07fc1f90ae7","appointment_date":"2027-01-15T08:30:00Z","time_slot":"08:30"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/bookings", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tokenFor(t, reopenOwnerID, "patient"))
	w := httptest.NewRecorder()

	newRouter(handlers, newWebSocketUpgrader(), newHub(), newHub()).ServeHTTP(w, req)

	require.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "Slot already reserved or booking conflict")
	assert.NotContains(t, w.Body.String(), "SQLSTATE")
	assert.NotContains(t, w.Body.String(), "booking_queue_active_slot_idx")
	var logged []string
	for _, entry := range hook.AllEntries() {
		logged = append(logged, entry.Message)
	}
	assert.Contains(t, strings.Join(logged, "\n"), slotConstraintViolationText)
}
