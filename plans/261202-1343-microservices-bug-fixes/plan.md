# Microservices Bug Fixes (feat/microservices-architecture)

Source: reviewer reports in `plans/reports/reviewer-261201-*.md`.
Scope: microservices only. Monolith (`backend/cmd/main.go`, `backend/internal/api/payment_handler/`) is out of scope, except where a shared package must change.
Rules: no code comments, kebab-case file names, files under 200 lines, no commits, no pushes.

## Ownership (no overlapping edits)

| Agent | Model | Owns |
|---|---|---|
| backend-fixer | claude-haiku-5-5 | `backend/**` |
| infra-fixer | Antigravity (default model) | `frontend/**`, `helm/**`, `docker-compose.microservices.yml`, `.github/workflows/ci.yml`, `.env.example`, `render.yaml`, `.gitignore`, `backend/Dockerfile.prod` |

## Backend passes

Pass 1 (now): Round 0 backend part, Round 1, Round 2, Round 12.
Pass 2 (after pass 1 is verified): Round 3.

## Round 0: Remove committed secrets
- `backend/config/config.production.yaml`: remove the literal Postgres password. Read it from env.
- `backend/internal/infrastructure/persistence/staff_repository/admin_repository.go:44`: delete the line that logs the password.
- `render.yaml`: `REDIS_URL` and `RABBITMQ_URL` become `sync: false`, so the values come from the Render dashboard (infra-fixer).
- `helm/clinic/values.yaml`: no default password or JWT key (infra-fixer).

## Round 1: Security
1. Gateway deletes incoming `X-User-ID` and `X-User-Role` headers before it sets its own (`backend/cmd/gateway-service/main.go` around line 142).
2. Delete the header-trust fallback in `backend/internal/api/middleware/auth.go` lines 72-87.
3. Add `RequireRole(roles ...string)` middleware. Apply `admin` to admin routes in auth-service and to create-service in catalog-service. Apply `doctor` to doctor writes in medical-service.
4. booking-service: apply `AuthMiddleware` to the API group. Take `patient_id` from claims, not from the body or query. Require nurse or doctor for mark-complete. Scope `detail_booking` to the owner or staff.
5. medical-service: apply `AuthMiddleware`. Doctor role for writes. Records readable by the owner or staff. Prescription lookup scoped the same way.
6. payment-service webhook: if `STRIPE_WEBHOOK_SECRET` is empty, refuse to start. Remove the unsigned branch.
7. payment-service checkout: look up the price server-side by `service_id`. Ignore `cost` from the body. Take `patient_id` from claims.
8. payment-service refund route: `AuthMiddleware` plus `admin` role.
9. Queue board and public WebSocket send only a masked DTO: queue number, masked name, status, room. No email, phone, notes or payment intent ID. Nurse and doctor detail stays behind auth.
10. WebSocket `CheckOrigin`: allow only origins from an env list.

## Round 2: Boot
1. `backend/pkg/db_init/app_init.go`: if `DATABASE_URL` is set, use it. Otherwise fall back to Viper.
2. `backend/pkg/config/config_loader.go` lines 29-37: return the errors. Do not discard them.
3. Health: all services keep `/healthz` and `/readyz`. Gateway keeps them too.

## Round 12: Redis lock
- `backend/cmd/booking-service/main.go` around line 119: pass a nil `goredis.Cmdable` when Redis is down, not a typed-nil `*redis.Client`. Add a test that uses `(*goredis.Client)(nil)`.

## Round 3: Booking and payment flow (pass 2)
1. Checkout metadata carries `booking_queue_id`. Webhook parses the date with RFC3339 or drops the date. The consumer runs `UPDATE booking_queue SET payment_status='paid', booking_status='waiting', payment_intent_id=? WHERE queue_id=? AND booking_status='pending payment'` instead of inserting.
2. Webhook returns 500 when publish fails. It marks the event processed only after a successful publish. Dedupe is atomic, using `INSERT ... ON CONFLICT DO NOTHING`. Add a unique index on `payment_intent_id`.
3. Unpaid bookings expire after 30 minutes. Handle `checkout.session.expired`.
4. RabbitMQ: one shared connection, guarded by a mutex, reconnect only when closed. Use it in setup and publish.
5. Consumer: retry transient errors. Reconnect when the connection closes. Use a context timeout. Start failure is fatal.
6. Remove the DLX fallback that re-declares the queue. Document the one-time policy migration.
7. Fix `PatientId.String()==""` to `== uuid.Nil`.
8. WebSocket hub: one writer goroutine per connection with a write deadline. Drop slow clients.

## Round 4: Frontend, infra, CI (infra-fixer)
- Frontend calls go to `/v1/*` routes. Dead calls are removed. Missing gateway routes are added.
- `BookingForm`: send times with `+07:00`. Remove the silent fallback service.
- Frontend WebSocket URL uses the page protocol. Remove the `?token=` query parameter.
- Cookie: `Secure` only on https. Fix the 401 redirect.
- Exam save errors are shown, not swallowed.
- `AnalyticsDashboard`: label the data as sample data until a real API exists.
- `frontend/package.json` lint script: drop `--ext`.
- Helm: `DATABASE_URL` from a Secret. Health paths `/healthz` and `/readyz`. Non-root `runAsUser: 10001`. Fix the Ingress so the frontend is reachable. Stripe `FRONTEND_URL` is the public URL. Replicas guarded by HPA. Pinned image tags. Probes and PVCs for Postgres, Redis and RabbitMQ.
- Dockerfiles: numeric `USER 10001`.
- Compose: `CLOUDINARY_URL` for auth-service. Frontend depends on the gateway.
- CI: add a frontend build and lint job, `helm lint`, and `go test -race`.

## Verification gate (lead runs these after each pass)
- `cd backend && go build ./... && go vet ./... && go test ./internal/... ./pkg/...`
- `cd frontend && npm run build && npm run lint`
- `helm lint helm/clinic && helm template t helm/clinic`
- Docker is not installed on the host. Compose validation is skipped and reported as skipped.
- Integration tests need Postgres and are reported as not run.

## Testing rule (all agents)
- Tests must cover business logic and edge cases, not line coverage.
- Each fix gets tests for: the happy path, the rejected input (wrong role, bad signature, empty secret, client-supplied header or price), the boundary (empty, nil, zero, max, expired), and the failure path (Redis down, DB error, publish failure).
- Assert on behavior: returned status, stored state, what was published. Do not assert only that code runs.
- No mocks that hide the logic under test. If a dependency is needed and unavailable (Postgres), test the pure logic and say so in the report.
- A test that passes on the unfixed code is not a test of the fix. Check that the new test fails against the old behavior when practical.

## Pass 1 result (verified by lead, 2026-12-02)
- Backend build, vet, unit tests (incl. -race on key packages) pass. Frontend build passes. Helm lint and template pass.
- Frontend lint runs but reports 513 problems (507 errors, mostly no-unused-vars). Not fixed yet.
- Backend items still open, owned by backend: gateway `/api/doctor/patient/*path` still routed to medical (gateway-service main.go:265); `GET /api/v1/catalog/services/:id` missing; `AllowCORS` `continue` bug (middleware/auth.go:171).
- Cross-area requirements from pass 1: compose and helm must set `STRIPE_WEBHOOK_SECRET` (payment exits without it) and `ALLOWED_ORIGINS` for booking-service. Frontend already sends `booking_queue_id` in checkout metadata; backend must read it.

## Pass 2 (backend)
- Round 3 (all items), using `booking_queue_id` from checkout metadata.
- Backend cross-area items above.
- Same testing rule.

## Pass 2 (infra-frontend)
- Frontend lint: clear the 507 errors without disabling rules globally. Remove unused variables and imports. Fix hook deps only where the fix is correct. Then `npm run lint` must exit 0.
- Compose and helm: wire `STRIPE_WEBHOOK_SECRET` (from Secret) and `ALLOWED_ORIGINS`. Do not default them to empty in a way that crash-loops silently; say so in the report.
- Remove or update `frontend/src/hooks/useQueries.js` if nothing imports it.

## Pass 4: expired checkout (decided by user, 2026-12-02)

Scenario 1, pays on an expired booking (session still open, booking already expired): automatic refund.
Scenario 2, returns after expiry and continues paying: system creates a fresh checkout session for the same booking, after re-reserving the slot.
Cleanup of pending bookings: user will build a reconciliation job. Do NOT build a new sweeper or reconciliation. Leave the existing expiry sweeper unchanged.

### Backend (backend-fixer, owns backend/**)
1. payment-service webhook, `checkout.session.completed`: before publishing, look up the booking with the existing `bookingQueueLookup`. If the status is not `pending payment` (expired, cancelled, or already paid), refund automatically:
   - Refund the session's PaymentIntent with `stripe.RefundParams` and an idempotency key derived from the event ID.
   - Mark the event processed and return 200.
   - If the Stripe refund fails, return 500 so Stripe retries.
   - Do not publish to RabbitMQ in this case.
   - If the lookup itself errors, return 500.
   - Known residual race: the sweeper can expire the booking after this check but before the consumer confirms it. That message lands in the DLQ. The user's reconciliation handles it. Report this in the final message.
2. booking-service: add `POST /v1/bookings/:id/reopen` for the owning patient only:
   - Only from `expired` to `pending payment`.
   - Set `created_at = now()` so the sweeper does not expire it again immediately.
   - A slot or duplicate conflict (unique index violation, Postgres 23505) returns 409.
   - Non-owner returns 403 (or 404 if the booking is not found).
   - Wrong status returns 409.
   - Tests: happy path, non-owner, non-expired status (pending, waiting, completed), slot taken by another booking, unknown id, and the sweeper window reset (`created_at` moved forward).
3. Tests must follow the Testing rule in this plan. Name the business rule each test covers in the report.
4. Do not change the checkout handler's pending-only rule. Reopen runs before checkout.

### Frontend (infra-fixer, owns frontend/**)
1. Booking history: show a "Continue payment" action for `expired` bookings.
2. Action flow: call `POST /v1/bookings/:id/reopen`, then the existing checkout with `booking_queue_id`, then redirect to the returned Stripe URL.
3. Handle 409 with a clear message: the slot or booking is no longer available, and the patient should book again.
4. Payment success page: copy says "Payment received. If your booking could not be confirmed, you will be refunded automatically." Do not claim the booking is confirmed.
5. Do not change other flows.

## Pass 5: deadline-based checkout (approved by user, 2026-12-02)

Replaces the client idempotency key and the reservation-time expiry. Stripe requires `expires_at` to be at least 30 minutes after session creation, so the deadline is set at checkout, not at reservation.

### Backend (owns backend/**)
1. Add nullable column `payment_deadline TIMESTAMPTZ` to `booking_queue` (`ALTER TABLE ... ADD COLUMN IF NOT EXISTS`). Add the field to the domain struct.
2. Checkout (`cmd/payment-service/checkout_handler.go`):
   - Ignore any client `idempotency_key`. Remove the field from the request.
   - Atomically claim the deadline: `UPDATE booking_queue SET payment_deadline = now() + 30 min WHERE queue_id = ? AND booking_status = 'pending payment' AND payment_deadline IS NULL RETURNING payment_deadline`.
   - If no row was claimed and the stored deadline is still in the future, reuse it. This makes a double-click or retry send identical parameters.
   - If the stored deadline has passed: 409, the patient must reopen.
   - Stripe `ExpiresAt` = stored `payment_deadline`.
   - Stripe `IdempotencyKey` = `checkout:{queue_id}:{payment_deadline unix}`.
   - Tests: first call claims the deadline; second call within the window reuses it with identical params; call after the deadline returns 409; non-pending returns 409; the key is server-derived and ignores the client value.
3. Webhook `checkout.session.completed`: confirm only if the booking is `pending payment` AND `event.created <= payment_deadline`. Otherwise refund (idempotency key stays `refund-<event id>`). A NULL deadline means refund. Tests: paid before the deadline confirms; paid after the deadline refunds; NULL deadline refunds.
4. Reopen (`POST /v1/bookings/:id/reopen`): on success also set `payment_deadline = NULL`. Reject when the appointment is in the past (409). Tests: past appointment rejected; future appointment reopens and clears the deadline.
5. Do not change the sweeper or any other flow.

### Frontend (owns frontend/**)
1. Remove the `Date.now()` idempotency key in the continue-payment flow and in the checkout call. Send only `booking_queue_id`.
2. Disable the "Continue payment" button while a request is in flight, so double-clicks send one request.
3. Checkout 409 after reopen: show "Your payment window has closed. Please try again." and refresh the booking history.
4. Keep the existing 409 copy for reopen conflicts.

## Pass 6 (backend, small)
1. Cleanup job honors the payment deadline. `ExpireStalePendingBookings` expires a pending booking when `COALESCE(payment_deadline, created_at + 30 min) < now`. Keep the existing function signature and the sweeper loop shape. Test: booking with a live deadline survives past 30 min; booking with a passed deadline expires; booking without a deadline expires at 30 min.
2. Stripe failure after the deadline claim clears the claim: `UPDATE ... SET payment_deadline = NULL WHERE queue_id = ? AND payment_deadline = ?`, then return the error. Test: after a Stripe failure, the next checkout claims a fresh deadline (not the stale one).
3. Split `cmd/booking-service/booking_reopen_handler_test.go` (216 lines) into two files under 200 lines each. No test is removed.
4. Keep the 31-minute window (Stripe needs at least 30 minutes after session creation). Do not change it.
5. Document, do not fix: a late `checkout.session.expired` for an old session can expire a reopened booking. Put it in the report as a known gap.
