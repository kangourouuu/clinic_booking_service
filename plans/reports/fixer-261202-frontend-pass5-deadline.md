# Pass 5 Frontend Fix Report: Deadline-Based Checkout

Scope: `frontend/**` only. No backend files edited. No commits, staging, or pushes. No code comments added.
Environment: macOS; Docker, Postgres, Redis, RabbitMQ, and Stripe are not running.

## Items

| Item | Status | Summary |
|---|---|---|
| 1. Remove `Date.now()` idempotency key in continue-payment and checkout call | DONE | Removed `Date.now()` and `idempotency_key` from `buildReopenCheckoutPayload` / `continueExpiredBookingPayment` in `frontend/src/utils/continue-payment.js` and from `handleBookingAndPayment` in `frontend/src/pages/Patient/BookingForm.jsx`. Retained `service_id` and patient/appointment metadata fields alongside `booking_queue_id` because `backend/cmd/payment-service/checkout_handler.go` still requires `service_id` (`uuid.Parse`). |
| 2. Disable "Continue payment" while in flight so double-clicks send one request | DONE | Added single-flight runner `createContinuePaymentRunner` in `frontend/src/utils/continue-payment-runner.js` wired via `useRef` in `frontend/src/pages/Patient/BookingHistory.jsx` (paired with `reopeningId !== null` button disabling in `frontend/src/pages/Patient/booking-history-table.jsx`, `pageshow` bfcache reset, and a `submittingRef` guard in `BookingForm.jsx`). |
| 3. Checkout 409 after reopen: show closed-window copy and refresh booking history | DONE | Added `PAYMENT_WINDOW_CLOSED_MESSAGE` (`Your payment window has closed. Please try again.`) in `frontend/src/utils/continue-payment.js` when `reopened === true` and status is `409`. `createContinuePaymentRunner` calls `refreshBookings` (`fetchBookings({ silent: true })`) and omits the `Book again` link (`showBookAgain: false`) on post-reopen checkout 409s. |
| 4. Keep existing 409 copy for reopen conflicts | DONE | `reopenBooking` 409 errors (`reopened === false`) continue to return `CONFLICT_MESSAGE` (`This slot or booking is no longer available. Please book a new appointment.`) with `showBookAgain: true` and silent history refresh. |
| Live E2E checkout/reopen verification | SKIPPED | Docker, Postgres, Redis, RabbitMQ, and Stripe are not running in this environment. |

## Verification

- `cd frontend && node --test src/utils/*.test.js`: 14/14 passed.
- `cd frontend && npm run build`: exited 0.
- `cd frontend && npm run lint`: exited 0 (`eslint . --max-warnings 0`, no rules disabled).

## Rule-to-Test Table

| Business Rule / Edge Case | Test Name | File |
|---|---|---|
| Continue-payment checkout payload omits `idempotency_key` and sends `booking_queue_id` | `continueExpiredBookingPayment reopens booking, creates checkout with booking_queue_id, and redirects` | `frontend/src/utils/continue-payment.test.js` |
| `buildReopenCheckoutPayload` merges reopened/booking/user fields without `idempotency_key` | `buildReopenCheckoutPayload falls back from reopened fields to booking then user without idempotency_key` | `frontend/src/utils/payment-success-copy.test.js` |
| Double-clicks while request is in flight send only one `reopen` and one `checkout` request; remains locked after redirect until `reset` | `continue payment runner ignores double-clicks while request is in flight and stays locked on redirect` | `frontend/src/utils/continue-payment-runner.test.js` |
| Checkout 409 after reopen returns `"Your payment window has closed. Please try again."`, refreshes history, sets `showBookAgain: false`, and unlocks | `continue payment runner on checkout 409 after reopen shows payment window closed copy, refreshes history, and unlocks` | `frontend/src/utils/continue-payment-runner.test.js` |
| Checkout 409 (`reopened: true`) throws `PAYMENT_WINDOW_CLOSED_MESSAGE` | `continueExpiredBookingPayment marks reopened true and shows closed window copy when checkout fails with 409 or missing URL` | `frontend/src/utils/continue-payment.test.js` |
| Reopen 409 conflict preserves `CONFLICT_MESSAGE`, sets `showBookAgain: true`, refreshes history, and skips checkout | `continue payment runner keeps reopen 409 conflict copy with book again and refreshes history` / `continueExpiredBookingPayment surfaces 409 slot or status conflict clearly and skips checkout` | `frontend/src/utils/continue-payment-runner.test.js` / `frontend/src/utils/continue-payment.test.js` |
| Reopen 403/404 errors unlock runner without refreshing history and skip checkout | `continue payment runner unlocks without refreshing on 403/404 reopen errors` / `continueExpiredBookingPayment handles 403 non-owner and 404 unknown booking without checkout` | `frontend/src/utils/continue-payment-runner.test.js` / `frontend/src/utils/continue-payment.test.js` |

## Unresolved Questions

1. **Checkout payload fields vs `booking_queue_id`:** Verified against `backend/cmd/payment-service/checkout_handler.go`: backend Pass 5 removed `IdempotencyKey` from `checkoutRequest` while keeping `booking_queue_id`, `service_id` (required via `uuid.Parse`), `patient_name`, `patient_email`, `patient_phone`, and `appointment_date`. Both `buildReopenCheckoutPayload` and `BookingForm.jsx` now send those exact 6 fields without `idempotency_key` or `Date.now()`. If a future change derives `service_id` and metadata from `booking_queue` on the server, the frontend can drop them too.
2. **React DOM rendering tests:** `frontend/package.json` does not include `@testing-library/react` or `jsdom`, so JSX components (`BookingHistory.jsx`, `BookingForm.jsx`) are verified via `npm run build` and `npm run lint`, while the pure flow and single-flight concurrency logic are unit-tested under `node --test`.
