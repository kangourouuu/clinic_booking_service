# Frontend & Infra Review (`feat/microservices-architecture` vs `main`)

Scope: `frontend/src` (`QueueBoardPage`, `BookingForm`, `CreateDrugReceiptModal`, `AnalyticsDashboard`, `Header`, `AppRoutes`, `services/api.js`, plus connected hooks/pages), `helm/clinic/**`, `docker-compose.microservices.yml`, `backend/Dockerfile.prod`, `.github/workflows/ci.yml`, `.env.example`, `.gitignore`.

Checks run:
- `helm lint helm/clinic` — 0 failures (`[INFO] Chart.yaml: icon is recommended`)
- `helm template clinic helm/clinic` & `--set openshift.route.enabled=true` — rendered exit 0
- `cd frontend && npm run build` — succeeded (`1.84s`)
- `cd frontend && npm run lint` — **failed** (exit 2: `Invalid option '--ext'` with flat `eslint.config.js`)
- `cd backend && go test ./internal/... ./pkg/...` — passed (4 packages with tests, 0 integration/external-dep tests run)
- Note: `rtk` and `codegraph` MCP were unavailable/denied in environment; used `codegraph explore` CLI.

---

## Critical

### 1. Helm & Compose `DATABASE_URL` / `POSTGRES_*` ignored by all 5 backend services
- **Locations**: `helm/clinic/templates/deployment-services.yaml:45-76`, `docker-compose.microservices.yml:47,68,86,110,134`, `backend/Dockerfile.prod:39` (verified in `backend/pkg/db_init/app_init.go:19-39`, `backend/pkg/config/config_loader.go:20`, `backend/internal/infrastructure/db/bun_sqlclient.go:66-67`)
- **Failure scenario**: Helm and Docker Compose inject `DATABASE_URL` (and `POSTGRES_*` in Helm), but `InitDatabase()` never reads env vars—it only reads `viper.GetString("db.*")` from `CONFIG_DIR` (default `config/config.yaml`, which does not exist in `backend/config/`). Every microservice starts with empty host and port `0` (`postgres://:@:0/?sslmode=disable`) and immediately terminates via `logrus.Fatalf("Database is not ready...")`.
- **Minimal fix**: In `InitDatabase()`, parse `os.Getenv("DATABASE_URL")` (or `POSTGRES_HOST`/`PORT`/`USER`/`PASSWORD`/`DB`/`SSLMODE`) when present before falling back to Viper.

### 2. Helm microservice liveness/readiness probes hit `/health` (404 -> CrashLoopBackOff)
- **Locations**: `helm/clinic/templates/deployment-services.yaml:131-142` (verified against `backend/cmd/{auth,catalog,booking,payment,medical}-service/main.go`)
- **Failure scenario**: All 5 domain services register `/healthz` and `/readyz` with no `/health` route or `NoRoute` handler. Kubelet `httpGet: path: /health` receives `404 Not Found`, failing readiness and killing pods in `CrashLoopBackOff`.
- **Minimal fix**: Change `livenessProbe.httpGet.path` to `/healthz` and `readinessProbe.httpGet.path` to `/readyz` (and apply the same fix in `helm/clinic/templates/deployment-gateway.yaml:73-84`, where `/health` only accidentally hits `r.NoRoute` instead of `/healthz`/`/readyz` at `backend/cmd/gateway-service/main.go:197-202`).

### 3. Non-numeric `USER appuser` and root `frontend` image fail Helm `runAsNonRoot: true`
- **Locations**: `backend/Dockerfile.prod:33,42`, `frontend/Dockerfile:1-8`, `helm/clinic/values.yaml:11`, `helm/clinic/templates/deployment-gateway.yaml:24`, `helm/clinic/templates/deployment-services.yaml:26`, `helm/clinic/templates/frontend.yaml:24`
- **Failure scenario**: Helm enforces `runAsNonRoot: true` without `runAsUser`. Kubelet rejects `USER appuser` (non-numeric username cannot be verified non-root) and rejects `frontend/Dockerfile` (no `USER`, runs as UID 0), blocking all pods with `CreateContainerConfigError`.
- **Minimal fix**: Create numeric UID in both Dockerfiles (`adduser -S -u 10001 appuser` + `USER 10001`), or set `runAsUser: 10001` in Helm `securityContext`.

---

## High

### 4. Plaintext secrets & default credentials committed in Helm values and `.env.example`
- **Locations**: `helm/clinic/values.yaml:20-25`, `helm/clinic/templates/deployment-services.yaml:108`, `.env.example:6,21`, `docker-compose.microservices.yml:174` (also `backend/config/config.production.yaml:13` tracked in repo)
- **Failure scenario**: `values.yaml` commits default JWT signing key `secretKey: "clinic-super-secret-key-change-in-production-2026"` and `postgresPassword: "Quockhanh208@"`; `deployment-services.yaml:108` hardcodes `amqp://guest:guest@...`. Deploying without overrides exposes JWT forgery and DB/broker access.
- **Minimal fix**: Remove default secret values from `values.yaml` (use `required` or `existingSecret`), move RabbitMQ credentials into `Secret`, and replace real-looking password in `.env.example` with placeholders.

### 5. Frontend unrouted in Helm Ingress & Stripe `FRONTEND_URL` points to unreachable addresses
- **Locations**: `helm/clinic/values.yaml:226-232`, `helm/clinic/templates/ingress.yaml:36`, `helm/clinic/templates/deployment-gateway.yaml:40-72`, `helm/clinic/templates/deployment-services.yaml:121-122`, `docker-compose.microservices.yml:23,114`, `frontend/Dockerfile:8`
- **Failure scenario**:
  - In Helm, Ingress sends `/` solely to `gateway-service:8080`; `frontend:3000` is unreachable, `gateway-service` has no `/app/dist` (`Dockerfile.prod` builds `./backend` only) and `FRONTEND_STATIC_DIR` is unset, so `/` returns gateway JSON instead of the UI. `frontend/Dockerfile` also runs `vite` dev server instead of production static assets.
  - `deployment-services.yaml:122` sets `payment` `FRONTEND_URL="http://gateway-service:8080"` (ClusterIP DNS unreachable from user browsers), breaking Stripe `SuccessURL`/`CancelURL` redirects.
  - In `docker-compose.microservices.yml:23,114`, `api-gateway` sets `FRONTEND_STATIC_DIR=/app/dist` (missing in image) while `payment-service` sets `FRONTEND_URL=http://localhost:8080` instead of `http://localhost:3000`, so Stripe redirects land on gateway JSON.
- **Minimal fix**: Serve built `frontend/dist` (via gateway image or Nginx `frontend` image routed at `/` with `/api` + `/ws` -> `gateway-service:8080`) and set `FRONTEND_URL` to the public external URL (`http://clinic.local` / `http://localhost:3000`).

### 6. WebSocket URLs fail on HTTP production and in dev Doctor/Nurse dashboards
- **Locations**: `frontend/src/pages/Home/QueueBoardPage.jsx:94-96`, `frontend/src/pages/Doctor/DoctorDashboard.jsx:39`, `frontend/src/pages/Nurse/NurseDashboard.jsx:41`
- **Failure scenario**:
  - `QueueBoardPage.jsx:94-96` forces `wss://${window.location.host}/ws/queues` whenever `NODE_ENV !== 'development'`. On HTTP deployments (`helm` default `ingress.tls: []` / `http://clinic.local`, or built `dist` over HTTP), `wss://` fails TLS handshake.
  - `DoctorDashboard.jsx:39` and `NurseDashboard.jsx:41` connect in `development` to `ws://localhost:9000/...` (old monolith port) instead of gateway `:8080`.
- **Minimal fix**: Compute protocol dynamically (`window.location.protocol === 'https:' ? 'wss:' : 'ws:'`) and derive host from `import.meta.env.VITE_API_BASE_URL` (fallback `window.location.host`).

### 7. `BookingForm` service lookup hits 404 & forces UTC `Z` onto local clinic slots
- **Locations**: `frontend/src/pages/Patient/BookingForm.jsx:90,113` (verified against `backend/cmd/catalog-service/main.go:75-83`, `backend/cmd/gateway-service/main.go:222`)
- **Failure scenario**:
  - `BookingForm.jsx:90` calls `GET /v1/catalog/services/${serviceId}`. `catalog-service` defines `/api/v1/catalog/services` (by `?service_subcategory_id=`) and has **no** `/services/:id` route, returning `404`. `.catch(() => {})` silently falls back to hardcoded `"Khám Nội Tổng Quát"` (`250000`), charging/booking the wrong service.
  - Line 113 sends `new Date(\`${selectedDate}T${selectedTimeSlot}:00Z\`)`, shifting local `09:00` Vietnam slot to `09:00Z` (`16:00` ICT).
- **Minimal fix**: Implement `GET /api/v1/catalog/services/:id` in `catalog-service` (surface error instead of silent fallback when `serviceId` is set) and send local offset ISO timestamp (e.g. `+07:00`).

### 8. Frontend API client calls unmapped or misrouted gateway endpoints
- **Locations**: `frontend/src/services/api.js:90`, `frontend/src/services/apiServices.js:43,116,134,157,168-178,261-297,326-338` (verified against `backend/cmd/gateway-service/main.go:208-280`)
- **Failure scenario**:
  - `POST /upload` (`api.js:90`), `POST /auth/logout` (`apiServices.js:43`), `/nurse/services*` (`apiServices.js:168-178`) are absent in `gateway-service` -> `404`.
  - `GET /patient/bookings` (`apiServices.js:116`) and `PUT /patient/avatar` (`apiServices.js:134`) match `gateway-service:271` (`/api/patient/:id`) and misroute to `auth-service` instead of `booking-service`/upload.
  - `GET /nurse/queues` (`apiServices.js:157`) hits `booking-service:220`, which only accepts WebSocket upgrades -> `400 Bad Request`.
  - `/services/*` (`apiServices.js:261-297`) and `/payment/{create-intent,confirm,history}` (`apiServices.js:326-338`) proxy to `catalog-service`/`payment-service` where those legacy paths do not exist -> `404`.
- **Minimal fix**: Update `apiServices.js` / `api.js` callers to `/v1/*` routes (`catalog`, `bookings`, `payments`) and add missing gateway/service handlers or remove dead methods.

### 9. Broken `clinic_token` cookie attribute (`secure=false`), token exposure, and broken 401 redirect
- **Locations**: `frontend/src/services/api.js:26,40,62-73`, `frontend/src/hooks/useWebSocket.js:45-47`, `frontend/src/routes/AppRoutes.jsx:264-303`
- **Failure scenario**:
  - `api.js:26,40` sets `document.cookie = "...; secure=false; samesite=lax"`. Per RFC 6265, any `Secure` attribute token (even `=false`) sets the `Secure` flag, so browsers reject the cookie on non-localhost HTTP origins (e.g. `http://clinic.local`). Storing JWTs in `localStorage` + JS cookie is XSS-readable, and `useWebSocket.js:46` appends `?token=...` to the WS URL, leaking JWTs in browser history and proxy/ingress logs.
  - `api.js:70-72` checks `!window.location.pathname.includes('/auth')` before `window.location.href = '/auth/login'`. Actual login pages are `/patient/login`, `/nurse/login`, `/doctor/login`, `/admin/login` (none contain `/auth`), so any 401 on staff login or staff routes hard-reloads to `/patient/login`.
- **Minimal fix**: Omit `secure=false` (add `; Secure` only on `https:`), stop sending JWT in WS query string (rely on `HttpOnly` cookie), and guard 401 redirect with `!window.location.pathname.endsWith('/login')`.

### 10. CI omits frontend build/lint/test and `npm run lint` is broken
- **Locations**: `.github/workflows/ci.yml:1-50`, `frontend/package.json:9`, `frontend/eslint.config.js`
- **Failure scenario**: CI has no frontend job (`npm ci`, `vite build`, `eslint`), no `helm lint`, and no `Dockerfile.prod` build check. `frontend/package.json:9` (`eslint . --ext js,jsx ...`) fails immediately under ESLint `v8.57.1` flat config (`eslint.config.js`). Also `go test` runs without `-race`.
- **Minimal fix**: Fix `frontend/package.json:9` to `"lint": "eslint . --max-warnings 0"`, add a `frontend-build-and-lint` job, `helm lint helm/clinic`, and `go test -race` in `.github/workflows/ci.yml`.

---

## Medium

### 11. `useWebSocket` mount-timer leak, `CONNECTING` leak, stale `onMessage` closure, and reconnect cap
- **Locations**: `frontend/src/hooks/useWebSocket.js:82,115-121,147-164`, `frontend/src/pages/Home/QueueBoardPage.jsx:98-104`
- **Failure scenario**:
  - Unsaved `setTimeout(() => connect(), delay)` at line 154 fires after unmount/StrictMode cleanup, opening orphaned sockets.
  - `disconnect()` (line 116) skips `.close()` when `readyState === WebSocket.CONNECTING`, leaking in-flight sockets.
  - `useEffect` (line 164) omits `connect` from deps: `QueueBoardPage` `onMessage` captures initial `soundEnabled = true`, so muting sound has no effect on WS-triggered chimes.
  - `reconnectAttempts = 3` (lines 16, 82) stops reconnecting permanently after ~70s downtime on 24/7 lobby TVs.
- **Minimal fix**: Store callbacks (`onMessage`, etc.) in refs, clear the mount timer in cleanup, close sockets in `CONNECTING` as well as `OPEN`, and keep capped backoff reconnects active for display boards.

### 12. `Header` & `AppRoutes` broken links, missing admin nav, and blank nested sub-routes
- **Locations**: `frontend/src/components/layout/Header.jsx:39,43-71,162`, `frontend/src/routes/AppRoutes.jsx:128-181,260-263`, `frontend/src/components/auth/ProtectedRoute.jsx:20`
- **Failure scenario**:
  - `Header.jsx:39` links to `/contact`, which has no route in `AppRoutes.jsx` (404).
  - `Header.jsx:43-71` lacks `case 'admin':` (renders guest nav) and line 162 links to `/admin/profile`, which doesn't exist. Nested `<Routes>` for `/patient/*`, `/nurse/*`, `/doctor/*`, `/admin/*` lack `<Route path="*" .../>`, rendering a blank screen on unknown sub-paths.
  - `AppRoutes.jsx:260-263` redirects `/auth/login` -> `/patient/login` without forwarding `location.state`, dropping `ProtectedRoute`'s `from` location.
- **Minimal fix**: Add/fix `/contact` and `admin` header nav (hide `/admin/profile` or add route), add `<Route path="*" element={<NotFound />} />` inside each role's nested `<Routes>`, and forward `state` on redirect.

### 13. `CreateDrugReceiptModal` silently drops examination save errors
- **Locations**: `frontend/src/components/ui/CreateDrugReceiptModal.jsx:75-90` (note also `backend/cmd/medical-service/main.go:144-152`)
- **Failure scenario**: `try { await api.post('/v1/medical/examinations', ...) } catch (e) { console.warn(...); }` swallows 400/500 failures (e.g., missing `queue?.patient_id`) and shows a success toast claiming both exam vitals and prescription were saved. (Backend `medical-service` also omits `heart_rate`, `oxygen_level`, `diagnosis`, `clinical_notes`, `queue_id` on insert.)
- **Minimal fix**: Handle/surface examination POST failures explicitly (or abort receipt creation / show warning toast) instead of swallowing errors.

### 14. `AnalyticsDashboard` displays hardcoded mock data with non-functional `timeRange` filter
- **Locations**: `frontend/src/pages/Admin/AnalyticsDashboard.jsx:17-112`
- **Failure scenario**: KPIs, service breakdown, doctor workload, and weekly chart are static arrays; clicking `Hôm nay` / `Tuần này` / `Tháng này` updates `timeRange` with no effect on rendered metrics despite claiming real-time Stripe/queue data.
- **Minimal fix**: Wire `timeRange` to an analytics API endpoint or remove/mark mock controls until backend metrics exist.

### 15. Helm `booking` HPA `replicas` conflict, mutable `latest` tags, and missing DB/broker probes & storage
- **Locations**: `helm/clinic/templates/deployment-services.yaml:12`, `helm/clinic/values.yaml:46,68,85,102,124,141,158`, `helm/clinic/templates/{postgres,redis,rabbitmq}.yaml`
- **Failure scenario**:
  - `deployment-services.yaml:12` unconditionally sets `replicas: {{ $service.replicaCount }}` while `hpa.yaml` scales `booking-service`, so `helm upgrade` resets scaled pods back to 2.
  - All 7 images use `tag: latest` with `pullPolicy: IfNotPresent`, risking stale node caches and broken rollbacks.
  - `postgres`, `redis`, `rabbitmq` deployments lack readiness/liveness probes, and `redis`/`rabbitmq` lack PVCs (pod restarts lose broker queues and locks).
- **Minimal fix**: Guard `replicas` with `{{- if not (and $service.autoscaling $service.autoscaling.enabled) }}`, use versioned/SHA image tags, and add probes + PVCs for backing stores.

### 16. Compose `auth-service` missing `CLOUDINARY_URL` and cross-origin `frontend` -> `api-gateway` gap
- **Locations**: `docker-compose.microservices.yml:45-49,146-163`, `frontend/vite.config.js:12` (cross-ref `backend/internal/api/middleware/auth.go:187`)
- **Failure scenario**: `auth-service` omits `CLOUDINARY_URL` (breaks avatar uploads), `frontend` (`:3000`) lacks `depends_on: api-gateway`, `vite.config.js:12` still proxies `/api` to `http://backend:9000`, and `frontend` calls `http://localhost:8080/api` cross-origin (currently blocked by `AllowCORS` in `auth.go:187` `if origin == allowed || allowed == "" { continue }`).
- **Minimal fix**: Pass `CLOUDINARY_URL=${CLOUDINARY_URL:-}` to `auth-service`, add `depends_on: [api-gateway]` on `frontend`, update `vite.config.js` proxy target to `http://api-gateway:8080` with `VITE_API_BASE_URL=/api`, and fix `AllowCORS`.

---

## Unresolved Questions
1. Is `frontend` intended to be served statically inside the `gateway-service` image (via `FRONTEND_STATIC_DIR`) or as a separate Nginx pod behind Ingress/Gateway? (`docker-compose.microservices.yml`, `helm/clinic`, and `backend/Dockerfile.prod` currently conflict on this.)
2. Which catalog/booking/payment legacy endpoints in `frontend/src/services/apiServices.js` should be migrated to `/v1/*` vs preserved in `gateway-service`?
3. Are real PostgreSQL/Redis/RabbitMQ integration tests intended to run in a separate CI workflow or as service containers in `.github/workflows/ci.yml`?
