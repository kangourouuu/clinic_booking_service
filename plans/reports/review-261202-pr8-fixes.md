# Review: PR #8 (feat/microservices-architecture -> main) @ 731dde5

Scope: backend security + payment flow, render.yaml deploy, helm, compose, CI. Read-only review.
Local: `go build ./...`, `go vet ./...` OK; `go test ./...` OK except `test/integration` (needs DB). GitHub CI: **Backend Test & Build FAIL** on both runs.

## Merge blockers

| # | Sev | Where | Issue |
|---|-----|-------|-------|
| B1 | Blocker | `.github/workflows/ci.yml:39-44`, `backend/Dockerfile.prod:27` | Build targets single file `./cmd/<svc>/main.go`; booking/payment/medical are multi-file packages -> `undefined: runPendingExpiry / bunBookingQueueLookup / newRouter`. CI red now; compose + helm images for 3 services cannot be built. |
| B2 | Blocker | `backend/cmd/auth-service/main.go:136,144,152` | Profile `PUT /:id` routes have auth but no ownership/role check. Any logged-in patient can reset any patient/nurse/doctor password -> account takeover -> doctor role -> all medical records. |
| B3 | Blocker | `backend/internal/usecase/message_queue/rabbitmq_usecase.go:76-81` + `backend/internal/api/payment_handler/*.go:57` (monolith) | `booking_queue` now declared with DLX args; main declared it without args. Render auto-deploys monolith on merge -> `PRECONDITION_FAILED` on publish -> monolith webhook logs and returns 200 -> paid booking silently dropped, Stripe never retries. |
| B4 | Blocker (process) | public repo history | Neon DB pwd, Upstash Redis token, CloudAMQP creds were committed (repo is PUBLIC); `config.production.yaml` still points to same Neon host. Rotate before merge; cannot verify from code. |

## Findings

### F1 High: checkout price from client `service_id`, not from booking
- `backend/cmd/payment-service/checkout_handler.go:57,69-78`
- Scenario: patient books an expensive service (booking row service_id=X). Calls `/v1/payments/checkout` with own `booking_queue_id` + cheapest `service_id` Y. Pays Y's price (min 1000 VND). Webhook confirms by queue id -> booking for X marked paid.
- Fix: make `verifyCheckoutBooking` return `bq`; price from `bq.ServiceId`; drop `req.ServiceID` (or reject mismatch with 400).

### F2 High: paid booking can expire between webhook check and consumer -> money kept, no refund
- `cmd/payment-service/checkout_refund.go:30-45`, `webhook_handler.go:59-80`, `internal/usecase/message_queue/booking_message_processor.go:98-131`, `cmd/booking-service/pending_expiry.go`
- Scenario: payment just before deadline. Webhook reads `pending payment` -> publishes -> marks event processed. Expiry ticker (1 min) flips booking to `expired` before consumer runs (consumer lag/restart widens window). `ConfirmPayment` -> `ErrBookingNotPending` -> `acknowledgeIfAlreadyPaid` errors -> Nack to DLQ. Patient charged, booking expired, no refund, Stripe sees 200.
- Fix: make check+confirm atomic in payment-service (it already has DB): `UPDATE booking_queue SET paid... WHERE queue_id=? AND booking_status='pending payment' RETURNING`; 0 rows -> refund. Publish only for cache/broadcast. Alternative: consumer refunds on not-pending + not-recorded instead of DLQ.

### F3 Medium: stale `checkout.session.expired` kills reopened booking
- `internal/infrastructure/persistence/service_repository/booking_queue_payment.go:48-59`, `webhook_handler.go:96-97`
- Scenario: ticker expires booking at T+30s; patient reopens (deadline NULL) and opens new session. Old session's expired event (late delivery or Stripe retry after a 500) -> `ExpirePendingBooking(queueID)` sets `expired`. Patient pays new session -> webhook sees `expired` -> refund. Booking lost.
- Fix: `ExpirePendingBooking` add `.Where("payment_deadline IS NOT NULL AND payment_deadline <= now()")`, or ignore expired events entirely (ticker already covers).

### F4 Medium: webhook depends on client-controlled metadata; bad values = paid but never confirmed
- `checkout_handler.go:110-121`, `internal/usecase/payment_usecase/payment.go:120-142`, `booking_message_processor.go:63-69`
- Scenario: checkout body with unparseable `appointment_date` -> webhook returns 400 forever (Stripe retries then gives up). Empty `patient_name` (possible from `frontend/src/utils/continue-payment.js:92` fallback `''`) -> consumer validation fails -> DLQ. In both cases charge is kept, no refund.
- Fix: build metadata server-side from `bq` (name, email, phone, appointment, service); webhook only needs `booking_queue_id` + payment intent.

### F5 Medium: render.yaml does not declare DB credential
- `render.yaml:8-18`
- Scenario: DB password removed from yaml; neither `DATABASE_URL` nor `DB_PASSWORD` listed with `sync: false` -> Blueprint never prompts. If not set manually -> `logrus.Fatal("Database is not ready")` -> deploy fails (Render keeps old instance, but old instance uses leaked pwd that must be rotated per B4 -> outage after rotation).
- Fix: add `- key: DATABASE_URL\n  sync: false` to envVars; set before merge.

### F6 Medium: CI skips all new `cmd/*` tests and does not build monolith
- `.github/workflows/ci.yml:34,37-44`
- Scenario: `go test ./internal/... ./pkg/...` excludes webhook/refund/header-trust/routes/reopen tests in `cmd/`. `cmd/main.go` (what Render deploys) is never built in CI.
- Fix: `go test -race ./cmd/... ./internal/... ./pkg/...`; replace build list with `go build ./...` (also fixes B1 in CI).

### F7 Medium: admin refund leaves booking state untouched
- `backend/cmd/payment-service/refund_handler.go:18-51`
- Scenario: admin refunds payment intent; booking stays `waiting`/`paid`; patient still in queue, records show paid. Reason passed raw from client.
- Fix: take `queue_id`, refund `bq.PaymentIntentId`, set `payment_status=refunded`, `booking_status=cancelled` in same handler; idempotency key `refund-admin-<queue_id>`.

### F8 Medium: compose default JWT key is public
- `docker-compose.microservices.yml:24,50,70,92,118,138`
- Scenario: `SECRET_KEY=${SECRET_KEY:-dev-secret-key}`; any host running compose without env accepts forged admin tokens; ports 5432/6379/5672/15672 bound on 0.0.0.0 with guest/guest.
- Fix: `${SECRET_KEY:?SECRET_KEY must be set}`; bind infra ports to `127.0.0.1:`.

### F9 Medium: helm secrets not validated / not URL-encoded
- `helm/clinic/templates/secret.yaml:2,15,18`
- Scenario: default empty `postgresPassword` -> postgres image refuses init, all services Fatal; `helm lint` passes. Password containing `@ : / ?` breaks `DATABASE_URL`/`RABBITMQ_URL`.
- Fix: `required "secrets.postgresPassword is required" .Values.secrets.postgresPassword` (same for secretKey, rabbitmqPassword, stripeWebhookSecret); wrap passwords with `urlquery`.

### F10 Medium: OpenShift routes get different hosts
- `helm/clinic/templates/route.yaml:8,28,48`
- Scenario: 3 Routes with no `host` -> OpenShift generates a distinct host per Route; `/api` and `/ws` not on frontend host -> SPA calls `/api` relative and gets index.html.
- Fix: add `host: {{ .Values.openshift.route.host }}` to all three.

### F11 Low: committed 25 MB Mach-O binary
- `backend/payment-service` (renamed from `backend/tmp/app`). Not runnable on Linux; bloats history. No secrets found via `strings`.
- Fix: `git rm --cached backend/payment-service`; add `backend/*-service` to `.gitignore`.

### F12 Low: pre-existing monolith issues that ship on merge
- `backend/internal/api/routes.go:96-114`: `/api/admin/*` has no auth middleware at all (create staff, delete patients). PR says admin routes hardened; only true for microservices.
- `backend/internal/api/payment_handler/*.go:38`: `logrus.Print(webhookSecret)` logs Stripe webhook secret on every webhook.
- Fix: `adminGroup.Use(middleware.AuthMiddleware(), middleware.RequireRole("admin"))`; delete the log line.

### F13 Low: `ValidateToken` panics on token without `exp`
- `backend/internal/api/middleware/auth.go:40` unchecked `claims["exp"].(float64)` -> 500 via Recovery. jwt v5 already validates exp. Fix: delete lines 39-42, use `jwt.WithExpirationRequired()`.

### F14 Low: booking create/reopen not role-gated
- `backend/cmd/booking-service/routes.go:29-31`: doctors/nurses/admins can create bookings under own UUID. Fix: `middleware.RequireRole("patient")` on create/reopen.

## Tests missing for business rules
- Concurrency: webhook confirm vs expiry ticker (F2); stale expired event vs reopen (F3).
- Checkout price bound to booking service (F1).
- Ownership on profile update (B2).
- Monolith publish against DLX-declared queue (B3).

## Unresolved questions
1. Is the Render CloudAMQP `booking_queue` shared with microservices, and will it be deleted before the merge auto-deploys? (B3)
2. Have Neon/Upstash/CloudAMQP creds been rotated already? (B4)
3. Does the `nginx-unprivileged` image start with `runAsGroup: 10001` (its cache dirs are owned by gid 0)? Not verified; possible frontend CrashLoop in helm.
4. Is the Vercel frontend pointed at the Render monolith? If yes, are the `/v1` route changes backward compatible with the monolith, which has no `/v1` routes?
