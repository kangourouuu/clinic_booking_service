# Pass 4 Frontend Fix Report: Expired Checkout

## Status Summary

| Item | Status | Summary |
|---|---|---|
| 1. Booking history `Continue payment` action for `expired` bookings | DONE | Added booking status column and `Continue payment` button rendered only when `booking_status === 'expired'` and `queue_id > 0` in `frontend/src/pages/Patient/BookingHistory.jsx` and `frontend/src/pages/Patient/booking-history-table.jsx`. |
| 2. Action flow (`reopen` -> `checkout` -> redirect) | DONE | Added `reopenBooking` (`POST /v1/bookings/:id/reopen`) and `createPaymentCheckout` (`POST /v1/payments/checkout`) in `frontend/src/services/patient-api.js`, orchestrated by `continueExpiredBookingPayment` in `frontend/src/utils/continue-payment.js` with `booking_queue_id` and Stripe URL redirect. |
| 3. Handle `409` with clear message | DONE | Added `CONFLICT_MESSAGE` (`This slot or booking is no longer available. Please book a new appointment.`) displayed via toast and an inline banner with a `Book again` link to `/patient/service-registration`, plus silent history refresh when booking status changed. |
| 4. Payment success page copy | DONE | Updated `frontend/src/pages/Payment/PaymentSuccess.jsx` and `frontend/src/utils/payment-success-copy.js` to display `Payment received. If your booking could not be confirmed, you will be refunded automatically.` without claiming the booking is confirmed. |
| 5. Do not change other flows | DONE | Other booking/payment flows left unchanged. Normalized history response parsing in `BookingHistory.jsx` so both slice (`data: [...]`) and legacy paginated (`data: { Data, Pagination }`) shapes work. |
| End-to-end verification against live services | SKIPPED | Environment: macOS with Docker, Postgres, Redis, RabbitMQ, and Stripe not running. Only unit tests (`node --test`), `npm run build`, and `npm run lint` ran locally. |

## Verification

- `cd frontend && node --test src/utils/*.test.js`: 10/10 passed.
- `cd frontend && npm run build`: exited 0.
- `cd frontend && npm run lint`: exited 0 (`--max-warnings 0`, no rules disabled).

## Rule-to-Test Table

| Business Rule / Edge Case | Test Name | File |
|---|---|---|
| Only `expired` bookings with positive integer `queue_id` show/allow `Continue payment` (rejects `pending payment`, `waiting`, `in progress`, `completed`, `cancelled`, `created drug receipt`, `null`, `0`, `-1`) | `continue payment eligibility allows only expired bookings with positive integer queue_id` | `frontend/src/utils/continue-payment.test.js` |
| Happy path: calls `POST /v1/bookings/:id/reopen` first, then `POST /v1/payments/checkout` with `booking_queue_id` and fresh `idempotency_key`, then redirects to `checkout_url` | `continueExpiredBookingPayment reopens booking, creates checkout with booking_queue_id, and redirects` | `frontend/src/utils/continue-payment.test.js` |
| Non-expired booking rejected client-side before calling `reopen` or `checkout` | `continueExpiredBookingPayment rejects non-expired booking before calling APIs` | `frontend/src/utils/continue-payment.test.js` |
| `409` on `reopen` (slot conflict or wrong status) skips checkout/redirect and surfaces clear book-again message | `continueExpiredBookingPayment surfaces 409 slot or status conflict clearly and skips checkout` | `frontend/src/utils/continue-payment.test.js` |
| `403` non-owner and `404` unknown booking stop before checkout/redirect and preserve error message | `continueExpiredBookingPayment handles 403 non-owner and 404 unknown booking without checkout` | `frontend/src/utils/continue-payment.test.js` |
| `409` from checkout or missing `checkout_url` marks `reopened: true` and skips redirect | `continueExpiredBookingPayment marks reopened true when checkout fails with 409 or missing URL` | `frontend/src/utils/continue-payment.test.js` |
| Checkout payload prefers reopened fields over history booking fields and falls back to user profile | `buildReopenCheckoutPayload falls back from reopened fields to booking then user` | `frontend/src/utils/continue-payment.test.js` |
| History parser handles Go microservice slice, legacy pagination wrapper, and empty/null boundaries | `history response normalization handles microservice slice, legacy pagination, and empty boundaries` | `frontend/src/utils/payment-success-copy.test.js` |
| Status badge mapping handles known, unknown, and empty booking statuses | `status meta handles known, unknown, and empty statuses` | `frontend/src/utils/payment-success-copy.test.js` |
| Payment success page uses required refund-aware copy and makes no booking-confirmed claims | `payment success copy states payment received and automatic refund without claiming booking confirmed` | `frontend/src/utils/payment-success-copy.test.js` |

## Unresolved Questions

1. **`service_id` availability for checkout after reopen:** `backend/cmd/payment-service/checkout_handler.go` currently requires `service_id` as a valid UUID (`uuid.Parse(req.ServiceID)`), while `BookingQueueResponse` in `backend/internal/domain/dto/queue/booking_queue_dto.go` (returned by `GET /v1/bookings/history`) does not currently include `service_id`. The frontend forwards `reopened?.service_id || booking?.service_id`. Does the parallel `POST /v1/bookings/:id/reopen` handler return `service_id` in its `data` object (e.g. `*patient.BookingQueue`), or will `BookingQueueResponse` also expose `service_id`?
2. **React component DOM rendering tests:** `frontend/package.json` has no DOM/React testing library (`vitest`, `jsdom`, `@testing-library/react`), so pure flow/state/copy logic was tested under Node's built-in test runner while JSX rendering was verified via `vite build` and `eslint`.
