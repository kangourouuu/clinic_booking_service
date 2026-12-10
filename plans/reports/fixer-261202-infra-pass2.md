# Infra & Frontend Fixer Report — Pass 2 (261202)

Scope: `frontend/**`, `helm/**`, `docker-compose.microservices.yml`, `.github/workflows/ci.yml`, `.env.example`. Nothing staged, committed, or pushed. Docker, Postgres, Redis, and RabbitMQ are not installed/running on this host.

## Lint Before / After Counts
- **Before**: `513 problems` (`507 errors`, `6 warnings`) — `no-unused-vars` 492, `no-undef` 10, `react-hooks/exhaustive-deps` 5, `no-useless-escape` 3, `no-case-declarations` 2, `react-refresh/only-export-components` 1.
- **After**: `0 problems` (`0 errors`, `0 warnings`), `npm run lint` (`eslint . --max-warnings 0`) exits `0`.
- **Rule configuration**: No ESLint rules were disabled globally. Added `eslint-plugin-react` (`'react/jsx-uses-vars': 'error'`) in `frontend/eslint.config.js` so JSX component tags count as variable usages under `no-unused-vars`, then resolved all remaining 133 errors and 6 warnings in source code.

## Verification
- `cd frontend && npm run build`: **PASS** (`vite build` succeeded in `1.70s`, 1812 modules transformed).
- `cd frontend && npm run lint`: **PASS** (`0 errors, 0 warnings`, exit `0`).
- `helm lint helm/clinic`: **PASS** (`1 chart(s) linted, 0 chart(s) failed`).
- `helm template t helm/clinic`: **PASS** (exit `0`).
- `helm template t helm/clinic --set openshift.route.enabled=true`: **PASS** (exit `0`).
- `docker compose -f docker-compose.microservices.yml config`: **SKIPPED** (Docker not installed on host).
- Integration tests: **NOT RUN** (Postgres, Redis, and RabbitMQ not running on host; frontend has no unit test runner configured in `package.json`).

## Pass 2 Changes

### 1. Compose, Helm, `.env.example`, and CI (`STRIPE_WEBHOOK_SECRET` & `ALLOWED_ORIGINS`)
- `docker-compose.microservices.yml`:
  - `payment-service`: changed `STRIPE_WEBHOOK_SECRET=${STRIPE_WEBHOOK_SECRET:-}` to `STRIPE_WEBHOOK_SECRET=${STRIPE_WEBHOOK_SECRET:?STRIPE_WEBHOOK_SECRET must be set}` so Compose fails immediately with a clear error instead of defaulting to empty and crash-looping `payment-service`.
  - `booking-service`: wired `ALLOWED_ORIGINS=${ALLOWED_ORIGINS:-http://localhost:3000,http://localhost:5173}` and `FRONTEND_URL=${FRONTEND_URL:-http://localhost:3000}` for WebSocket origin checks.
  - `api-gateway`: wired `FRONTEND_URL=${FRONTEND_URL:-http://localhost:3000}` for CORS.
- `.github/workflows/ci.yml`:
  - Passed `STRIPE_WEBHOOK_SECRET: whsec_ci_validation_placeholder` in `docker-compose-validation` step `env` so `docker compose -f docker-compose.microservices.yml config` validates syntax in CI without weakening the required Compose variable.
- `.env.example`:
  - Added `ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173`.
- `helm/clinic/`:
  - `values.yaml` & `templates/configmap.yaml`: added `config.allowedOrigins: "http://clinic.local"` and `ALLOWED_ORIGINS` in ConfigMap (falling back to `config.frontendUrl`).
  - `templates/deployment-services.yaml`: wired `ALLOWED_ORIGINS` and `FRONTEND_URL` from ConfigMap into `booking-service`.
  - `templates/deployment-gateway.yaml`: wired `FRONTEND_URL` from ConfigMap into `gateway-service`.
  - `templates/secret.yaml`: guarded `STRIPE_WEBHOOK_SECRET` with `{{- if .Values.secrets.stripeWebhookSecret }}` instead of emitting `STRIPE_WEBHOOK_SECRET: ""`. Because `payment-service` references the key with `secretKeyRef` (`optional: false`), deploying without `--set secrets.stripeWebhookSecret=...` or `secrets.existingSecret` halts Pod startup visibly in `CreateContainerConfigError` ("couldn't find key STRIPE_WEBHOOK_SECRET in Secret") rather than silently injecting an empty string and crash-looping `payment-service` (while still allowing `helm lint` and `helm template` to pass without committed secrets).

### 2. Dead Hooks & Frontend Behavior Changed on Purpose
- **Removed** `frontend/src/hooks/useQueries.js`: unimported anywhere in the repo and referenced legacy `apiServices` methods removed in Pass 1.
- **`NurseDashboard.jsx` runtime crash fix**: added missing `React` import required by `React.cloneElement` (previously threw `ReferenceError: React is not defined`).
- **`DoctorProfile.jsx` runtime crash fixes**: imported `formatDate` from `../../utils/helpers` (previously `no-undef` on DOB display) and removed the broken `avatar-upload` `<input>`/`<label>` calling undefined `setAvatarFile` (neither `DoctorProfile` nor `staff-api.js` sends `FormData` or uploads avatars).
- **`NurseProfile.jsx` runtime crash fix**: removed the same broken `avatar-upload` `<input>`/`<label>` calling undefined `setAvatarFile`.
- **`PatientManagement.jsx` delete action fix**: implemented `handleDeletePatient` calling `adminService.deletePatient(id)` and refreshing the list (matching `DoctorManagement` and `NurseManagement`; previously `onClick={() => handleDeletePatient(patient.id)}` threw `ReferenceError`).
- **`PatientProfile.jsx` medical history edit fix**: wired `MedicalHistoryList`'s `<input onChange>` to `handleArrayChange` via a new `onChange` prop (and wired `placeholder`) instead of calling `onAdd` (`addArrayItem`), which previously appended an empty item on keystroke instead of updating the entry.
- **Vite env migration (`import.meta.env`)**: replaced browser-unsafe `process.env.NODE_ENV !== 'development'` with `!import.meta.env.DEV` in `TestModePanel.jsx`, `useTestModeShortcuts.js`, and `devHelpers.js`, and replaced `process.env.REACT_APP_API_BASE_URL` with `import.meta.env.VITE_API_BASE_URL || '/api'` in `utils/api.js`.
- **AuthContext Fast Refresh split**: moved `AuthContext` and `useAuth` into `frontend/src/context/auth-context.js` and updated `useAuth` imports across pages/components so `AuthContext.jsx` exports only the `AuthProvider` component.
- **Hook dependencies**: updated `useApi.js` (ref-backed `apiCallRef` with serialized `depsKey`, copied `cancelTokenRef.current` before cleanup, removed `page`/`limit` capture from `usePagination` `fetchData`) and `PatientDashboard.jsx` (inlined pagination slice inside `useEffect`).
- **Remaining lint fixes**: wrapped lexical declarations in `DoctorDashboard.jsx` and `NurseDashboard.jsx` `switch` `case` blocks in `{ ... }`, removed unnecessary `\/` regex escapes in `DoctorDashboard.jsx`, and removed unused imports/props/helpers (`asChild` in `Button.jsx`, `completeQueue` in `DoctorDashboard.jsx`, `services`/`setServices` in `ServiceManagement.jsx`, unused `React`, `CardTitle`, and Lucide icons).

## Files Changed in Pass 2
- Infra & config:
  - `docker-compose.microservices.yml`
  - `.github/workflows/ci.yml`
  - `.env.example`
  - `helm/clinic/values.yaml`
  - `helm/clinic/templates/configmap.yaml`
  - `helm/clinic/templates/deployment-gateway.yaml`
  - `helm/clinic/templates/deployment-services.yaml`
  - `helm/clinic/templates/secret.yaml`
- Frontend config, context, hooks, utils:
  - `frontend/eslint.config.js`
  - `frontend/src/context/auth-context.js` (new)
  - `frontend/src/context/AuthContext.jsx`
  - `frontend/src/hooks/useQueries.js` (deleted)
  - `frontend/src/hooks/useApi.js`
  - `frontend/src/hooks/useStorage.js`
  - `frontend/src/hooks/useTestModeShortcuts.js`
  - `frontend/src/utils/api.js`
  - `frontend/src/utils/devHelpers.js`
- Frontend components, routes, pages:
  - `frontend/src/App.jsx`
  - `frontend/src/routes/AppRoutes.jsx`
  - `frontend/src/components/auth/ProtectedRoute.jsx`
  - `frontend/src/components/form/Input.jsx`
  - `frontend/src/components/layout/Footer.jsx`
  - `frontend/src/components/layout/Header.jsx`
  - `frontend/src/components/layout/Layout.jsx`
  - `frontend/src/components/ui/Badge.jsx`
  - `frontend/src/components/ui/Button.jsx`
  - `frontend/src/components/ui/CreateDrugReceiptModal.jsx`
  - `frontend/src/components/ui/Loading.jsx`
  - `frontend/src/components/ui/Modal.jsx`
  - `frontend/src/components/ui/Sidebar.jsx`
  - `frontend/src/components/ui/TestModePanel.jsx`
  - `frontend/src/components/ui/Topbar.jsx`
  - `frontend/src/pages/Admin/AdminDashboardPage.jsx`
  - `frontend/src/pages/Admin/AnalyticsDashboard.jsx`
  - `frontend/src/pages/Admin/DoctorManagement.jsx`
  - `frontend/src/pages/Admin/NurseManagement.jsx`
  - `frontend/src/pages/Admin/PatientManagement.jsx`
  - `frontend/src/pages/Admin/ServiceManagement.jsx`
  - `frontend/src/pages/Auth/AdminLoginPage.jsx`
  - `frontend/src/pages/Auth/DoctorLoginPage.jsx`
  - `frontend/src/pages/Auth/NurseLoginPage.jsx`
  - `frontend/src/pages/Auth/PatientLoginPage.jsx`
  - `frontend/src/pages/Auth/RegisterPage.jsx`
  - `frontend/src/pages/Doctor/DoctorDashboard.jsx`
  - `frontend/src/pages/Doctor/DoctorProfile.jsx`
  - `frontend/src/pages/Doctor/DoctorSchedule.jsx`
  - `frontend/src/pages/Doctor/PatientManagement.jsx`
  - `frontend/src/pages/Error/NotFound.jsx`
  - `frontend/src/pages/Error/Unauthorized.jsx`
  - `frontend/src/pages/Home/HomePage.jsx`
  - `frontend/src/pages/Home/QueueBoardPage.jsx`
  - `frontend/src/pages/Login/LoginForm.jsx`
  - `frontend/src/pages/Login/index.jsx`
  - `frontend/src/pages/Nurse/NurseDashboard.jsx`
  - `frontend/src/pages/Nurse/NurseProfile.jsx`
  - `frontend/src/pages/Nurse/NurseServiceManagement.jsx`
  - `frontend/src/pages/Nurse/PatientQueue.jsx`
  - `frontend/src/pages/Patient/BookingForm.jsx`
  - `frontend/src/pages/Patient/BookingHistory.jsx`
  - `frontend/src/pages/Patient/MedicalHistory.jsx`
  - `frontend/src/pages/Patient/PatientDashboard.jsx`
  - `frontend/src/pages/Patient/PatientProfile.jsx`
  - `frontend/src/pages/Patient/ServiceCategories.jsx`
  - `frontend/src/pages/Patient/ServiceList.jsx`
  - `frontend/src/pages/Patient/ServiceRegistration.jsx`
  - `frontend/src/pages/Patient/ServiceSubcategories.jsx`
  - `frontend/src/pages/Payment/PaymentCancel.jsx`
  - `frontend/src/pages/Payment/PaymentSuccess.jsx`
