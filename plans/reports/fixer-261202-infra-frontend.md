# Infra & Frontend Fixer Report (261202)

## Round 0 (infra-fixer parts)
- `render.yaml`: **DONE** — `REDIS_URL` and `RABBITMQ_URL` set to `sync: false`.
- `helm/clinic/values.yaml` & `secret.yaml`: **DONE** — removed default `secretKey` and `postgresPassword`; added `existingSecret` support and `clinic.secretName` helper; moved `DATABASE_URL` and `RABBITMQ_URL`/`RABBITMQ_USER`/`RABBITMQ_PASSWORD` into `Secret`.
- `.env.example`: **DONE** — replaced committed secret/password with placeholders; set `FRONTEND_URL=http://localhost:3000` and `VITE_API_BASE_URL=/api`.

## Round 4 (infra-fixer)
- Frontend `/v1/*` routes, dead calls, missing gateway routes:
  - Frontend calls & dead calls: **DONE** — split `frontend/src/services/apiServices.js` into `auth-api.js`, `patient-api.js`, `staff-api.js`, `admin-api.js`; migrated auth, profile, catalog, booking history, queue completion, prescription, and admin service creation calls to `/v1/*`; removed dead `uploadFile` (`/upload`), `logout` (`/auth/logout`), `uploadAvatar` (`/patient/avatar`), `getBookingHistory` (`/patient/bookings`), `/nurse/queues` HTTP, `/nurse/services*`, `/services/*`, and `/payment/{create-intent,confirm,history}` calls.
  - Missing gateway/backend routes: **BLOCKED (not owned)** — requires `backend-fixer` changes in `backend/**` (details below).
- `BookingForm` (`+07:00` & no fallback): **DONE** — sends `${selectedDate}T${selectedTimeSlot}:00+07:00` and `booking_queue_id` in checkout; removed silent fallback service (`Khám Nội Tổng Quát` / `250000`), surfaces load/missing-service errors and disables checkout until loaded.
- Frontend WebSocket URL & no `?token=`: **DONE** — extracted `frontend/src/utils/ws-url.js` using page/API protocol (`ws:`/`wss:`) and host; removed `?token=` from `useWebSocket.js`; fixed mount timer leak, `CONNECTING` close, stale callback refs, and infinite capped backoff.
- Cookie `Secure` on HTTPS & 401 redirect: **DONE** — extracted `frontend/src/utils/auth-cookie.js` (`SameSite=Lax`, `; Secure` only on `https:`) used by `api.js` and `AuthContext.jsx`; 401 guard uses `!endsWith('/login')` and redirects to role-appropriate login.
- Exam save errors surfaced: **DONE** — removed swallowing `try/catch` in `CreateDrugReceiptModal.jsx` and switched receipt endpoint to `/v1/prescriptions`.
- `AnalyticsDashboard` sample data label: **DONE** — labeled `Dữ liệu mẫu (Sample Data)` and disabled non-functional `timeRange` toggle.
- `Header` & `AppRoutes` fixes: **DONE** — removed dead `/contact` link, added `admin` nav, hid `/admin/profile`, added `<Route path="*" element={<NotFound />} />` to nested role routes, preserved `location.state` across login redirects.
- `frontend/package.json` lint script: **DONE** — changed to `eslint . --max-warnings 0` (dropped `--ext`).
- Helm fixes: **DONE** — `DATABASE_URL` & `RABBITMQ_URL` from Secret; `/healthz` & `/readyz` probes on gateway and services; `runAsUser: 10001` & `runAsGroup: 10001`; Ingress & OpenShift Routes route `/api` + `/ws` to `gateway-service:8080` and `/` to `frontend:3000`; `FRONTEND_URL` from ConfigMap (`http://clinic.local`); `replicas` guarded by HPA; pinned image tags (`1.0.0`, `postgres:16.4-alpine`, `redis:7.4-alpine`, `rabbitmq:3.13-management-alpine`); added probes & PVCs for Postgres, Redis, RabbitMQ.
- Dockerfiles: **DONE** — `backend/Dockerfile.prod` uses numeric `USER 10001` (binary `/app/service` unchanged); `frontend/Dockerfile` uses `USER 10001`; added `frontend/Dockerfile.prod` + `frontend/nginx.conf` (port `3000`, `USER 10001`, SPA fallback).
- Compose & Vite proxy: **DONE** — added `CLOUDINARY_URL=${CLOUDINARY_URL:-}` to `auth-service`, `frontend` `depends_on: [api-gateway]`, `FRONTEND_URL=${FRONTEND_URL:-http://localhost:3000}`, env-parameterized DB/secret defaults, removed missing `FRONTEND_STATIC_DIR`; updated `frontend/vite.config.js` `/api` & `/ws` proxy to `http://api-gateway:8080`.
- CI (`.github/workflows/ci.yml`): **DONE** — added `go vet ./...` and `-race` to `go test`, added `frontend-build-and-lint` (Node 20) and `helm-lint` jobs.

## Verification Summary
- `cd frontend && npm run build`: **PASS** (`vite build` succeeded in `1.82s`).
- `cd frontend && npm run lint`: **FAILED (pre-existing repo lint errors)** — script now runs ESLint cleanly (`513 problems`: `507 errors`, `6 warnings`; top rules: `no-unused-vars` 492, `no-undef` 10, `react-hooks/exhaustive-deps` 5, `no-useless-escape` 3, `no-case-declarations` 2, `react-refresh/only-export-components` 1). Rules not disabled globally.
- `helm lint helm/clinic`: **PASS** (`1 chart(s) linted, 0 chart(s) failed`).
- `helm template t helm/clinic`: **PASS** (27 manifests rendered, exit 0).
- `helm template t helm/clinic --set openshift.route.enabled=true`: **PASS** (30 manifests rendered, exit 0).
- `docker compose -f docker-compose.microservices.yml config`: **SKIPPED** (Docker not installed on host).
- Integration tests: **NOT RUN** (Postgres not running on host).

## Needs Changes in Files Not Owned (`backend/**`)
1. `backend/cmd/catalog-service/main.go`: add `GET /api/v1/catalog/services/:id` (called by `BookingForm.jsx`).
2. `backend/cmd/gateway-service/main.go`: line 265 routes `/api/doctor/patient/*path` to `medicalProxy` instead of `authProxy` (404 when doctor clicks patient in `DoctorDashboard.jsx`).
3. `backend/internal/api/middleware/auth.go`: `AllowCORS` has `if origin == allowed || allowed == "" { continue }`, rejecting cross-origin requests if frontend and gateway ever sit on different origins.

## Unresolved Questions
1. Should `helm/clinic/values.yaml` pin `frontend.image` to a separate `Dockerfile.prod` Nginx build target in CI/CD so `/` serves compiled static assets rather than `vite` dev server?
2. Should `useQueries.js` (currently unimported anywhere in `frontend/src`) be removed or updated to match cleaned-up `apiServices.js` exports?
