# Backend fixer, pass 1 (Round 0 backend, R1, R2, R12)

Scope: `backend/**`. Round 3 not started. Nothing committed or staged. No Docker, no Postgres, no Redis or RabbitMQ on host. `rtk` not installed, ran commands plain.

## Verification
- `cd backend && go build ./...`: OK
- `go vet ./...`: OK (baseline failed on `config_loader.go` unused `fmt.Errorf`, fixed under R2.2)
- `go test -count=1 ./internal/... ./pkg/... ./cmd/...`: all packages ok, no FAIL
- `go test -race` on `internal/api/middleware`, `pkg/distributed_lock`, `cmd/*`: ok
- Not run: integration tests in `backend/test/integration` (need Postgres). Compose/helm validation skipped (no Docker, owned by infra).

## Items

| Item | Status | Notes |
|---|---|---|
| R0 config.production.yaml password | DONE | Password empty. Read from `DB_PASSWORD` (viper bind) or `DATABASE_URL`. |
| R0 admin_repository log of password | DONE | Line removed. No test (trivial). |
| R1.1 gateway strips X-User-* | DONE | `Del` at top of `tracingAndAuthMiddleware`. |
| R1.2 remove header-trust fallback | DONE | auth.go lines removed. |
| R1.3 RequireRole | DONE | `middleware/role_middleware.go`. Applied: auth admin group, auth `/doctor/patients` + `/doctor/patient/:id` (doctor), catalog create (admin), medical writes (doctor), payment refund (admin). |
| R1.4 booking auth/IDOR | DONE | AuthMiddleware on all protected routes. patient_id from claims (create, history, history_booking). Detail owner-or-staff. mark_complete nurse/doctor. |
| R1.5 medical auth | DONE | AuthMiddleware on `/api`. Writes doctor-only. Records and prescription owner-or-staff (prescription non-owner gets 404, records non-owner 403). Medical split into `main.go`, `routes.go`, `prescription_handlers.go`, `record_handlers.go`. |
| R1.6 webhook secret | DONE | Startup `Fatal` if `STRIPE_WEBHOOK_SECRET` empty. Unsigned branch deleted. |
| R1.7 checkout price server-side | DONE | Price and name from `services` table by `service_id`. `cost` ignored. `patient_id` from claims. Checkout requires auth. |
| R1.8 refund auth | DONE | AuthMiddleware + admin. |
| R1.9 masked DTO | DONE | `dtoqueue.BookingQueueBoardEntry` (queue_number, masked name, status, room). Used by board and public `/ws/queues`. Nurse and doctor WS need auth + role and get full DTO. Board stays public (no auth), per plan. |
| R1.10 WS CheckOrigin | DONE | Allow-list from `ALLOWED_ORIGINS` (comma list) + `FRONTEND_URL`. Empty Origin rejected. |
| R2.1 DATABASE_URL | DONE (untested) | `DatabaseConfig.DSN`; used when set. Needs Postgres to verify. |
| R2.2 config loader errors | DONE | Errors returned. Default `CONFIG_DIR` changed to `config/config.production.yaml` (file that ships in the image; old default did not exist). |
| R2.3 health probes | DONE (no change) | All six services already have `/healthz` and `/readyz`. |
| R12 typed-nil Redis | DONE | Fix in `distributed_lock.NewRedisLocker` (covers every caller), not in `main.go`. Test uses `(*goredis.Client)(nil)`. |

## Test to business rule map

Gateway (`cmd/gateway-service/header_trust_test.go`)
- Spoofed X-User-* without token is stripped: `TestGatewayStripsSpoofedIdentityHeadersWithoutToken`. Fails on old code (old forwarded the spoof).
- Spoofed X-User-* with bad token is stripped: `TestGatewayStripsSpoofedIdentityHeadersWithInvalidToken`.
- Valid token overwrites client headers with claims: `TestGatewayOverwritesSpoofedHeadersWithVerifiedClaims`.

Auth middleware and role gate (`internal/api/middleware/auth_test.go`)
- Gateway headers alone do not authenticate: `TestAuthMiddlewareRejectsSpoofedGatewayHeadersWithoutToken` (fails on old, old returned 200). Also `...WithInvalidToken`.
- Valid token accepted: `TestAuthMiddlewareAcceptsValidToken`.
- Expired token rejected (boundary): `TestAuthMiddlewareRejectsExpiredToken`.
- Token from other key rejected: `TestAuthMiddlewareRejectsTokenSignedWithOtherKey`.
- Empty SECRET_KEY rejects everything: `TestAuthMiddlewareRejectsEverythingWhenSecretUnset`.
- Wrong role 403: `TestRequireRoleRejectsWrongRole`. Listed role passes: `TestRequireRoleAllowsListedRole`. No roles denies all (boundary): `TestRequireRoleWithNoRolesDeniesAuthenticatedUser`. No claims 401: `TestRequireRoleRejectsMissingClaims`.
- Patient record access: `TestCanAccessPatientDataRules` (owner case-insensitive allowed; other patient denied; empty target denied; doctor and nurse allowed; admin denied).

Medical (`cmd/medical-service/routes_test.go`, no DB; rejections happen before any query)
- Records need auth: `TestRecordsRejectUnauthenticated` (fails on old, old had no auth).
- Patient cannot read another patient's records: `TestRecordsRejectOtherPatient`.
- Prescription lookup needs auth: `TestPrescriptionLookupRejectsUnauthenticated`.
- Prescription create is doctor-only: `TestPrescriptionCreateRejectsPatient`.
- Exam create is doctor-only (nurse denied): `TestExaminationCreateRejectsNurse`. Needs auth: `TestExaminationCreateRejectsUnauthenticated`.

Booking (`cmd/booking-service/routes_test.go`, `queue_handlers_test.go`, `websocket_origin_test.go`)
- Spoofed X-User-ID cannot read history: `TestBookingHistoryRejectsSpoofedGatewayHeader` (fails on old).
- Create needs auth: `TestBookingCreateRequiresAuthentication`.
- mark_complete denied to patient: `TestMarkCompleteRejectsPatient` (fails on old). Needs auth: `TestMarkCompleteRejectsUnauthenticated`.
- Nurse WS denies doctor token: `TestNurseQueueSocketRejectsDoctorToken`. Doctor WS needs auth: `TestDoctorQueueSocketRequiresAuthentication`.
- Board PII: `TestToBoardEntryMasksNameAndDropsPersonalData` (no email, phone, payment intent, notes, patient_id in output). Name masking boundaries: `TestMaskNameBoundaries` (empty, single char, unicode, extra spaces). nil: `TestToBoardEntryNilReturnsNil`. Empty list: `TestToBoardEntriesEmptyInputGivesEmptySlice`. All in `internal/domain/dto/queue/booking_queue_board_dto_test.go`.
- Board grouping: `TestGroupBoardQueuesSplitsByStatus`, `TestGroupBoardQueuesCapsCompletedAtFive` (boundary 6 to 5), `TestGroupBoardQueuesEmptyInput`.
- WS origin: `TestWebSocketUpgraderOnlyAcceptsListedOrigins` (listed allowed; evil and lookalike domain rejected; missing Origin rejected). Fails on old (old `CheckOrigin: true`). `TestWebSocketUpgraderRejectsAllWhenNoOriginConfigured`. Env parsing: `TestAllowedWebSocketOriginsReadsEnvList`.

Payment (`cmd/payment-service/routes_test.go`)
- Unsigned webhook rejected 400 without touching DB: `TestWebhookRejectsUnsignedPayload`. Old code accepted unsigned payloads, so this fails on old.
- Signature from wrong secret rejected: `TestWebhookRejectsSignatureFromWrongSecret`.
- Stale signature (2 h old) rejected: `TestWebhookRejectsStaleSignature`.
- Refund: `TestRefundRejectsUnauthenticated` (401), `TestRefundRejectsPatientRole` (403), `TestRefundAdminPassesRoleGateButNeedsStripeKey` (admin reaches Stripe check, 503 when not configured).
- Checkout: `TestCheckoutRejectsUnauthenticated` (401), `TestCheckoutRejectsMalformedServiceID` (400), `TestCheckoutRejectsMalformedBody` (400).

Config and lock
- Missing config file is an error: `TestInitConfigReturnsErrorWhenFileMissing` (fails on old, old returned nil). Valid file read: `TestInitConfigReadsMainSectionFromFile`.
- Typed-nil Redis bypasses lock instead of panicking: `TestRedisLocker_TypedNilClient` (fails on old, old panicked in `SetNX`). Untyped nil: `TestRedisLocker_NilClient`. Both run the same assertions via `assertBypassesLock`.

## Not covered by tests (need Postgres, Redis, RabbitMQ, or Stripe, or no seam yet)
- R1.7 server-side price: checkout after auth. The DB price lookup and "client `cost` ignored" are untested. Checked by reading only.
- R1.4 booking create (patient_id from claims, lock, insert), history and detail DB paths, owner-or-staff on detail, public board contents.
- R1.5 medical owner positive path and prescription owner check (DB query first).
- R2.1 DATABASE_URL connection.
- R1.6 valid signed webhook publishes booking and marks event processed (Round 3 territory).
- Webhook startup refusal without secret (inside `main()`).
- Auth and catalog admin route wiring: RequireRole itself is tested, the route list is not (no `newRouter` extracted there).
- Round 0 password log removal: no test, grep-verified.

## Decisions to review
1. `CONFIG_DIR` default is now `config/config.production.yaml`. Previous default file did not exist, so returning the error would have broken containers without the env var.
2. R12 fix lives in `NewRedisLocker`, not `booking-service/main.go`. Covers all callers.
3. Medical, booking and payment `InitConfig` failures are now `Fatal`. Auth and catalog still warn and continue (not touched). Inconsistent, decide.
4. Staff roles for patient data = doctor and nurse. Admin excluded. Confirm.
5. Booking create does not restrict role. Staff tokens book with their own `sub`.
6. `/v1/bookings/history` now ignores `patient_id`. Nurse and doctor can no longer fetch another patient's history through it. Frontend may depend on the old behavior.

## Cross-area impacts (for infra-fixer and frontend)
- Payment-service exits at start if `STRIPE_WEBHOOK_SECRET` is empty. Compose default is empty (`docker-compose.microservices.yml:113`), so compose will crash-loop until set.
- Booking-service needs `ALLOWED_ORIGINS` (or relies on `FRONTEND_URL`). Set it in compose and helm.
- Staff WS endpoints (`/api/nurse/queues`, `/api/doctor/queues`) now require a token. Browsers cannot set Authorization on WS, so the cookie `clinic_token` must work. The planned removal of `?token=` in R4 only works if the cookie is sent.
- Checkout and refund now require auth. Frontend `BookingForm` must send the token, and `cost` is no longer used.
- `backend/Dockerfile.prod` shows as modified in git. Not my change (infra-owned).

## Unresolved questions
- Should `/v1/queues/board` stay public (plan open question 4)? Implemented as public.
- Is `/api/doctor/patients` role-restricted in the monolith too? Out of scope, not checked.
- `gateway-service/main.go` is 341 lines (was 338 before my edits, already over 200). Not split in this pass.
- `AllowCORS` `continue` bug in `middleware/auth.go` (noted by reviewer, out of scope) left as is.
