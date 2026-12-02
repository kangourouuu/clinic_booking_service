# Backend fixer pass 4: expired checkout

Scope: backend/** only. No commits, no staging, no pushes. No code comments added.
Environment: macOS. Docker, Postgres, Redis, RabbitMQ and Stripe are NOT running. `rtk` is not installed, so commands ran as plain `go`.

## Items

1. Payment webhook auto-refund (`checkout.session.completed`): DONE. Booking lookup runs before publish. Non-pending (or missing) booking triggers a refund with idempotency key `refund-<event id>`, marks the event processed, returns 200 `refunded`, and does not publish. Refund failure or lookup error returns 500. Real Stripe call not exercised (Stripe not running); the refund seam is tested with a recorder.
2. booking-service `POST /v1/bookings/:id/reopen`: DONE at handler level (owner, status, 404, 400, 401, 409 slot conflict, 500). DB-level behavior BLOCKED: the conditional `expired -> pending payment` UPDATE, the `created_at` write, and a real Postgres 23505 were not executed (no Postgres).
3. Tests: DONE for pure and handler logic. BLOCKED for DB-backed cases (listed below).
4. Checkout handler pending-only rule: UNCHANGED (SKIPPED by design). Sweeper: UNCHANGED.
5. Gateway: no change needed. It already proxies `/api/v1/bookings/*path` for all methods.

## Files

- New: `cmd/payment-service/checkout_refund.go`, `cmd/payment-service/webhook_refund_test.go`
- Changed: `cmd/payment-service/webhook_handler.go`, `cmd/payment-service/main.go` (refund seam wired to `refund.New`), `cmd/payment-service/webhook_events_test.go` (router now supplies a booking lookup and refund seam)
- New: `cmd/booking-service/booking_reopen_handler.go`, `cmd/booking-service/booking_reopen_handler_test.go`
- Changed: `cmd/booking-service/routes.go` (one route), `internal/infrastructure/persistence/service_repository/booking_queue.go` (two interface methods)
- New: `internal/infrastructure/persistence/service_repository/booking_queue_reopen.go`

## Rule to test

| Business rule | Test |
|---|---|
| Paid session for expired booking: refund, no publish, event marked processed, idempotency key from event ID | `TestCompletedPaymentForExpiredBookingIsRefundedWithoutPublishing` |
| Paid session for cancelled, waiting or completed booking: refund | `TestCompletedPaymentForBookingNoLongerPendingIsRefunded` |
| Paid session for unknown booking: refund | `TestCompletedPaymentForMissingBookingIsRefunded` |
| Paid session for pending booking: publish, no refund | `TestCompletedPaymentForPendingBookingIsPublishedNotRefunded` |
| Stripe refund fails: 500, not marked processed (Stripe retries) | `TestCompletedPaymentRefundFailureReturnsRetryableErrorWithoutMarkingProcessed` |
| Lookup fails: 500, no refund | `TestCompletedPaymentLookupFailureReturnsRetryableErrorWithoutRefund` |
| Owner reopens expired booking; `created_at` moves out of sweeper cutoff | `TestReopenExpiredBookingForOwnerMovesCreatedAtForwardOutOfSweeperWindow` (fake repo, DB SQL not run) |
| Non-owner gets 403, booking untouched | `TestReopenRejectsNonOwnerWithoutTouchingBooking` |
| Pending, waiting, completed, cancelled cannot reopen: 409 | `TestReopenRejectsBookingsThatAreNotExpired` |
| Unknown id: 404 | `TestReopenUnknownBookingReturnsNotFound` |
| Non-numeric, zero, negative id: 400 | `TestReopenRejectsMalformedQueueIDs` |
| No token: 401 | `TestReopenRequiresAuthentication` |
| Slot taken (23505): 409 | `TestReopenSlotTakenByAnotherBookingReturnsConflict`, `TestSlotConflictIsOnlyUniqueViolation` (mapping only, real pgdriver error not built) |
| Status lost to a race: 409 | `TestReopenLosingStatusRaceReturnsConflict` |
| Other DB error: 500 | `TestReopenDatabaseFailureReturnsInternalError` |
| Owner and expired status checks | `TestReopenRejectionRequiresOwnerAndExpiredStatus` |

Existing webhook tests (`TestWebhook*`) still pass with the lookup and refund seam wired in.

## Verification

- `go build ./...`: pass
- `go vet ./...`: pass
- `go test -count=1 ./internal/... ./pkg/... ./cmd/...`: all packages pass
- `go test -race` on `cmd/payment-service` and `cmd/booking-service`: pass
- The command in the work context ends with `.`. That fails with `setup failed` because `backend/` has no Go files at its root. This is pre-existing and not caused by this change. Drop the `.` from the command.

## Unresolved questions

1. Known residual race (per plan): the sweeper can expire a booking after the refund check but before the consumer confirms it. That message lands in the DLQ for the reconciliation job. Not handled here.
2. A paid session with no booking row is refunded, not 500. The plan only said lookup errors are 500. Confirm this is the intended reading.
3. Reopen does not check that the appointment date is still in the future. An expired booking with a past appointment can be reopened and paid. Should reopen be blocked for past appointments?
4. `GetDetailsBookingByQueueId` (used by `GET /patient/detail_booking`) filters on `drug_receipt.queue_id` through a relation. It may return no rows for bookings without a receipt. Not verified (no Postgres). I did not use it for reopen and did not change it. Worth checking.
5. Reopen leaves `payment_status` unchanged. Confirm that is correct for expired bookings.
6. Before merge, run the DB-backed reopen path against Postgres: the conditional UPDATE, the `created_at` reset, and a real unique-violation 409.
