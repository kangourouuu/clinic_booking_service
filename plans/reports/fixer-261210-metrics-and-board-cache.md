# Fixer report: metrics + board cache (2026-12-10)

Branch `feat/microservices-architecture`. Commits (not pushed):
- `31f8533` feat(observability): prometheus http and db query metrics with slow query logging
- `e21f26b` feat(booking): cache today's queue board in redis and invalidate on queue updates

Gate: `go build ./... && go vet ./... && go test -count=1 -race ./cmd/... ./internal/... ./pkg/...` → exit 0, 20 packages ok.
**Redis, Postgres, RabbitMQ were NOT running.** Nothing was verified against a live instance. Tests that need Postgres (existing repo tests) skip or are not exercised.

## Item status

| Item | Status | Notes |
|---|---|---|
| 1 HTTP metrics middleware (service/method/route/status, count + duration) | DONE | `backend/pkg/observability/http_metrics.go`, wired right after `gin.New()` in auth, catalog, gateway, booking, medical, payment |
| 1 `GET /metrics` no auth, every service + gateway | DONE | Registered by `observability.Instrument` before later `Use` calls so CORS/auth never wrap it |
| 1 bun query hook (duration by operation, warn >200ms with operation+table only) | DONE | `pkg/observability/db_query_hook.go`, attached in `BunDatabaseClient.Connect` so every service gets it |
| 1 new dependency | DONE | `prometheus/client_golang v1.20.5`. `client_model` is now a direct dep (test only, already transitive) |
| 2a Redis cache-aside `queue:board:v1`, TTL 5s, hit skips Postgres | DONE | `cmd/booking-service/board_cache.go`, `queue_handlers.go` |
| 2b miss query: today clinic time, exclude pending/cancelled/expired, order appointment, queue_id | DONE | `booking_queue_board.go` (`boardQuery`), `clinicDayBounds`, const `clinicTimeZone = "Asia/Ho_Chi_Minh"` |
| 2c delete key on every queue:update publish | DONE | One helper `redis.PublishQueueUpdate` (Del key, then Publish, errors joined). Replaced the 3 publish sites: `booking_handlers.go` create, `queue_handlers.go` markComplete, `publishQueueUpdate` in `booking_queue_cache.go` |
| 2c nurse_handler.go | NO CHANGE NEEDED | It only subscribes to `queue:update`; it never publishes |
| 2c ConfirmPayment | NO CHANGE NEEDED | Visible change (pending → waiting); already goes through `publishQueueUpdate`, which now invalidates |
| 2c sweeper expiry (`runPendingExpiry`) | NO CHANGE NEEDED | pending → expired, both excluded from board, so board is unchanged. Reopen (expired → pending) likewise invisible |
| 2d Redis down/error → Postgres, still 200 | DONE | Any Get error (or empty value) is a miss; Set error is logged and ignored; nil cache (no Redis) also works |
| JSON shape identical | DONE | Same `BookingQueueBoardView` marshalled, served with `application/json; charset=utf-8`. Test asserts the exact key sets |

## Rule-to-test table

| Rule | Test |
|---|---|
| route label = pattern, not raw path | `TestRouteLabelUsesPatternNotRawPath` (ids 101/202 share `/api/v1/bookings/:id`) |
| status recorded | `TestStatusIsRecorded` (409) |
| unmatched paths do not explode cardinality | `TestUnmatchedPathsShareOneLabel` |
| /metrics public, raw path absent | `TestMetricsEndpointIsPublicAndExposesSeries` |
| slow threshold boundary 199/200/201ms | `TestSlowQueryThresholdBoundary` (pure `isSlowQuery`; 200ms = not slow, "slower than 200ms" read as strictly greater) |
| operation label bounded | `TestNormalizeOperationBoundsLabelCardinality` |
| duration recorded per operation | `TestQueryDurationRecordedByOperation` (real bun UPDATE/DELETE through a stub sql driver) |
| args/patient data never logged; op + table logged | `TestSlowQueryLogsOperationAndTableButNeverArguments` (real bun query with a name and id as args) |
| fast query not logged | `TestFastQueryIsNotLogged` |
| cache hit skips repository; one call per TTL window; TTL = 5s | `TestBoardHitsRepositoryOncePerTTLWindow` (50 requests → 1 call, expire → 2) |
| publish invalidates key | `TestPublishQueueUpdateInvalidatesBoardCacheBeforePublishing` (redis pkg), `TestBoardPublishInvalidatesCacheSoNextRequestReloads` (end to end through handler) |
| invalidation failure still publishes; publish failure reported | `TestPublishQueueUpdateStillPublishesWhenInvalidationFails`, `TestPublishQueueUpdateReportsPublishFailure` |
| Redis failure → fallback, 200 | `TestBoardFallsBackToRepositoryWhenRedisFails`, `TestBoardWorksWithoutRedisConfigured` |
| only today's rows (clinic tz, half-open) | `TestClinicDayBoundsFollowClinicMidnightNotUTC` (16:59:59Z, 17:00:00Z, 20:30Z), `TestBoardRequestsOnlyTodayInClinicTimeWithRowLimit`, `TestBoardQueryRestrictsToHalfOpenDayWindow` |
| pending/cancelled/expired excluded | `TestBoardQueryExcludesPendingCancelledAndExpired` |
| deterministic order | `TestBoardQueryOrdersDeterministicallyAndBoundsRows` |
| no personal fields, names masked | `TestBoardExposesNoPersonalFieldsAndKeepsShape` (reuses `maskName`; email/phone/patient_id absent) |
| DB error text not leaked, nothing cached on failure | `TestBoardRepositoryFailureReturnsGenericErrorAndCachesNothing` |

Caveat on the three SQL rules: they assert the SQL bun generates (`boardQuery(...).String()` against an unconnected DB). They prove the WHERE/ORDER/LIMIT clauses, not row-level behaviour on a real Postgres.

## Behaviour changes worth knowing
- `RedisClient.Get` previously swallowed non-Nil errors and returned `("", nil)`; now returns the error. No other caller existed.
- Board 500 now returns a generic message (was `err.Error()`), consistent with the earlier "stop returning database error text" fix.
- Added row cap `boardRowLimit = 200` (previously 50 unfiltered rows). `total_in_queue` is now the count of today's visible rows, not the first 50 of all time.
- Board `timestamp` is the cache fill time, so up to 5s old on a hit.
- Added `time/tzdata` import so `Asia/Ho_Chi_Minh` loads in images without system tzdata.

## Unresolved questions
1. `/metrics` is unauthenticated on every service **and on the public gateway** as requested. Should it be network-restricted (separate port or ingress deny)? Not done.
2. medical-service `prescription_handlers.go:37` marks a booking `completed` and never publishes `queue:update`, so the board (and websocket) lag up to 5s there. Left alone per the spec (5s TTL bounds it). Publish from medical-service too?
3. Not covered: cache stampede when the key expires under concurrent load, and a stale SET racing a concurrent invalidation (bounded by 5s TTL). Add singleflight if board traffic warrants it.
4. Slow threshold is strictly `>200ms` (200ms exactly is not slow). Flip to `>=` if intended otherwise.
5. Monolith `backend/cmd/main.go` / `server.NewEngine` not instrumented with HTTP metrics (outside "every service and the gateway"); it does get the DB hook.
6. Project rules ask for a `code-reviewer` pass and docs updates; not run here (no agents spawned, no markdown outside this report).
7. `git status` also shows pre-existing untracked `plans/reports/fixer-261202-pr10-review-round2.md`, left untouched.
