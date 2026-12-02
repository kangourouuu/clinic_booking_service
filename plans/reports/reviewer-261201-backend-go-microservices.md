# Review: Go backend microservices (feat/microservices-architecture vs main)

Scope: `backend/cmd/*/main.go` (6 svcs), `pkg/distributed_lock`, `pkg/idempotency`, `pkg/constants`, `internal/infrastructure/rabbitmq`, `internal/usecase/message_queue`, `service_repository/booking_queue.go`, `middleware/auth.go`, `routes.go`, `booking_queue_dto.go`, tests. Read-only.

Verification done:
- `go build ./...` OK. `go test ./pkg/... ./internal/...` pass (new tests only cover nil-client paths).
- Proved F1 + F8 with throwaway tests injected via `go test -overlay` (no repo files touched):
  - gateway middleware, no token, client headers `X-User-ID: 1111…/X-User-Role: admin` → downstream receives `1111…|admin`. With `Authorization: Bearer garbage` too → downstream still receives the spoofed `abc|admin`.
  - `NewRedisLocker((*redis.Client)(nil)).Acquire()` → `runtime error: invalid memory address or nil pointer dereference`.
- Ran gateway binary: `/api/doctor/patient/abc` proxied to medical-service (:9005) (F15).

## Summary

| # | Sev | Area | One-liner |
|---|-----|------|-----------|
| F1 | Critical | gateway + auth mw | Client-supplied `X-User-ID`/`X-User-Role` forwarded and trusted → full auth bypass incl. admin |
| F2 | Critical | booking-svc | No authn/authz on any endpoint; IDOR on history, detail, mark_complete |
| F3 | Critical | medical-svc | No authn/authz; anyone reads/writes PHI and prescriptions |
| F4 | Critical | payment-svc | Webhook accepts unsigned events when `STRIPE_WEBHOOK_SECRET` empty (compose default empty) |
| F5 | Critical | payment-svc | Checkout price comes from client body; refund endpoint unauthenticated |
| F6 | Critical | payment↔booking contract | Paid bookings never confirmed: date format mismatch → webhook 400 forever; if fixed, duplicate insert hits unique index → DLQ |
| F7 | High | payment-svc | Webhook marks event processed even when publish failed/skipped → paid booking lost; check-then-act race |
| F8 | High | booking-svc lock | Typed-nil Redis client → panic on every booking when Redis down |
| F9 | High | booking-svc WS hub | Concurrent writes to same `websocket.Conn` → gorilla panic crashes service; slow client stalls hub |
| F10 | High | rabbitmq | New AMQP connection per publish/webhook, never closed + data race on `Connection` |
| F11 | High | rabbitmq setup | DLX fallback re-declares on a closed channel → consumer never starts on brokers upgraded from main |
| F12 | High | auth-svc | Admin routes only check "authenticated", not role=admin |
| F13 | High | booking | `pending payment` rows never expire → abandoned checkout blocks doctor slot / rebooking forever |
| F14 | High | booking-svc WS/board | Patient PII (name/email/phone) broadcast to unauthenticated WS/board |
| F15 | Medium | gateway routing | `/api/doctor/patient/*` sent to medical-svc, handler lives in auth-svc → 404 |
| F16 | Medium | rabbitmq consumer | Transient errors go straight to DLQ (no retry); consumer goroutine dies on channel close w/o reconnect |
| F17 | Medium | booking queries | Board/WS use unordered, unfiltered first 50 rows of all-time bookings → stale live queue |
| F18 | Medium | medical-svc | Exam fields (doctor_id, queue_id, heart_rate, diagnosis, clinical_notes, oxygen) silently dropped |
| F19 | Medium | frontend contract | `GET /api/nurse/queues` (apiServices.getBookingQueues) now hits WS upgrade handler → 400 |
| F20 | Low | misc | queue-number collisions, uuid.Nil passes validation, migration failures silent, error leaks, shutdown order |

---

## Critical

### F1 — Header spoofing: gateway forwards client `X-User-*`; services trust them
- `backend/cmd/gateway-service/main.go:142-152` — headers only *set* when token valid; never deleted. No/invalid token → client's own `X-User-ID`/`X-User-Role` pass through to the upstream.
- `backend/internal/api/middleware/auth.go:72-87` — if no token and `X-User-ID` present, synthesizes claims `{sub, role}` from headers, no verification.
- `backend/cmd/booking-service/main.go:251,322,342` read `X-User-ID` directly.
- Scenario: `curl -H 'X-User-ID: <any>' -H 'X-User-Role: admin' https://gw/api/admin/create-doctor` → auth-svc `AuthMiddleware` accepts as admin. `GET /api/patient/profile` with victim's UUID → victim profile. Verified via overlay test (see top).
- Fix (both layers):
  ```go
  // gateway, first lines of tracingAndAuthMiddleware
  c.Request.Header.Del(constants.HeaderUserID)
  c.Request.Header.Del(constants.HeaderUserRole)
  ```
  and delete the header fallback block in `AuthMiddleware` (auth.go:72-87) — downstream already receives the original `Authorization`/cookie through the proxy and can verify the JWT itself. If header trust is kept, gate it on a shared internal secret header, not on presence.

### F2 — booking-service has zero authn/authz
- `backend/cmd/booking-service/main.go:223-441` — no `AuthMiddleware` on group.
  - `:250-253` `patient_id` taken from body first → book on behalf of anyone.
  - `:319-323` `/v1/bookings/history?patient_id=<uuid>` → any patient's history (IDOR), no header even needed.
  - `:361-373` `/patient/detail_booking?queueId=N` → enumerate all bookings.
  - `:376-402` `DELETE /nurse/mark_complete` / `/v1/queues/:id/complete` → anonymous user completes any queue entry.
- Fix: `apiGroup.Use(middleware.AuthMiddleware())` (after F1 fix); derive patient id from claims only (ignore body/query `patient_id` unless role is staff); require role nurse/doctor on mark_complete; scope detail_booking to owner or staff.

### F3 — medical-service has zero authn/authz
- `backend/cmd/medical-service/main.go:70-227` — create prescription, create exam, `GET /v1/medical/records/:patientId`, `GET /v1/prescriptions/:id` (accepts sequential queue ids at `:203-214`) all public via gateway (`gateway main.go:258-263`).
- Scenario: iterate `/api/v1/prescriptions/1..N` → every prescription + joined booking (name/email/phone). Anyone can forge prescriptions and auto-complete queues (`:91-93`).
- Fix: `apiGroup.Use(middleware.AuthMiddleware())` + role doctor for writes; records readable by owner patient or staff.

### F4 — Stripe webhook fails open without secret
- `backend/cmd/payment-service/main.go:176-189` — empty `STRIPE_WEBHOOK_SECRET` → raw `json.Unmarshal`, no signature check. `docker-compose.microservices.yml:113` defaults it to empty.
- Scenario: POST forged `checkout.session.completed` with arbitrary metadata → paid booking created without payment (once F6 fixed).
- Fix: refuse to start (or return 500 on webhook) when secret empty:
  ```go
  if webhookSecret == "" { logrus.Fatal("STRIPE_WEBHOOK_SECRET required") }
  ```
  Delete the unsigned branch.

### F5 — Client-controlled price; unauthenticated refund
- `payment-service/main.go:104-107,124` — `UnitAmount` = `req.Cost` from body (min 1000). Scenario: `cost: 1000` for a 500 000 VND service → Stripe charges 1000 VND, webhook books it as paid. `patient_id`/metadata also client-controlled, endpoint unauthenticated.
- `:231-270` — `POST /v1/payments/refund` has no auth; anyone with/guessing a `payment_intent_id` triggers refunds. `Reason` passed through unvalidated (Stripe accepts only `duplicate|fraudulent|requested_by_customer`).
- Fix: look up price server-side by `service_id` (catalog repo / DB) and ignore `cost`; take `patient_id` from verified claims; put refund behind `AuthMiddleware` + role admin (or remove the public route, call internally only).

### F6 — Payment → booking confirmation never succeeds (contract mismatch)
- Frontend `frontend/src/pages/Patient/BookingForm.jsx:143` sends `appointment_date: toISOString()` → stored as Stripe metadata (`payment-service/main.go:140`) → `WebhookCheckAndSolving` parses with `utils.ParseTime` = layout `"02/01/2006"` (`pkg/common/utils/timeParser.go:8`) → error → webhook returns 400 (`payment-service/main.go:201-204`) → Stripe retries ~3 days, never succeeds. Booking stays `pending payment` after customer paid.
- Second-order (once date parsing fixed): flow is (1) `POST /v1/bookings` inserts row `pending payment` (`booking-service/main.go:302`), (2) webhook → consumer `bqrepo.Create` inserts a **new** row `waiting` (`rabbitmq_usecase.go:237`) with same `(patient_id, service_id, appointment)` → violates `idx_prevent_duplicate_booking` (`booking_queue.go:136-138`, both statuses in predicate) → Nack → DLQ. Also webhook DTO lacks doctor_id/time_slot/payment_intent_id (`payment.go:130-143`), so even a successful insert loses the slot and the refund key.
- Fix: put `booking queue_id` into checkout metadata; consumer does `UPDATE booking_queue SET payment_status='paid', booking_status='waiting', payment_intent_id=? WHERE queue_id=? AND booking_status='pending payment'` instead of `Create`. Parse appointment with `time.RFC3339` (or drop it since row already exists).

## High

### F7 — Webhook idempotency loses events and races
- `payment-service/main.go:207-220` — publish errors ignored (`_ =`), `GetConnection`/`GetChannel` errors silently skip publish, `rabbitMQClient == nil` (RabbitMQ down at boot, `:45-48`) skips publish — yet `MarkEventProcessed` runs and 200 returned. Stripe won't retry → paid booking permanently lost.
- `:192-197` vs `:220` — check-then-mark not atomic; Stripe concurrent retries both pass `IsEventProcessed` → double publish → duplicate bookings (no unique key on payment intent).
- Fix: on any publish failure return 500 (Stripe retries) and do not mark. Make dedupe atomic: `INSERT … ON CONFLICT DO NOTHING RETURNING event_id` first; if no row returned → already processed; if publish then fails, delete the row and return 500. Better: add unique index on `booking_queue.payment_intent_id` so the consumer is idempotent regardless.

### F8 — Typed-nil Redis client → panic on every booking when Redis unavailable
- `booking-service/main.go:99-105,119` — on Redis failure `redisClient` is zero value; `NewRedisLocker(redisClient.Client)` wraps a nil `*redis.Client` in `redis.Cmdable` → interface non-nil → `lock.go:38` nil-check false → `SetNX` nil deref. Verified. gin.Recovery → 500 for every booking; the intended "bypass" never happens. Unit test `lock_test.go:12` passes untyped `nil`, masking it.
- Fix (`booking-service/main.go:119`):
  ```go
  var cmd goredis.Cmdable
  if redisClient.Client != nil { cmd = redisClient.Client }
  locker := distributed_lock.NewRedisLocker(cmd)
  ```
  Add test with `(*goredis.Client)(nil)`.

### F9 — WebSocket hub concurrent writes + head-of-line blocking
- Hub writes in `run()` (`booking-service/main.go:74`) while the handler goroutine writes to the same conn (`:195`, `:212`) without `h.mu`. Gorilla allows one concurrent writer; detection panics ("concurrent write to websocket connection"). Panic in `hub.run` goroutine is outside gin.Recovery → whole booking-service process crashes. Trigger: client sends `get_queues` while a Redis `queue:update` broadcast is in flight.
- `:72-80` — `WriteMessage` without write deadline while holding `h.mu` inside the single hub loop; one stalled client blocks all broadcasts and the unbuffered `register`/`unregister` channels → new WS handlers block forever; `broadcast` (cap 256) fills and the Redis subscriber goroutine blocks.
- Fix: per-conn send channel + writer goroutine (standard gorilla chat pattern), or minimally wrap every `conn.WriteMessage` with a per-conn mutex and `conn.SetWriteDeadline(time.Now().Add(5*time.Second))`; drop slow clients instead of blocking.

### F10 — AMQP connection leak + data race
- `rabbitmq.go:85-94` — `GetConnection` always calls `Connect()` (new TCP conn) before checking; then may dial a second. Payment webhook (`payment-service/main.go:209-213`) closes only the channel → one leaked connection per webhook. `PublishBooking` → `setupInfrastructure` → `Connect()` per call (`rabbitmq_usecase.go:40,106`), also never closed.
- `rbmq.Connection = conn` (`:81`) written from concurrent webhook goroutines without sync → data race.
- Scenario: steady webhook traffic exhausts broker `connection_max`/FDs; publishes then fail and (F7) events get marked processed anyway.
- Fix: dial once at startup, guard with `sync.Mutex`, reconnect only if `IsClosed()`:
  ```go
  func (r *RabbitMQClient) GetConnection() (*amqp.Connection, error) {
      r.mu.Lock(); defer r.mu.Unlock()
      if r.Connection != nil && !r.Connection.IsClosed() { return r.Connection, nil }
      return r.Connect()
  }
  ```
  and use `GetConnection` in `setupInfrastructure`.

### F11 — DLX fallback cannot work; consumer silently never starts after upgrade
- `rabbitmq_usecase.go:77-85` — main branch declared `booking_queue` without args (verified `git show main:…rabbitmq_usecase.go:56`). Re-declaring with DLX args → `PRECONDITION_FAILED` (406) which **closes the channel**; retry `QueueDeclare` on the same `ch` fails with channel-closed. `StartBookingConsumer` error only logged (`booking-service/main.go:130-135`) → service healthy, no consumer, bookings pile up.
- Fix: one-time migration (delete/recreate queue or use a policy `rabbitmqctl set_policy DLX "^booking_queue$" '{"dead-letter-exchange":"booking_dlx","dead-letter-routing-key":"booking.dlq"}' --apply-to queues`) and drop the fallback; or open a fresh channel before retrying. Make consumer start failure fatal (or fail `/readyz`).

### F12 — auth-service admin routes lack role check
- `auth-service/main.go:111-129` — `adminGroup.Use(middleware.AuthMiddleware())` only. Any logged-in patient (valid JWT) can `POST /api/admin/create-doctor`, `DELETE /api/admin/patient/:id`, list all patients. Same for `catalog-service/main.go:82,96-100` (create service) and `auth-service/main.go:153-154` (`/doctor/patients`, `/doctor/patient/:id` open to patients). `CasbinMiddleware` exists (`middleware/casbin.go:14`) but is wired nowhere.
- Fix: tiny `RequireRole(roles ...string)` middleware reading `claims["role"]`, applied per group (admin → admin; doctor group → doctor). Pre-existing gap in monolith, but these are new entrypoints.

### F13 — Pending bookings never expire → slots permanently blocked
- `booking-service/main.go:295-296` inserts `pending payment`; unique indexes `booking_queue.go:136-141` include `'pending payment'`. No TTL/cancel path. User abandons Stripe checkout (or F6 hits) → doctor slot + patient/service/appointment locked forever; retry returns 409.
- Fix: drop `'pending payment'` from `idx_prevent_duplicate_doctor_slot` predicate and instead reserve with an expiry (`expires_at`, condition `booking_status<>'pending payment' OR expires_at > now()` can't be in partial index → use a periodic job: `UPDATE … SET booking_status='cancelled' WHERE booking_status='pending payment' AND created_at < now()-interval '30 min'`). Handle Stripe `checkout.session.expired` webhook to cancel.

### F14 — Patient PII exposed on public WS/board
- `booking-service/main.go:35-37` `CheckOrigin: true`, no auth; `/ws/queues`, `/api/nurse/queues`, `/api/doctor/queues` (`:219-221`) push `BookingQueueResponse` incl. `patient_email`, `patient_phone_number`, `payment_intent_id`, notes (`booking_queue_dto.go:36-63`). `/v1/queues/board` (`:405-440`) same, intended for public TV.
- Fix: separate board DTO (queue_number, masked name, status, room); auth + role for nurse/doctor WS; restrict `CheckOrigin` to allowed origins.

## Medium

### F15 — Gateway route mismatch
- `gateway-service/main.go:262` routes `/api/doctor/patient/*path` → medical-svc, which has no such route; handler is `auth-service/main.go:154`. Verified gateway proxies it to :9005. Doctor "view patient" → 404.
- Fix: move `"/api/doctor/patient/*path"` into the auth route list (and add `/api/doctor/patients`, currently caught by `/api/doctor/:id` → auth, OK).

### F16 — Consumer: no retry, no reconnect
- `rabbitmq.go:297-302` Nack(requeue=false) for every error, incl. transient DB/network → DLQ with no redrive. With F11 fallback queue (no DLX) the message is dropped.
- `:291-295` goroutine returns on channel close; nothing restarts it → booking-service stops consuming after any broker blip.
- `rabbitmq_usecase.go:202` `context.Background()` with no timeout → a hung DB blocks consumer.
- Fix: distinguish permanent (unmarshal/validation → DLQ) vs transient (`Nack(false,true)` or retry header count); watch `conn.NotifyClose` and re-run `StartBookingConsumer`; `context.WithTimeout(…, 10s)`.

### F17 — Live queue shows wrong data after 50 bookings
- `GetAllBookingQueues` (`booking_queue.go:40-58`) no `ORDER BY`, no date/status filter; board/WS (`booking-service/main.go:150,188,406`) take page 1 size 50 → oldest/arbitrary 50 rows of all time. Once >50 bookings exist, today's queue disappears from board.
- Fix: dedicated repo query `WHERE appointment::date = current_date AND booking_status IN (...) ORDER BY appointment, queue_id`.

### F18 — Exam data silently dropped
- `medical-service/main.go:108-152` accepts `doctor_id, queue_id, heart_rate, oxygen_level, diagnosis, clinical_notes` but only persists vitals/temp/weight/height/bmi; returns 201. Diagnosis lost. Also `:179-188` ignores DB errors → 200 with empty records.
- Fix: map the fields onto `GeneralExamination` (add columns if missing) or reject unknown fields; check Scan errors.

### F19 — `GET /api/nurse/queues` HTTP contract broken
- Gateway sends it to booking-svc where it's a WS upgrade handler (`booking-service/main.go:220`); plain GET → upgrade fails (400). `frontend/src/services/apiServices.js:156-158` still calls it via HTTP (only WS used by NurseDashboard today, so latent).
- Fix: serve JSON on non-upgrade requests (`if !websocket.IsWebSocketUpgrade(c.Request) { c.JSON(...) ; return }`) or remove the dead client fn.

## Low

- `booking-service/main.go:278` queue number `A-<unix%900+100>` — same second ⇒ same number; repeats every 15 min. Use DB sequence / per-day count.
- `rabbitmq_usecase.go:163` `PatientId.String()==""` never true; `uuid.Nil` passes. Use `== uuid.Nil`.
- `booking_queue.go:144-148` unique-index creation failure only warned → anti-double-booking guard silently absent if legacy duplicates exist. Fail startup or alert.
- `booking-service/main.go:260-263` Redis error reported as 409 "slot being booked"; lock key with empty doctor_id/time_slot serializes all such bookings per day.
- `gateway-service/main.go:103`, payment `:155,181,260`, booking `:303` — internal URLs / raw errors returned to clients.
- Shutdown: booking-svc `cancel()` deferred until after `srv.Shutdown` (`:121-122,462`), hijacked WS conns not closed, AMQP conns never closed; in-flight message gets redelivered → duplicate insert (ties to F7 idempotency fix).
- `payment-service/main.go:213` `defer CloseChannel` inside handler ok, but connection not closed (F10).
- Lock itself (`lock.go`) is correct: SETNX+TTL, per-acquire uuid token, Lua compare-and-del release. 15 s TTL fine for single insert.

## Out of strict scope but noticed
- `AllowCORS` (`middleware/auth.go:186-194`, pre-existing): `continue` when `origin == allowed` makes `isAllowed` always false → no cross-origin origin ever allowed. Only matters if frontend origin ≠ gateway origin (e.g. Vercel).
- `docker-compose.microservices.yml` hardcodes DB password and a default `SECRET_KEY`.

## Unresolved questions
1. Is header trust (F1) meant for service-to-service calls? If yes, need an internal-only shared secret / mTLS — which?
2. Intended booking/payment flow: reserve-then-pay (update row) or pay-then-create? F6/F13 fix depends on it.
3. stripe-go v82 `webhook.ConstructEvent` rejects events whose `api_version` ≠ library's pinned version — is the Stripe webhook endpoint pinned to the matching API version? If not, all signed webhooks 400 (use `ConstructEventWithOptions{IgnoreAPIVersionMismatch: true}` if needed).
4. Should `/v1/queues/board` be public (TV)? Determines F14 DTO shape.
5. Is the monolith `cmd/main.go` still deployed alongside? Its old consumer on the same `booking_queue` would compete with the new one.
