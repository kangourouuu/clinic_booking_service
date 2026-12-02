# Split Report: frontend fixes-only tree (261202)

Scope: `frontend/**` only. Nothing staged, committed, pushed. Nothing under `scratchpad/backup` touched. Files outside `frontend/` untouched.
Result: `frontend/` now holds the fixes-only tree, in place. Diff vs HEAD: 65 files, +459/-1262 (full redesign state was +1363/-4589).

## Method
- Source of truth: `frontend-full-snapshot.tgz` extracted to a new dir: `/private/tmp/claude-501/-Users-kangourouuu-kangourouuu-clinic-booking-service/c6c8ff89-de88-4908-866b-f0ecf294b55c/scratchpad/snap/`. Verified identical to the working tree (tracked + untracked) before any change.
- No pre-redesign intermediate existed, so fix hunks were identified from the 4 pass reports + HEAD-vs-snapshot diffs, then applied by script (reproducible): `scratchpad/tools/build_base.py` (restore HEAD base, copy fix-only, drop redesign-only) and `scratchpad/tools/fix_edits.py` (+ `templates/`) (port fix hunks onto HEAD).
- Lint rule kept: unused imports/vars removal ported into every mixed file; no ESLint rule disabled.
- No code comments added (checked: zero added `//`, `/*`, `{/*` lines in diff and in new files). Existing HEAD comments in untouched lines remain.

## Gates (run on the final tree)
| Gate | Result |
|---|---|
| `cd frontend && npm run build` | exit 0 (vite, built in 1.98s) |
| `cd frontend && npm run lint` (`eslint . --max-warnings 0`) | exit 0, 0 problems |
| `cd frontend && node --test src/utils/*.test.js` | exit 0, 14 pass / 0 fail |
| Leak check: redesign-only utility classes (`bg-canvas`, `text-ink`, `shadow-elevation-*`, `min-h-touch`, `bg-brand`, `font-display`, `page-container`, `skip-link`, `duration-base`, ...) in `frontend/src` | 0 hits |

Logs: `scratchpad/gate-build.log`, `gate-lint.log`, `gate-test.log`. `frontend/dist/` is build output, git-ignored.

## Manifest (every frontend path that differs between HEAD, snapshot, or current)

### fix-only (17, snapshot version taken as is) + 1 deleted
`Dockerfile`, `eslint.config.js`, `package.json`, `vite.config.js`, `src/components/auth/ProtectedRoute.jsx`, `src/components/form/Input.jsx`, `src/context/AuthContext.jsx`, `src/hooks/useApi.js`, `src/hooks/useStorage.js`, `src/hooks/useTestModeShortcuts.js`, `src/hooks/useWebSocket.js`, `src/pages/Login/LoginForm.jsx`, `src/pages/Login/index.jsx`, `src/services/api.js`, `src/services/apiServices.js`, `src/utils/api.js`, `src/utils/devHelpers.js`.
Deleted (fix, dead hook): `src/hooks/useQueries.js`.
Note: `src/routes/AppRoutes.jsx` is ported-mixed (snapshot minus one redesign line, see below).

### redesign-only (6, HEAD version restored)
`index.html`, `tailwind.config.js`, `src/index.css`, `src/utils/helpers.js`, `src/components/ui/Card.jsx`, `src/components/ui/Input.jsx`.

### ported-mixed (47, HEAD base + fix hunks only)
Lint-only hunk (unused `React` import and/or `AuthContext` -> `auth-context` import path), nothing else:
`App.jsx`, `components/layout/Footer.jsx`, `components/layout/Layout.jsx`, `components/ui/{Badge,Loading,Modal,Sidebar,Topbar}.jsx`, `pages/Admin/{AdminDashboardPage,DoctorManagement,NurseManagement}.jsx`, `pages/Auth/{Admin,Doctor,Nurse,Patient}LoginPage.jsx`, `pages/Doctor/{DoctorSchedule,PatientManagement}.jsx`, `pages/Error/{NotFound,Unauthorized}.jsx`, `pages/Nurse/{NurseServiceManagement,PatientQueue}.jsx`, `pages/Patient/{MedicalHistory,ServiceCategories,ServiceList,ServiceSubcategories}.jsx`.

Fix hunks beyond lint:
| File | Fix hunks ported |
|---|---|
| `components/layout/Header.jsx` | dead `/contact` link removed, `admin` nav case, `/admin/profile` link hidden for admin |
| `components/ui/Button.jsx` | unused `asChild` removed |
| `components/ui/TestModePanel.jsx` | `process.env` -> `import.meta.env.DEV` |
| `components/ui/CreateDrugReceiptModal.jsx` | exam save errors surfaced (swallowing try/catch removed), `/v1/prescriptions`, error toast copy, unused icons |
| `pages/Admin/AnalyticsDashboard.jsx` | "Dữ liệu mẫu (Sample Data)" label + note, time-range toggle disabled, unused icons |
| `pages/Admin/PatientManagement.jsx` | `handleDeletePatient` implemented |
| `pages/Admin/ServiceManagement.jsx` | unused `services` state removed |
| `pages/Auth/RegisterPage.jsx` | unused imports |
| `pages/Doctor/DoctorDashboard.jsx` | `getWebSocketUrl`, case-block braces, regex escapes, unused `completeQueue`/imports (`React` kept for `React.cloneElement`) |
| `pages/Doctor/DoctorProfile.jsx` | broken avatar-upload removed, `formatDate` import, unused `user`/`CardTitle` |
| `pages/Home/HomePage.jsx` | unused imports |
| `pages/Home/QueueBoardPage.jsx` | `getWebSocketUrl('/ws/queues')`, unused import |
| `pages/Nurse/NurseDashboard.jsx` | missing `React` import (runtime crash), `getWebSocketUrl`, case-block braces, unused imports |
| `pages/Nurse/NurseProfile.jsx` | broken avatar-upload removed, unused `user`/imports |
| `pages/Patient/BookingForm.jsx` | `+07:00` appointment, `booking_queue_id` checkout, no `idempotency_key`/`Date.now()`, no silent fallback service, load/missing-service errors, checkout disabled until service loaded, `submittingRef` + `pageshow` guard |
| `pages/Patient/BookingHistory.jsx` | rewritten on HEAD markup: status column, `Continue payment`, 409 banner + `Book again`, single-flight runner, `pageshow` reset, history normalization |
| `pages/Patient/PatientDashboard.jsx` | pagination slice inlined into effect (exhaustive-deps), `React` kept, unused imports |
| `pages/Patient/PatientProfile.jsx` | medical-history `onChange` wired to `handleArrayChange`, placeholder, unused import |
| `pages/Patient/ServiceRegistration.jsx` | unused `Clock` |
| `pages/Payment/PaymentCancel.jsx` | unused `Button` import |
| `pages/Payment/PaymentSuccess.jsx` | refund-aware copy via `PAYMENT_SUCCESS_COPY`, status `received`, no "confirmed" claim |
| `routes/AppRoutes.jsx` | `AuthLoginRedirect` keeps `location.state`, `*` NotFound in role routes (`PageLoader` gradient restored to HEAD) |

### new-fix (16, kept)
`Dockerfile.prod`, `nginx.conf`, `src/context/auth-context.js`, `src/utils/{auth-cookie,ws-url,continue-payment,continue-payment-runner,payment-success-copy}.js`, `src/utils/{continue-payment,continue-payment-runner,payment-success-copy}.test.js`, `src/services/{auth,patient,staff,admin}-api.js`, `src/pages/Patient/booking-history-table.jsx`.
`booking-history-table.jsx` is recreated from the snapshot logic on HEAD table markup (own `formatDate`, inline `Button`), because the snapshot table is split with cards/format/button files that are redesign extractions.

### new-redesign (37, removed from fixes tree; present in snapshot + backup)
`src/styles/{tokens,components}.css`; `components/auth/credential-login-form.jsx`; `components/layout/{header-user-menu.jsx,nav-items.js}`; `components/ui/{StatCard,StatusPage}.jsx`, `components/ui/tones.js`; `hooks/useQueueBoard.js`; `pages/Admin/analytics/*` (5); `pages/Home/home-sections/*` (5); `pages/Home/queue-board/*` (4); `pages/Patient/booking-form/*` (6); `pages/Patient/patient-dashboard/*` (5); `pages/Patient/{booking-history-cards.jsx,booking-history-format.js,continue-payment-button.jsx}`.

### unchanged (13)
Includes `.dockerignore`, `.gitignore`, `README.md`, `public/*`, `jsconfig.json`, `package-lock.json`, `postcss.config.js`, `src/main.jsx`, `src/assets/react.svg`, `src/hooks/useDoctorQueues.js`, `src/components/ui/Layout.jsx`, `src/pages/Login/useLogin.js`.
`.dockerignore`, `.gitignore`, `README.md`, `public/*` are absent from the snapshot tgz (not deleted by any pass); HEAD versions kept.

## Judgement calls
1. Redesign bug fixes that are not in the 4 fix reports stayed redesign-only, so they are NOT in this tree: dynamic Tailwind classes (`bg-${color}-100`) in Nurse/Doctor/Patient dashboards and PatientProfile BMI/tags, nested `<a><button>` on error pages, status map for `pending payment`/`expired`/`in progress` on the patient dashboard, removed header bell badge.
2. `ProtectedRoute` redirect to `/patient/login` (was `/auth/login`) taken as a fix (pairs with the `AppRoutes` state-preserving redirect).
3. Visual copy/colour of `PaymentSuccess`/`BookingHistory` uses HEAD classes; only the logic and copy from pass 4/5 were ported.
4. Tailwind scales `warning/error/success/teal/primary` exist in HEAD `tailwind.config.js`, so badge classes in `continue-payment.js` resolve without the redesign tokens.
5. HEAD's hardcoded doctor list and fixed UUIDs in `BookingForm` remain (not a fix-report item).

## Not verified
- No runtime check: Docker, Postgres, Redis, RabbitMQ, Stripe, gateway not running; no browser smoke test of the fixes tree. Evidence is the three gates only. JSX flows (`BookingForm`, `BookingHistory`) are covered by build/lint, not DOM tests (no testing library in `package.json`).

## Unresolved questions
1. Should `booking-history-table.jsx` (new-fix, HEAD styling) be the pass-4 shape, or should the table stay inline in `BookingHistory.jsx`? Branch 2 overwrites it with the snapshot version either way.
2. Keep the dynamic-Tailwind-class bugs unfixed on branch 1 (current choice), or promote them to a fix commit?
3. The snapshot tgz lacks dotfiles and `public/`; confirm nothing there changed on the full branch (working tree showed them unmodified).
4. Branch 2 restore: `tar -xzf frontend-full-snapshot.tgz` over `frontend/` needs `useQueries.js` deleted and `src/styles/` + the 37 new-redesign files restored; `untracked.tgz` covers the new files.
