package main

import (
	persistence "backend/internal/infrastructure/persistence/service_repository"
	"backend/pkg/constants"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestReopenSlotTakenByAnotherBookingReturnsConflict(t *testing.T) {
	repo := expiredBookingRepo(reopenOwnerID)
	repo.reopenErr = fmt.Errorf("update booking: %w", sqlStateError(pgUniqueViolation))

	w := postReopen(t, repo, reopenPath("7"), tokenFor(t, reopenOwnerID, "patient"))

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "no longer available")
}

func TestReopenLosingStatusRaceReturnsConflict(t *testing.T) {
	repo := expiredBookingRepo(reopenOwnerID)
	repo.reopenErr = persistence.ErrBookingNotExpired

	w := postReopen(t, repo, reopenPath("7"), tokenFor(t, reopenOwnerID, "patient"))

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestReopenDatabaseFailureReturnsInternalError(t *testing.T) {
	repo := expiredBookingRepo(reopenOwnerID)
	repo.reopenErr = errors.New("connection reset")

	w := postReopen(t, repo, reopenPath("7"), tokenFor(t, reopenOwnerID, "patient"))

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestSlotConflictIsOnlyUniqueViolation(t *testing.T) {
	assert.True(t, isSlotConflict(sqlStateError(pgUniqueViolation)))
	assert.True(t, isSlotConflict(fmt.Errorf("wrapped: %w", sqlStateError(pgUniqueViolation))))
	assert.False(t, isSlotConflict(sqlStateError("23503")))
	assert.False(t, isSlotConflict(errors.New("connection reset")))
	assert.False(t, isSlotConflict(nil))
}

func TestReopenRejectionRequiresOwnerAndExpiredStatus(t *testing.T) {
	now := time.Now()
	owner := uuid.MustParse(reopenOwnerID)
	status, _ := reopenRejection(bookingOwnedBy(reopenOwnerID, constants.BookingStatusExpired, now), owner, now)
	assert.Equal(t, 0, status)

	status, _ = reopenRejection(bookingOwnedBy(reopenOwnerID, constants.BookingStatusExpired, now), uuid.MustParse(reopenOtherID), now)
	assert.Equal(t, http.StatusForbidden, status)
}
