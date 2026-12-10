# Fixer report: Track A (PR #8, feat/microservices-architecture)

Not pushed. 12 focused commits 2002a41..aa0107c on top of 731dde5.

## Environment
- Not available here: Docker (binary absent, so `docker compose config` NOT run), Postgres, Redis, RabbitMQ, Stripe. No network calls to Stripe were made; the Stripe session/refund calls are injected function fields already in the code (`createSession`, `refundPayment`), tests use recorders for them, not mocks of the logic under test.
- CodeGraph query for auth-service returned unrelated symbols; read files directly. `rtk` not installed, commands run unprefixed.

## Gate
| Check | Result |
|---|---|
| `go build ./...` | OK |
| `go vet ./...` | OK |
| `go test -race -count=1 ./cmd/... ./internal/... ./pkg/...` | 17 packages ok, 0 fail |
| `helm template` with required values | OK |
| `helm template` without values | fails with `secrets.secretKey is required` (intended) |
| `helm template` route enabled, no host | fails `openshift.route.host is required` (intended); with host: 3 Routes carry the same host |
| `helm lint helm/clinic` (no values) | PASSES. Helm lint does not fail on `required`; only `helm template` does. CI lint/template now get placeholder `--set` values |
| `docker compose config` | NOT RUN (no docker). YAML parse OK via ruby; `:?` and 127.0.0.1 bindings verified by grep |

## Items
| Item | Status | Notes |
|---|---|---|
| B1 | DONE | CI `go build ./...`; Dockerfile.prod `./cmd/${SERVICE}`. Dockerfile image build itself not run (no docker); `go build ./...` covers the package compile |
| B2 | DONE | `RequireOwnerOrAdmin(ownerRole)` on `PUT /:id` for patient/nurse/doctor groups in auth-service AND monolith routes (same handlers, same hole) |
| F1 | DONE | `verifyCheckoutBooking` returns the booking; price/name from `bq.ServiceId`; body `service_id` optional, mismatch = 400 |
| F3 | DONE (test DB-gated) | `payment_deadline IS NOT NULL AND payment_deadline <= now()`. Tests skip without `TEST_DATABASE_URL`: NOT executed here |
| F4 | DONE | name/email/phone/appointment_date come from the booking row (RFC3339); request fields removed |
| F5 | DONE | `DATABASE_URL` `sync: false` |
| F6 | DONE | `go test -race -v ./cmd/... ./internal/... ./pkg/...`; `go build ./...` includes `cmd/main.go` |
| F7 | DONE (API change) | Refund takes `queue_id`; intent from booking row; only `paid` bookings; reason whitelist (duplicate, fraudulent, requested_by_customer; default requested_by_customer); idempotency key `refund-admin-<queue_id>`; sets `payment_status=refunded`, `booking_status=cancelled`. `payment_intent_id` in the body is no longer accepted. No frontend caller found via grep |
| F8 | DONE | `SECRET_KEY` `:?` on all 6 uses; 5432/6379/5672/15672 bound to 127.0.0.1 |
| F9 | DONE | `required` for secretKey, postgresPassword, rabbitmqPassword, plus stripeWebhookSecret (review F9 lists it; payment-service Fatals without it). Passwords through `urlquery`, `+` rewritten to `%20` (urlquery emits `+` for space, wrong in URL userinfo). `existingSecret` path untouched |
| F10 | DONE | `host` on all 3 Routes from new `openshift.route.host` (`required` when route enabled) |
| F11 | DONE | binary untracked, `backend/*-service` ignored (cmd dirs unaffected, checked with `git check-ignore`) |
| F12 | DONE | monolith `/admin` group: auth + role admin; webhook secret log lines removed (both the `Print` and the `Info` on bad signature) |
| F13 | DONE | unchecked `exp` assertion deleted; `jwt.WithExpirationRequired()` |
| F14 | DONE | `RequireRole("patient")` on create, reopen and `register-service` (same handler) |
| B3, B4 | SKIPPED | user decisions, out of scope |
| F2 | SKIPPED | not in plan |

## Rule-to-test table
| Business rule | Test |
|---|---|
| Owner may update own profile (case-insensitive id) | `TestRequireOwnerOrAdminProfileUpdateRules` |
| Other patient gets 403 | same, "other patient denied"; monolith `TestMonolithProfileUpdateRejectsNonOwners` |
| Doctor/nurse cannot change a patient | same ("doctor cannot change patient", "nurse cannot change patient") |
| Admin may update | same, "admin may change patient/nurse" |
| Role cannot cross route (patient on doctor/nurse route sharing id) | same + monolith cases |
| No claims = 401 | `TestRequireOwnerOrAdminWithoutClaimsIsUnauthorized` |
| Token without `exp` / non-numeric `exp` rejected, no panic | `TestValidateTokenWithoutExpIsRejectedNotPanicking`, `...NonNumericExpIsRejected` |
| Monolith admin routes: 401 anon, 403 patient/doctor/nurse | `TestMonolithAdminRoutesRequireAdminRole` (real `SetupRoutes`, unreachable DB handle; fails against old routes.go, checked by reverting) |
| Checkout rejects service_id differing from booking, creates no session, claims no deadline | `TestCheckoutRejectsServiceIdThatDiffersFromBooking` |
| Charge = booked service price; body may omit service_id | `TestCheckoutChargesBookedServicePriceWhenBodyOmitsServiceId` |
| Matching service_id accepted case-insensitively | `TestCheckoutAcceptsMatchingServiceIdCaseInsensitively` |
| Minimum charge 1000 | `TestCheckoutRaisesChargeToMinimumForCheapBookedService` |
| Malformed stored service id = 500; missing from catalog = 404 | `...MalformedServiceIdIsServerError`, `...MissingFromCatalogIsNotFound` |
| Metadata from booking, hostile body ignored | `TestCheckoutMetadataComesFromBookingNotRequestBody` |
| Refund uses booking's intent + idempotency key, cancels booking | `TestAdminRefundRefundsBookedIntentAndCancelsBooking` |
| No double refund | `TestAdminRefundSecondCallDoesNotRefundTwice` |
| Unpaid / refunded / no-intent bookings not refundable | `TestAdminRefundRejectsBookingsThatWereNeverPaid` |
| Input validation (queue id, reason, json, 404) | `TestAdminRefundValidatesInput` |
| Stripe failure leaves booking untouched | `TestAdminRefundStripeFailureLeavesBookingUntouched` |
| DB failure after Stripe refund is retryable, same idempotency key | `TestAdminRefundStateUpdateFailureCanBeRetriedWithSameIdempotencyKey` |
| Stale expired event does not expire reopened (deadline NULL) or live booking; passed deadline expires; paid never touched | `TestExpirePendingBookingOnlyExpiresAfterDeadlinePassed`, `TestExpirePendingBookingNeverTouchesPaidBooking` (SKIPPED, need Postgres) |
| Doctor/nurse/admin cannot create/reopen/register; patient reaches handler | `TestBookingCreateAndReopenRejectNonPatientRoles`, `...ReachHandlerForPatient` |
| Helm required secrets, URL-encoded passwords, route host | verified by `helm template` runs above (no test file) |

## Not covered
- F3 SQL behaviour: written, never executed (no Postgres). Run with `TEST_DATABASE_URL=... go test ./internal/infrastructure/persistence/service_repository/`.
- `MarkRefunded` bun SQL (`bunBookingRefundRecorder`): no test, needs Postgres. Handler logic around it is tested with a state-recording fake.
- Admin refund does not publish a queue/cache/websocket update; board refresh relies on existing polling/ticker.
- Monolith still has the hardcoded `webhookSecret = "your-webhook-secret-key"` in payment.go (only the logging was in scope).
- Pre-existing gofmt drift in files I did not touch (e.g. `payment_handler/payment.go`), left alone.

## Unresolved questions
1. F7 contract change (`queue_id` instead of `payment_intent_id`): any non-frontend caller (scripts, Postman) to update?
2. F9: ok to require `stripeWebhookSecret` in helm (beyond the three in the plan)? Drop it from `required` if a chart is deployed without payment-service.
3. Should CI gain a negative `helm template` (no values must fail)? `helm lint` passes without values, so a regression in `required` would go unnoticed.
4. Monolith `webhookSecret` hardcoded default: replace with env now or leave until B3 migration?
5. B3/B4 still open; blocking for merge per review.
