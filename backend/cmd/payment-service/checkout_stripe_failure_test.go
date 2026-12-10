package main

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v82"
)

func TestCheckoutStripeFailureReleasesClaimedDeadline(t *testing.T) {
	lookup := openPendingBooking()
	sessions := &recordingSessions{err: errors.New("stripe unavailable")}
	body := checkoutRequestBody("")

	first := postCheckoutSession(t, lookup, sessions, body)

	require.Equal(t, http.StatusInternalServerError, first.Code)
	assert.Nil(t, lookup.rows[checkoutQueueID].PaymentDeadline, "a failed Stripe call must not leave a deadline that blocks the next checkout")

	sessions.err = nil
	second := postCheckoutSession(t, lookup, sessions, body)

	require.Equal(t, http.StatusOK, second.Code)
	require.Len(t, sessions.params, 2)
	stored := lookup.rows[checkoutQueueID].PaymentDeadline
	require.NotNil(t, stored)
	assert.Equal(t, stored.Unix(), stripe.Int64Value(sessions.params[1].ExpiresAt))
	assert.GreaterOrEqual(t, stripe.Int64Value(sessions.params[1].ExpiresAt), stripe.Int64Value(sessions.params[0].ExpiresAt))
}

func TestCheckoutStripeFailureOnReusedDeadlineKeepsStoredDeadline(t *testing.T) {
	lookup := openPendingBooking()
	sessions := &recordingSessions{}
	body := checkoutRequestBody("")

	first := postCheckoutSession(t, lookup, sessions, body)
	claimed := lookup.rows[checkoutQueueID].PaymentDeadline
	sessions.err = errors.New("stripe unavailable")
	second := postCheckoutSession(t, lookup, sessions, body)

	require.Equal(t, http.StatusOK, first.Code)
	require.Equal(t, http.StatusInternalServerError, second.Code)
	assert.Equal(t, claimed, lookup.rows[checkoutQueueID].PaymentDeadline, "a request that reused the deadline must not clear the deadline another request claimed")
}
