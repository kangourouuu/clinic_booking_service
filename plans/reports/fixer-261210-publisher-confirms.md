# fixer-261210 publisher confirms

Status: **DONE**

Gate (`cd backend && go build ./... && go vet ./... && go test -count=1 -race ./cmd/... ./internal/... ./pkg/...`): build, vet and all tests pass, no failures. No commit, no push.

**No RabbitMQ broker was running.** Nothing here was exercised against a real broker. `publishConfirmed` (`Confirm`, `NotifyPublish`, `NotifyReturn`, mandatory publish) is not covered by any test. The decision and wait logic it delegates to is covered with real Go channels and real `amqp.Confirmation` / `amqp.Return` values.

## Changes

- `backend/internal/infrastructure/rabbitmq/rabbitmq_publish_confirm.go` (new)
  - Sentinel errors: `ErrPublishNacked`, `ErrPublishReturned`, `ErrPublishConfirmTimeout`, `ErrPublishChannelClosed`.
  - `publishOutcome`: pure decision function.
  - `awaitPublishConfirm`: waits on confirms, returns, a 5s timeout and `ctx`.
  - `publishConfirmed`: `ch.Confirm(false)`, `NotifyPublish` and `NotifyReturn` (both buffered 1), publish with `mandatory=true`, then await.
- `rabbitmq_publisher.go`: `PublishWithContext` (default exchange to `booking_queue`) and `PublishToExchange` both go through `publishConfirmed`.
- `cmd/payment-service/webhook_handler.go`
  - New `bookingMessagePublisher` func type.
  - `publishBookingMessage` calls `h.bookingPublisher`; nil gives `errRabbitMQUnavailable`.
  - `rabbitMQBookingPublisher(client)` holds the real connect, channel, publish, close path.
- `cmd/payment-service/main.go`: field `rabbitMQClient` replaced by `bookingPublisher`, wired with `rabbitMQBookingPublisher(rabbitMQClient)`.
- Webhook order is unchanged: publish (now confirmed), then `markWebhookProcessed`. Any publish error returns 500, so Stripe retries.

## Rule-to-test table

| Rule | Test |
|---|---|
| ack is success | `TestPublishOutcomeDecisions/ack_is_success`, `TestAwaitPublishConfirmAckSucceeds` |
| nack is an error | `TestPublishOutcomeDecisions/nack_is_an_error`, `TestAwaitPublishConfirmNackFails` |
| unroutable return is an error, even if an ack also arrives | `TestPublishOutcomeDecisions/returned_beats_ack`, `TestAwaitPublishConfirmReturnedBeforeAckFails` (50 iterations, covers the select race between the two channels) |
| return seen before any ack is an error | `TestAwaitPublishConfirmReturnedWithoutAckYetFails` |
| timeout is an error | `TestPublishOutcomeDecisions/timeout_is_an_error`, `TestAwaitPublishConfirmSilentBrokerTimesOut` |
| closed channel is an error and never reads as ack | `TestPublishOutcomeDecisions/closed_confirms_*`, `TestAwaitPublishConfirmClosedChannelFails`, `TestAwaitPublishConfirmClosedReturnsChannelFails` |
| cancelled context is an error | `TestAwaitPublishConfirmCancelledContextFails` |
| webhook: nack, timeout, return, closed, unclassified error returns 500 and does NOT mark the event processed | `TestWebhookPublishFailuresReturn500AndLeaveEventUnprocessed` (5 subtests) |
| webhook: confirmed publish returns 200 and marks the event processed, only after publishing | `TestWebhookConfirmedPublishMarksEventProcessedAfterPublishing` (asserts 0 events processed at publish time) |
| webhook: Stripe retry after a nack republishes, then processes | `TestWebhookRetryAfterNackPublishesAgainAndThenProcesses` |
| webhook: an already processed event is not republished | `TestWebhookProcessedEventIsNotPublishedAgain` |
| webhook: expired-session event follows the same 500 rule | `TestWebhookExpiredSessionNackReturns500AndLeavesEventUnprocessed` |
| no RabbitMQ client configured is still a retryable 500 | existing `TestPublishBookingMessageFailsWithoutRabbitMQ`, `TestWebhook*WithoutRabbitMQReturnsRetryable500` |

The webhook tests inject a scripted publisher that returns the real sentinel errors. They do not mock the confirm decision, which is tested separately above.

## Unresolved questions

1. `publishConfirmed` registers `NotifyPublish` and `NotifyReturn` listeners on the channel with buffer 1. That is safe because every caller (`publishBookingMessage`, `PublishBooking`) opens a fresh channel per publish and closes it. If a caller ever reuses one channel for several publishes, the second call's listeners would stack up and the unread buffers could stall the channel dispatcher. Say so if channel reuse is planned.
2. The `Return` frame detail (reply code and text) is dropped. The error is just `ErrPublishReturned`. Add it to the log line if ops wants it.
3. The 5s confirm timeout is a const (`publishConfirmTimeout`), not configurable. Stripe's webhook timeout is longer, but say if you want it tunable.
4. `rtk` is not installed in this shell, so commands ran without the prefix.
5. `gofmt -l` flags about 10 files I did not touch (for example `cmd/server/server.go`, `internal/infrastructure/redis/redis.go`). Left alone.
