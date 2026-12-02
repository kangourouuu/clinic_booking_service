# PR review fixes (PR #8 fixes branch, PR #9 redesign branch)

Sources: plans/reports/review-261202-pr8-fixes.md and review-261202-pr9-ui-redesign.md.

## Track A: branch feat/microservices-architecture (PR #8). Working tree: repo root.
Must:
- B1 CI and Dockerfile build single files. Change to package builds: `go build ./cmd/<svc>` in .github/workflows/ci.yml and backend/Dockerfile.prod (or `go build ./...` in CI). CI build step must pass.
- B2 profile `PUT /:id` in backend/cmd/auth-service/main.go: only the owner or admin may update. Staff reset of another account needs role admin. Tests: owner allowed, other patient 403, doctor cannot change patient password, admin allowed.
- F1 checkout price and service come from the booking row (bq.ServiceId), not from the request body. Reject mismatch if the body still sends service_id.
- F3 ExpirePendingBooking only expires when payment_deadline is set and passed. Test: stale expired event for a reopened booking leaves it pending.
- F5 render.yaml: add `DATABASE_URL` with `sync: false`.
- F6 CI: run `go test -race ./cmd/... ./internal/... ./pkg/...`.
- F11 `git rm --cached backend/payment-service` (binary) and ignore `backend/*-service` binaries.
- F12 monolith: `/api/admin/*` requires auth and role admin (backend/internal/api/routes.go). Delete `logrus.Print(webhookSecret)` in backend/internal/api/payment_handler.
- F13 ValidateToken: remove unchecked exp assertion; rely on jwt validation.
- F14 booking create and reopen: role patient only.
- F8 docker-compose.microservices.yml: SECRET_KEY required (`:?`), infra ports bound to 127.0.0.1.
- F9 helm secret.yaml: required() for postgresPassword, secretKey, rabbitmqPassword; urlquery for passwords in URLs.
- F10 helm route.yaml: host on all three Routes from values.
Should (if time allows, same track): F4 build webhook metadata from booking row; F7 admin refund updates booking state.
Not in scope (user decisions): B3 queue DLX migration, B4 credential rotation.
Gate: go build ./..., go vet ./..., go test -race ./cmd/... ./internal/... ./pkg/..., helm lint, helm template.

## Track B: branch feat/ui-redesign (PR #9). Work in a git worktree: <scratchpad>/ui-redesign-wt.
- H1 Modal: onClose through a ref; effect depends on isOpen only.
- M1 Modal: Tab trapped inside panel; body scroll locked while open, restored on cleanup.
- M2 package.json `"test": "node --test src/utils"`; ci.yml frontend job runs `npm test`.
- L2 now-serving fallback room and doctor not invented: use '—'.
- L3 maskName: `name.trim().split(/\s+/)`.
Gate: npm run build, npm run lint (0 problems), npm test.
