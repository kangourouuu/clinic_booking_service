# Backend Fixer Pass 6: Deadline Cleanup

Status: DONE (items 1–4). Item 5 is documentation only (below).
Environment: Docker, Postgres, Redis, RabbitMQ and Stripe are NOT running. No Postgres-backed test was executed.

## Changes
- Sweeper honors deadline: `ExpireStalePendingBookings(ctx, now)` expires when `COALESCE(payment_deadline, created_at + 30m) < now`. Signature types unchanged, parameter renamed `createdBefore` → `now`. `PendingPaymentTTL` moved to persistence. `pending_expiry.go` passes `now`. Loop shape unchanged.
- Stripe failure after claim: `ReleasePaymentDeadline` runs `UPDATE ... SET payment_deadline = NULL WHERE queue_id = ? AND payment_deadline = ?`. Only when this request claimed the deadline. Release uses `context.WithoutCancel`. Error is logged; handler still returns 500.
- Split `cmd/booking-service/booking_reopen_handler_test.go` (216 lines) into `booking_reopen_handler_test.go` (169) and `booking_reopen_conflict_test.go` (60). All 11 tests kept.
- 31-minute window unchanged.

## Rule-to-test table
| Rule | Test | Run? |
|---|---|---|
| Live deadline survives past 30 min | `TestExpireStalePendingBookingsHonorsPaymentDeadline/live_deadline_survives_past_thirty_minutes` (`persistence/service_repository/booking_queue_expiry_test.go`) | SKIPPED: needs `TEST_DATABASE_URL` |
| Passed deadline expires | same, `passed_deadline_expires` | SKIPPED: needs Postgres |
| No deadline expires at 30 min | same, `no_deadline_expires_at_thirty_minutes` | SKIPPED: needs Postgres |
| No deadline inside 30 min survives | same, `no_deadline_inside_thirty_minutes_survives` | SKIPPED: needs Postgres |
| Stripe failure clears claim; next checkout claims fresh deadline | `TestCheckoutStripeFailureReleasesClaimedDeadline` | PASS |
| Failure on reused deadline does not clear another request's claim | `TestCheckoutStripeFailureOnReusedDeadlineKeepsStoredDeadline` | PASS |
| Reopen sweeper-window reset still holds after the rename | `TestReopenExpiredBookingForOwnerMovesCreatedAtForwardOutOfSweeperWindow` | PASS |
| Window stays ≥ 30 min | `TestCheckoutPaymentWindowKeepsMarginAboveStripeMinimum` | PASS |

The Stripe-failure tests fail on the old behavior. Without the release, the stored deadline stays non-nil, so the `Nil` assertion fails.

## Verification
- `cd backend && go build ./... && go vet ./... && go test -count=1 ./internal/... ./pkg/... ./cmd/...`: exit 0. `gofmt` clean on touched files.
- The SQL in `ExpireStalePendingBookings` and `ReleasePaymentDeadline` compiles but is not executed against Postgres. Those two are the main unverified parts.

## Item 5 (known gap, not fixed)
A late `checkout.session.expired` for an old session can expire a reopened booking. The reopen path clears `payment_deadline` and resets `created_at`, but an old session's expiry event still matches the booking by queue ID.

## Unresolved questions
- Run the new Postgres test once with `TEST_DATABASE_URL` set. It creates and deletes its own rows, but the sweeper affects any pending row in that DB that matches the rule.
- Confirm the `ReleasePaymentDeadline` equality on `payment_deadline` holds at microsecond precision on the real driver. The stored value is read back from the DB before release, so it should.
- Residual race: two concurrent checkouts. Request A claims and calls Stripe. Request B reuses the deadline. If A's Stripe call fails and releases, B's session exists with a deadline that is no longer stored. Its payment will be refunded by the webhook (NULL deadline), which is safe but worth knowing.
