package main

import (
	"backend/pkg/constants"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestReopenRejectsAppointmentThatAlreadyPassed(t *testing.T) {
	repo := expiredBookingRepo(reopenOwnerID)
	repo.rows[reopenQueueID].AppointmentDate = time.Now().Add(-time.Hour)

	w := postReopen(t, repo, reopenPath("7"), tokenFor(t, reopenOwnerID, "patient"))

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "already passed")
	assert.Empty(t, repo.reopenCalls)
}

func TestReopenRejectsAppointmentStartingNow(t *testing.T) {
	now := time.Now()
	bq := bookingOwnedBy(reopenOwnerID, constants.BookingStatusExpired, now.Add(-2*time.Hour))
	bq.AppointmentDate = now

	status, _ := reopenRejection(bq, uuid.MustParse(reopenOwnerID), now)

	assert.Equal(t, http.StatusConflict, status)
}
