# Review: PR #10 (feat/microservices-architecture -> main) @ e202ba2

Fresh read-only review. 304 files (GitHub diff API refuses >300; reviewed with local `git diff origin/main...HEAD`).

## Gate (run locally)
| Check | Result |
|---|---|
| `go build ./...`, `go vet ./...` | OK |
| `go test -count=1 ./cmd/... ./internal/... ./pkg/...` | 17 pkgs ok, 0 fail (DB-gated tests skip) |
| `go build -o main cmd/main.go` (exact Render build cmd) | OK |
| `helm lint` + `helm template` with placeholder secrets | OK; password `p@ss:w/rd` URL-encoded correctly in DATABASE_URL |
| GitHub checks on PR | all green (backend, frontend, helm, compose, Vercel preview) |
| Credential scan, tree @HEAD | only placeholders (`.env.example`, docs, compose `guest`/`${POSTGRES_PASSWORD:-postgres}`, tests). No live keys |
| Credential scan, history reachable from HEAD and origin/main | values already rewritten to `REDACTED`; no live Neon/Upstash/CloudAMQP/Stripe values found |
| Not run | Docker image build, Postgres/Redis/RabbitMQ/Stripe paths |

Previous review items B1, B2, B3, F1, F3-F14 verified fixed in code. B3 (DLX args) fixed by aff4682: queue declared with nil args, same as main.

## Merge blockers

### X1 Blocker: merge breaks production frontend (Vercel -> Render monolith)
- `frontend/src/services/auth-api.js:5` (and every `/v1/...` call in `frontend/src/services/*.js`, `hooks/useQueueBoard.js:34`, `pages/Patient/booking-form/use-booking-form.js:114,125`) vs `backend/internal/api/routes.go:90-160`
- Vercel project is connected to this repo (`vercel.json` at root; PR check "Vercel ... Deployment has completed"). Production `VITE_API_BASE_URL` = Render monolith `/api` (`DEPLOYMENT.md:23`, `ENVIRONMENT_VARIABLES.md:84`).
- Scenario: merge -> Vercel prod builds new frontend -> calls `/api/v1/auth/login/patient`, `/api/v1/bookings`, `/api/v1/payments/checkout`... Monolith only serves `/api/login/patient`, `/api/patient/...`, `/api/payment/...`. Every login, booking, payment returns 404. Site down.
- Same merge also redeploys monolith (render.yaml), so nothing on the Render side serves `/v1`.
- Fix (pick one):
  - deploy gateway + services first, set Vercel prod `VITE_API_BASE_URL` to gateway `/api`, then merge; or
  - turn off Vercel prod auto-deploy for main until gateway is live; or
  - alias `/v1` routes in monolith (bigger diff, not recommended).

### X2 Blocker (process, unverifiable from code): PR "Deployment prerequisites"
- `render.yaml:15-20`: `DATABASE_URL`, `REDIS_URL`, `RABBITMQ_URL` are `sync: false`. On an existing Render service `sync: false` does not prompt. Old `REDIS_URL`/`RABBITMQ_URL` values stay as before (leaked creds until rotated). If `DATABASE_URL` is not set by hand, DSN falls back to `config.production.yaml` with empty password (`backend/config/config.production.yaml:13`) unless `DB_PASSWORD` is set -> `InitDatabase` fails -> `logrus.Fatal` (`backend/cmd/main.go:37-38`) -> deploy fails, Render keeps old instance on old creds.
- Rotation: history now scrubbed, but leaked values were public before; GitHub keeps PR refs (10 `refs/pull/*/head`) and caches old commits. Rotation is the only real fix.
- Fix: confirm, in this order: rotate Neon/Upstash/CloudAMQP/Stripe creds; set `DATABASE_URL`, `REDIS_URL`, `RABBITMQ_URL`, `SECRET_KEY` in Render dashboard; create DLX policy on CloudAMQP (see X3). Then merge.

## Other findings

### X3 High: no dead-letter policy outside Render; Nack drops paid confirmations
- `backend/internal/infrastructure/rabbitmq/rabbitmq_consumer.go:76-82` (`Nack(false,false)`), `backend/internal/usecase/message_queue/rabbitmq_usecase.go:76` (queue declared with nil args), `backend/internal/usecase/message_queue/booking_message_processor.go:21-23` (3 tries, ~1.5 s total)
- Topology change is right for Render compat (no PRECONDITION_FAILED). But dead-lettering now depends on a broker policy that exists only in the PR text. `helm/clinic/templates/rabbitmq.yaml`, `docker-compose.microservices.yml`, `helm/clinic/README.md`, `DEPLOYMENT.md` create or document no policy (grep: no `policy`/`dlx`/`dead`).
- Scenario: Helm/Compose deploy, Postgres blip >1.5 s while consumer handles a `checkout.session.completed` message -> `ConfirmPayment` fails 3x -> Nack without requeue -> no DLX on queue -> message discarded. Webhook already returned 200 and marked event processed, so Stripe will not retry. Booking stays `pending payment` -> expiry ticker sets `expired`. Patient charged, no booking, no refund, no record outside Stripe.
- Fix (minimal): add policy to infra. Helm: rabbitmq container `lifecycle.postStart` or a `load_definitions` ConfigMap with
  `rabbitmqctl set_policy booking-dlx '^booking_queue$' '{"dead-letter-exchange":"booking_dlx","dead-letter-routing-key":"booking.dlq"}' --apply-to queues`. Compose: same via definitions file mount. Document in `DEPLOYMENT.md`. Add an alert on DLQ depth; nothing consumes `booking_dlq`.

### X4 High: webhook redelivery refunds a payment that was already confirmed
- `backend/cmd/payment-service/webhook_handler.go:59-70`, `backend/cmd/payment-service/checkout_refund.go:30-37`; test enshrining it: `webhook_refund_test.go:103-119` (case `"waiting"`)
- Scenario: `checkout.session.completed` -> booking pending -> publish OK -> consumer confirms (booking `waiting`, `payment_intent_id`=PI) -> `MarkEventProcessed` fails (DB blip) -> 500 -> Stripe retries same event -> `IsEventProcessed` false -> `refundUnlessPaidInWindow` sees status `waiting` != pending -> refunds PI. Booking stays `paid`/`waiting`. Patient served for free; clinic loses money; only a Warn log. Same if `IsEventProcessed` errors (error ignored at line 37) on a redelivery.
- Fix: in `refundUnlessPaidInWindow`, before refunding:
  ```go
  if err == nil && message.PaymentIntentId != "" && bq.PaymentIntentId == message.PaymentIntentId {
  	return false, nil
  }
  ```
  Publish then re-runs; consumer `acknowledgeIfAlreadyPaid` acks it. Change the `"waiting"` test case to use a different intent id; add a case with the same intent expecting no refund.
- Not a merge blocker (payment-service is not deployed by this merge) but fix before any Helm/Compose prod use.

### X5 High (pre-existing, ships on merge): monolith Stripe webhook secret is a public constant
- `backend/internal/api/payment_handler/payment.go:25,37`
- `webhookSecret = "your-webhook-secret-key"` is in the public repo. Scenario: attacker signs a fake `checkout.session.completed` with it, metadata = own patient id + any service -> `POST /api/payment/webhook` on Render -> monolith publishes -> consumer `insertBooking` with `paid`/`waiting` (`booking_queue_cache.go:13-21`). Free paid bookings. Real Stripe events fail signature (400), so real monolith payments are never confirmed either.
- Not a regression (same on main), but PR claims "Stripe webhook verifies signatures" and this endpoint is live after merge.
- Fix: `webhookSecret := os.Getenv("STRIPE_WEBHOOK_SECRET")`, return 500 if empty; add `STRIPE_WEBHOOK_SECRET` `sync: false` to `render.yaml`.

### X6 Medium: F2 (accepted) - verdict
- `cmd/payment-service/checkout_refund.go:24-28`, `internal/infrastructure/persistence/service_repository/booking_queue_payment.go:62-73`, `booking_message_processor.go:98-131`
- Verdict: acceptable to defer, not a merge blocker, because (a) merge deploys only the monolith, which has no deadline/expiry ticker and inserts bookings on `QueueId==0`; (b) Stripe `ExpiresAt` = deadline, so the window is "paid in last seconds before deadline + consumer lag". Conditions: X3 policy in place (otherwise the message is lost, not parked) and someone watches `booking_dlq`.
- Cheap mitigation (one line, removes the common case): give the ticker a grace period so it never races the consumer:
  `Where("COALESCE(payment_deadline, created_at + make_interval(secs => ?)) < ?", PendingPaymentTTL.Seconds(), now.Add(-5*time.Minute))`.

### X7 Low: booking row stores client-supplied price/name/doctor
- `backend/cmd/booking-service/booking_handlers.go:91-100`
- `ServiceCost`, `ServiceName`, `ServiceCode`, `DoctorName`, `PatientName` come from request body. Charge is correct (catalog price in checkout), but booking history, staff queue and records show what the patient typed (e.g. cost 0, fake doctor name).
- Fix: load service by `req.ServiceID` from catalog repo and copy name/code/cost; load doctor name by id.

### X8 Low: monolith startup runs schema DDL on prod Neon
- `backend/internal/infrastructure/persistence/service_repository/booking_queue.go:33-36,116-160`
- `NewBookingQueueRepository` now runs `CREATE TABLE`/`ALTER TABLE`/`CREATE UNIQUE INDEX` on every construction (monolith builds it in `cmd/main.go:76` and routes). Errors only logged. If prod has duplicate active `(patient_id, service_id, appointment)` rows, index creation fails silently each boot; if it succeeds, a later duplicate paid insert fails 3x -> Nack -> dropped (X3).
- Fix: run once, check prod for duplicates before merge (`SELECT patient_id, service_id, appointment, count(*) FROM booking_queue WHERE booking_status IN (...) GROUP BY 1,2,3 HAVING count(*)>1`).

### X9 Low: DB error text returned to client
- `backend/cmd/booking-service/booking_handlers.go:111`: `"Slot already reserved or booking conflict: " + err.Error()` leaks constraint/SQL text. Fix: drop `+ err.Error()`, log it.

## Not issues (checked)
- Render build/start: `cd backend && go build -o main cmd/main.go` / `./main`, `CONFIG_DIR=config/config.production.yaml` resolves from `backend/`; file exists; `/api/health` exists (`routes.go:88`).
- Config: `InitConfig` now fails fast on missing file; Dockerfile.prod copies `/app/config`; Helm/Compose give `DATABASE_URL`, overriding Neon host in yaml.
- Topology: monolith now also declares `booking_dlx` + `booking_dlq` on CloudAMQP; new entities only, no arg conflict.
- Checkout: one session per deadline via idempotency key `checkout:<id>:<deadlineUnix>`; price from catalog; ownership + pending checks; stale expired events no-op on reopened bookings.
- JWT: HMAC-only, `WithExpirationRequired`; gateway strips `X-User-*`; services re-validate tokens.

## Unresolved questions
1. Is Vercel prod `VITE_API_BASE_URL` still the Render monolith? If it already points at a deployed gateway, X1 drops to a deploy-order note.
2. Has the CloudAMQP `booking_queue` ever been redeclared with DLX args (e.g. microservices run against it before aff4682)? If yes, monolith declare now fails with PRECONDITION_FAILED; queue must be deleted/recreated.
3. Do microservices and the monolith share the CloudAMQP queue/DB? If yes, both consumers compete; behaviour is compatible but confirm intent.
4. Creds rotated? `SECRET_KEY` set on Render (not in `render.yaml`; required by `auth.go:17` and `generateJwt.go:13`)?
5. Nginx-unprivileged frontend with `runAsGroup: 10001` in Helm: still not verified (no cluster).
