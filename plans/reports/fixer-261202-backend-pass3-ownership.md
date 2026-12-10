# Fixer Pass 3: Checkout booking ownership

Scope: `backend/cmd/payment-service/**`. No commits, no staging.

## Fix

Checkout accepted any `booking_queue_id`. Now it verifies the booking before any Stripe session is created.

- `checkout_booking_guard.go` (new): `bookingQueueLookup` interface, `bunBookingQueueLookup` (queue_id select), `verifyCheckoutBooking`, error-to-status mapping.
- `checkout_handler.go`: calls the guard after the service_id parse, before the service lookup and Stripe call.
- `main.go`: wires `bookingLookup` from the DB client. Checkout route now `AuthMiddleware` + `RequireRole("patient")`, so staff roles get 403.

Rules:
- Caller sub not a UUID: 401.
- Queue row missing (`sql.ErrNoRows`): 404.
- Row patient_id != caller sub: 403.
- Status != `pending payment`: 409.
- Lookup error other than not-found: 500.
- Staff role (doctor, nurse, admin): 403 at the route.

Why a new query and not `GetDetailsBookingByQueueId`: that method filters on `drug_receipt.queue_id` through a relation join. A pending-payment booking has no receipt, so it likely returns no row. Not verified against Postgres. That method lives in `internal/infrastructure/persistence`, outside my ownership, so I did not change it.

## Tests (`checkout_booking_guard_test.go`)

Uses an in-memory fake holding real `BookingQueue` rows. HTTP cases go through the real router.

| Test | Business rule |
|---|---|
| `TestCheckoutOwnerOfPendingBookingPassesGuard` | Owner of a pending booking may proceed (guard returns nil) |
| `TestCheckoutOtherPatientCannotPayForBooking` | Another patient gets 403 (router) |
| `TestCheckoutGuardReturnsSentinelForWrongOwner` | Guard reports wrong owner as `errBookingNotOwned` |
| `TestCheckoutUnknownBookingQueueIsNotFound` | Missing queue row gives 404 |
| `TestCheckoutRejectsBookingAlreadyPastPendingPayment` (subtests: paid/waiting, expired, cancelled) | Non-pending booking gives 409 |
| `TestCheckoutStaffRolesAreDenied` (doctor, nurse, admin) | Only patients may check out; staff get 403 |
| `TestCheckoutNonUUIDSubCannotOwnAnyBooking` | Malformed sub gives 401, even if a booking exists |
| `TestCheckoutLookupFailureIsServerError` | DB failure gives 500, not a bypass |

Existing tests in the package (`routes_test.go`, `webhook_events_test.go`) still pass, including the unauthenticated, malformed-body, and malformed-service-ID checks.

## Verification

- `cd backend && go build ./... && go vet ./... && go test -count=1 ./cmd/payment-service/...`: all pass.
- Mutation check: disabled the owner comparison temporarily. `TestCheckoutOtherPatientCannotPayForBooking` and `TestCheckoutGuardReturnsSentinelForWrongOwner` failed. File restored, suite green.
- `gofmt -l` is clean for my files. `webhook_events_test.go` is not gofmt-formatted, pre-existing, not touched.

## Not covered

- The owner's happy path through the HTTP handler is not tested end to end. It reaches the service repo and Stripe, which need a DB and network. Only the guard is tested for the pass case.
- The bun query has no Postgres integration test.
- Mid-flight race: the status check is a read. Expiry can land between the check and the Stripe session. The webhook's atomic `ConfirmPayment` still prevents a double confirm, so the risk is limited to a session created for a just-expired booking.

## Unresolved questions

- Should `GetDetailsBookingByQueueId` be fixed in persistence (drop the `drug_receipt` filter or use LEFT JOIN semantics)? It is outside my ownership and no current caller was checked.
- Malformed sub returns 401 (identity invalid). 403 is also defensible. Confirm which one the frontend expects.
- Should the webhook also check ownership, or is the checkout guard enough?
