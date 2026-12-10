# Backend fixer, pass 2 (Round 3 items 1-8, cross-area backend items)

Scope: `backend/**`. Nothing committed, staged, or pushed. No Docker, Postgres, RabbitMQ, or Redis on host. Stripe is not called; webhook signatures are generated with stripe-go test helpers.

## Verification

- `cd backend && go build ./... && go vet ./...`: OK
- `go test -count=1 ./internal/... ./pkg/... ./cmd/...`: all packages ok, no FAIL
- `go test -race` on `message_queue`, `rabbitmq`, `booking-service`, `payment-service`, `middleware`, `service_handler`: ok
- Not run: `backend/test/integration` (needs Postgres). Every DB-backed path below is untested.

## Items

| Item | Status | Notes |
|---|---|---|
| Gateway `/api/doctor/patient/*` to auth | DONE | Moved from medical list to auth list in `cmd/gateway-service/main.go`. Route table lives in `main()`, no test seam. Verified by reading. |
| Catalog `GET /api/v1/catalog/services/:id` | DONE | `GetServiceById` in `service.go`, route in catalog `main.go`. Not-found maps `sql.ErrNoRows` to 404 (not tested, needs DB). |
| AllowCORS `continue` bug | DONE | Moved to `middleware/cors.go`. Listed origins were never allowed. Fixed. |
| R3.1 checkout carries `booking_queue_id` | DONE | Checkout requires it (400 if missing or <= 0), puts it in metadata. Checkout session `expires_at` = 30 min. |
| R3.1 webhook date | DONE | RFC3339 first, then legacy `dd/mm/yyyy` (monolith compat). |
| R3.1 consumer UPDATE instead of INSERT | DONE | `ConfirmPayment`: `UPDATE ... WHERE queue_id AND booking_status='pending payment'`, returns row. Redelivery after success is acked via `IsPaymentRecorded`. SQL untested. |
| R3.2 publish failure returns 500 | DONE | Publish or mark failure returns 500, Stripe retries. Event marked only after publish. |
| R3.2 atomic dedupe | PARTIAL | Marker insert is `ON CONFLICT DO NOTHING` (existing). Pre-check remains as fast path. Concurrent duplicates may publish twice; consumer UPDATE is idempotent, so the second is a no-op. |
| R3.2 unique index on `payment_intent_id` | DONE | Partial unique index (non-null, non-empty). Created by `migrate()`. Untested (needs Postgres). |
| R3.3 30-minute expiry | DONE | Three parts: Stripe session `expires_at` 30 min; `checkout.session.expired` publishes expiry; sweeper in booking-service every minute expires `pending payment` rows older than 30 min. |
| R3.4 shared RabbitMQ connection | DONE | `RabbitMQClient` has a mutex. `GetConnection` reuses an open connection and dials only when closed. Setup and publish both use it. Connect/reuse not tested (needs broker). |
| R3.5 consumer retry, reconnect, timeout, fatal start | DONE | Transient DB errors retried 3 times (500ms, 1s). Channel close triggers reopen with backoff (1s to 30s). 10s processing timeout. Start failure is `Fatal` in booking-service main. |
| R3.6 DLX fallback removed | DONE | Second `QueueDeclare` gone. DLX-args declare failure returns error. See migration below. |
| R3.7 `PatientId == uuid.Nil` | DONE | `validateBookingPayload` in `booking_message_processor.go`. |
| R3.8 WebSocket writer per client | DONE | `ws_client.go`: one writer goroutine, 10s write deadline. Hub drops a client when its 256-slot buffer overflows. Hub no longer writes to conns directly. |

## Test to business rule map

Fails-on-old column: "yes (run)" = old logic swapped in temporarily and the test failed; "yes (read)" = failure derived from reading old code; "no" = passes on old (regression guard); "n/a" = new API, old code cannot compile the test.

| Rule | Test(s) | Fails on old? |
|---|---|---|
| AllowCORS echoes listed origin | `TestAllowCORSEchoesListedOrigin`, `TestAllowCORSAcceptsFrontendURLFromEnv`, `TestAllowCORSPreflightEndsWithNoContent` (`internal/api/middleware/cors_test.go`) | yes (run) |
| AllowCORS rejects unlisted and lookalike origins | `TestAllowCORSRejectsUnlistedAndLookalikeOrigins`, `TestAllowCORSWithoutOriginUsesLocalDevDefault` | no (guards) |
| Catalog rejects malformed service id | `TestGetServiceByIdRejectsMalformedID` (`internal/api/service_handler/service_test.go`) | n/a (new handler) |
| Webhook parses queue id, RFC3339 date, status | `TestWebhookBuildsPaidBookingForQueue` | yes (read: no QueueId, RFC3339 rejected) |
| Legacy date kept for monolith | `TestWebhookAcceptsLegacyDateFormatWithoutQueueID` | no (guard) |
| Bad date, bad queue id, missing patient rejected | `TestWebhookRejectsUnparseableAppointmentDate`, `TestWebhookRejectsMalformedBookingQueueID`, `TestWebhookRejectsMissingPatientID` | yes (read: no checks) |
| Paid webhook without queue id not published | `TestWebhookCompletedWithoutBookingQueueIDIsRejectedBeforePublish` (`cmd/payment-service/webhook_events_test.go`) | n/a (new check) |
| Webhook returns 500 when publish fails | `TestWebhookCompletedWithoutRabbitMQReturnsRetryable500`, `TestWebhookExpiredWithoutRabbitMQReturnsRetryable500` | yes (run: publish error ignored, returned 200) |
| Unhandled event types ignored | `TestWebhookIgnoresUnhandledEventTypes` | no (guard) |
| Unparseable date in webhook returns 400 | `TestWebhookCompletedWithUnparseableDateIsRejected` | yes (read) |
| Checkout requires `booking_queue_id` | `TestCheckoutRejectsMissingBookingQueueID`, `TestCheckoutRejectsNegativeBookingQueueID` | yes (read: reaches nil service repo) |
| Checkout auth before booking check | `TestCheckoutRequiresAuthenticationBeforeBookingCheck` | no (guard) |
| Publish requires RabbitMQ | `TestPublishBookingMessageFailsWithoutRabbitMQ` | n/a (new) |
| Expired checkout marks expiry, no payment | `TestExpiredCheckoutBookingMarksBookingExpiredWithoutPayment`, `TestExpiredCheckoutBookingRejectsMissingPatientID` (`payment_webhook_test.go`) | n/a (new) |
| Expiry needs queue id; accepts expired status | `TestValidateBookingPayloadRejectsExpiredWithoutQueueID`, `TestValidateBookingPayloadAcceptsExpiredWithQueueID` | n/a (new status) |
| Nil PatientId rejected (R3.7) | `TestValidateBookingPayloadRejectsNilPatientID`, `TestProcessBookingMessageRejectsNilPatientBeforeRepository` | yes (run: `String()==""` check passed) |
| Other validation boundaries | `TestValidateBookingPayloadAcceptsPaidMessage`, `...RejectsEmptyPatientName`, `...RejectsMissingServiceID`, `...RejectsUnknownStatuses` | partly (guards) |
| Bad JSON rejected before repo | `TestProcessBookingMessageRejectsInvalidJSON` | no (guard) |
| Transient retry, no retry on not-pending, cancel stops | `TestRetryTransientSucceedsAfterTransientFailures`, `...GivesUpAfterAllAttempts`, `...DoesNotRetryNotPendingBooking`, `...StopsWhenContextCancelled` | n/a (new) |
| Reconnect backoff doubles and caps at 30s | `TestNextConsumerRetryDelayDoublesAndCapsAtMax` | n/a (new) |
| Shared connection address config | `TestAddressPrefersFullURL`, `TestAddressBuildsFromComponentsWhenURLEmpty` | n/a (new) |
| Unreachable broker returns error, no stored conn | `TestGetConnectionReturnsErrorWhenBrokerUnreachable` | no (guard) |
| Hub delivers to live client via writer | `TestHubDeliversBroadcastToLiveClient` | n/a (new API) |
| Slow client dropped on overflow | `TestHubDropsClientWhoseBufferOverflows`, `TestEnqueueRejectsMessageWhenBufferFull` | n/a (old blocked the hub, no buffer) |
| Unregister closes client | `TestUnregisterClosesClientAndStopsDelivery` | n/a (new API) |

## Not covered by tests (need Postgres, RabbitMQ, Stripe, or main())

- `ConfirmPayment`, `IsPaymentRecorded`, `ExpirePendingBooking`, `ExpireStalePendingBookings`, unique index: SQL unverified.
- Sweeper loop (`cmd/booking-service/pending_expiry.go`): not run.
- Reconnect supervisor and shared-connection reuse: need a broker.
- DLX queue declare and start-fatal behavior: by reading only.
- Checkout `expires_at` value: Stripe call not made.
- WebSocket write deadline: needs kernel buffer fill; by reading only.
- Gateway route table and catalog not-found mapping: by reading.

## One-time DLX migration (document in ops runbook)

The code now declares `booking_queue` with DLX arguments and no fallback. An existing queue created by `main` has no DLX arguments, and RabbitMQ refuses to redeclare it with different arguments (406). The consumer now fails at boot (fatal), which is loud, instead of silently running without DLX.

Migration, once per environment, before deploy:
1. Stop booking-service and payment-service.
2. `rabbitmqctl list_queues name messages` and confirm `booking_queue` is empty. If not, drain it first.
3. `rabbitmqctl delete_queue booking_queue`
4. Deploy. booking-service recreates the queue with DLX arguments.

Alternative considered and rejected: an `x-dead-letter-exchange` policy instead of queue arguments. A missing policy would make Nack discard messages silently. Say if you prefer the policy route; the code would then declare the queue without arguments.

## Decisions to review

1. Payment arrives after booking expired (sweeper or Stripe expiry raced). Current behavior: the confirm finds no pending row and the message goes to DLQ. No auto-refund, no re-booking. Needs a product decision: refund automatically, or reinstate if the slot is free.
2. Monolith compatibility: messages with `queue_id == 0` still INSERT (old path). Kept because the monolith payment handler publishes that way. Retire it when the monolith goes.
3. Transient DB errors: 3 in-handler attempts, then DLQ. Not requeued, so a long DB outage sends bookings to DLQ. Needs a redrive procedure, or requeue with a delay instead.
4. booking-service now `Fatal`s when RabbitMQ is unreachable at boot (was warn). Local runs without RabbitMQ will exit.
5. `ExpiresAt` changes on every checkout call. A Stripe retry with the same idempotency key and different params is rejected. Frontend key includes `Date.now()` and is not auto-retried, so risk is low.

## Cross-area impacts (for infra-fixer and frontend)

- Stripe dashboard: subscribe the webhook endpoint to `checkout.session.expired` as well as `checkout.session.completed`.
- Frontend `BookingForm` already sends `booking_queue_id`. Checkout now rejects requests without it.
- Frontend should handle booking status `expired` (new value).
- Helm/compose: booking-service needs RabbitMQ before start (fatal otherwise). Payment webhook returns 500 while RabbitMQ is down, so Stripe retries.

## Residual risks (not fixed in this pass)

- Checkout does not verify that `booking_queue_id` belongs to the caller. A patient can attach a payment to another patient's pending booking. Fix: look up the booking owner in payment-service and compare with claims. Needs a DB dependency in payment-service, so left for a decision.
- Webhook publishes to the default exchange with no queue-existence check. If `booking_queue` is missing, the broker drops the message and webhook returns 200. Booking-service declares the queue at boot, so normally present. Fix: passive declare before publish.
- `gateway-service/main.go` is 341 lines (pre-existing, outside Round 3).
- Pre-existing comments remain in some backend files I did not touch (for example `auth.go` ValidateToken, `constants.go`). Not removed.

## Unresolved questions

- Decision 1 (paid after expired): refund or reinstate?
- Confirm the DLX migration route (queue delete vs. policy).
- Should checkout enforce booking ownership in this pass?
