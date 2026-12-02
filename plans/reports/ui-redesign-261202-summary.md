# UI Redesign Summary (frontend)

Status: DONE with gaps (see SKIPPED). Nothing committed, staged or pushed.
Environment: Docker, Postgres, Redis, RabbitMQ, Stripe and the API gateway were NOT running. Routes were checked in Chromium (Playwright) against Vite dev server (`:3000`) with `/api/**` and the WebSockets mocked in the browser session only. No mock data was added to the product code. The WS console error on the queue board is the missing backend, filtered out of the table below.

## Verification

| Check | Result |
|---|---|
| `cd frontend && npm run build` | exit 0 |
| `cd frontend && npm run lint` (`--max-warnings 0`) | exit 0 |
| `cd frontend && node --test src/utils/*.test.js` | 14 pass, 0 fail |
| Routes at 375px and 1280px | 47 route/viewport pairs, no horizontal overflow, no console errors or page errors |
| Continue payment (reopen returns 409, double click) | 1 reopen request, 409 copy shown, "Book again" link shown |
| Nurse and doctor dashboards with live WS data | render, 0 errors (a first run caught a bug I introduced in `QuickActionButton`; fixed) |

## Per-route status (375px / 1280px)

All rows: no overflow, no console errors. "Tokens" = restyled by the token layer and shared primitives only. "Rebuilt" = markup rewritten.

| Route | 375 | 1280 | Work |
|---|---|---|---|
| `/` | OK | OK | Rebuilt into 5 section files, hero CTA now links to `/patient/booking/new` (was dead), `tel:` hotline |
| `/queue-board` | OK | OK | Rebuilt, `data-theme="dark"`, `text-board` ticket, hook `useQueueBoard`. Checked at 1280 only for TV layout; 1920x1080 not captured |
| `/patient/login`, `/nurse/login`, `/doctor/login` | OK | OK | Rebuilt via `CredentialLoginForm` (3 pages share one form) |
| `/admin/login` | OK | OK | Rebuilt with shared `Input`/`Button` |
| `/auth/register` | OK | OK | Tokens only. Icon buttons got labels and 44px targets. 764 lines (not split) |
| `/payment/success`, `/payment/cancel` | OK | OK | Tokens, `.btn-*` links. Copy unchanged |
| `/unauthorized`, `*` (404) | OK | OK | Rebuilt via `StatusPage` |
| `/patient/dashboard` | OK | OK | Rebuilt (6 files), static status classes, tablist, button cards |
| `/patient/profile` | OK | OK | Tokens. Tab bar scrolls instead of overflowing. BMI and tag colors fixed (were dynamic classes) |
| `/patient/services`, `/services/category/:id`, `/services/subcategory/:id` | OK | OK | Tokens. Sub-routes checked only through the category list; `/services/category/:id` and `/subcategory/:id` NOT opened |
| `/patient/service-registration` | OK | OK | Tokens only. 479 lines (not split) |
| `/patient/booking`, `/booking/new`, `/booking/:serviceId` | OK | OK | Rebuilt (7 files), radio groups, labelled fields. Checked `/booking/7` |
| `/patient/bookings` | OK | OK | Rebuilt: cards below `md`, table at `md`+ |
| `/patient/medical-history` | OK | OK | Tokens |
| `/nurse/dashboard`, `/doctor/dashboard` | OK | OK | Shared `StatCard`, static tones |
| `/nurse/profile`, `/doctor/profile` | OK | OK | Tokens, scrolling tab bar |
| `/nurse/services`, `/nurse/queue`, `/doctor/schedule`, `/doctor/patients` | OK | OK | Tokens (these pages are thin placeholders) |
| `/admin/dashboard` | OK | OK | Rebuilt: tablist (top bar on phones, sidebar on `lg`), analytics split into 5 files, table forms use `.input-field` and wrapped labels |
| `/auth/login`, `/patient`, `/nurse`, `/doctor`, `/admin` | not opened | not opened | Redirect routes |

Interaction checks not done: keyboard walk through every page, screen reader pass, 1920x1080 TV capture, real data volumes (long names, 50+ rows), Admin create-forms submit.

## Tokens (source `frontend/src/styles/tokens.css`, mapped in `tailwind.config.js`)

- Color scales, light and dark: `primary` (cyan, 600 = `#0E7490`), `teal`, `success` (600 = `#047857`), `warning`, `error`, `neutral` (aliased to `gray-*` and `slate-*`), each 50..950.
- Semantic: `canvas`, `surface`, `surface-raised`, `ink`, `ink-muted`, `line`, `brand`, `brand-hover`, `on-brand`, `focus-ring`, `overlay`.
- Type: `--font-sans` (Inter), `--font-display` (Be Vietnam Pro), `--text-xs..5xl` (12 to 48px), `--text-board`, `--leading-body` 1.5, `--leading-tight` 1.25.
- Space: `--space-unit` 4px, `--space-gutter` 16px, `--space-gutter-lg` 32px, `--space-section` 48px, `--touch-target` 44px, `--container-max` 1280px.
- Radius: `--radius-sm/md/lg/pill`. Elevation: `--shadow-1/2/3`. Motion: `--duration-fast/base/slow`, `--ease-out`.
- Dark values exist and are opt-in through `data-theme="dark"`. Only the queue board uses it.
- Legacy aliases kept so unchanged markup stays on tokens: `rounded-medical*`, `shadow-soft*`, `shadow-medical*`, `font-medical`, `bg-medical-hero`.
- Contrast measured (AA): white on brand 5.4, white on error-600 4.8, ink-muted on surface 7.5, gray-500 on white 4.8, primary-700 on primary-100 6.5.

Docs: `docs/design-system.md`.

## Deliverables

1. `docs/design-system.md` (new).
2. `frontend/src/styles/tokens.css`, `components.css`, rewritten `tailwind.config.js`. Primitives: `Button`, `Card`, `Badge`, `Input/Textarea/Select`, `Modal`, `Loading`, `StatCard`, `StatusPage`, `CredentialLoginForm`, `Header`, `Footer`, `Layout`.
3. Routes restyled (table above).
4. Before and after list (PNG, not embedded), in `plans/reports/ui-redesign-261202-screenshots/`: `{before,after}-{login-patient,patient-dashboard,patient-booking,queue-board,admin-dashboard}-{375,1280}.png`. "Before" is the last commit (`HEAD`) built in a scratch copy, so it excludes uncommitted pass 5 work that is not visual. The scratch copy was deleted.

## Notable changes beyond styling

- Accessibility: skip link, `main#main-content`, labels bound to inputs, `aria-invalid`, dialog roles and Escape on `Modal`, tablists, 44px targets, `prefers-reduced-motion` plus `MotionConfig reducedMotion="user"`, focus ring on `:focus-visible`.
- Bugs fixed on the way: Tailwind dynamic classes (`bg-${color}-100`) that never rendered (patient and nurse/doctor dashboards, BMI); nested `<a><button>` on error pages; hover-only user menu (now click and keyboard); `bg-white` and gradients that would break dark.
- Dashboard status map now covers `pending payment`, `expired`, `in progress` (they showed "Không xác định").
- Removed the hardcoded "3" notification badge on the header bell (fake data, no handler); the bell itself is gone.
- Analytics weekday labels shortened to T2..CN (`Chủ Nhật` did not fit on phones). Only copy change.
- No new dependency. Font change (Poppins to Be Vietnam Pro) is a Google Fonts link in `index.html`, reason: Poppins and Atkinson lack the Vietnamese subset.
- No backend, route, request or response change.

## SKIPPED / not compliant

- Files still over 200 lines: `RegisterPage.jsx` (764), `ServiceRegistration.jsx` (479), `PatientProfile.jsx` (~440), `CreateDrugReceiptModal.jsx` (417), `DoctorDashboard.jsx` (~245), `hooks/useApi.js` (225), `AppRoutes.jsx` (203). Pre-existing; restyled via tokens but not split.
- Existing code comments in untouched files remain. New and rewritten files have none.
- Dead, unreferenced files `components/ui/{Layout,Sidebar,Topbar}.jsx`, `components/form/Input.jsx`, `pages/Login/*` were not touched (they import a missing `ThemeContext`).
- Pages not rebuilt (token skin only): register, service registration, profiles, medical history, service categories, nurse/doctor placeholder pages, `CreateDrugReceiptModal`. They may still carry dense raw-input markup and some small targets (dev-only TestModePanel and React Query devtools buttons are under 44px).
- Dark mode is verified only on the queue board.

## Unresolved questions

1. Dark theme: enable site-wide (needs a toggle and a contrast pass on every page), or keep it queue-board only?
2. Queue board shows hardcoded fallbacks `Phòng 101` and `BS. Nguyễn Văn A (CKI)` when the API omits room or doctor. Patients can see invented data. Remove the fallbacks (behavior change)?
3. `BookingForm` doctors are a hardcoded list with fixed UUIDs, and slots are always "available". Is a doctor/availability API planned?
4. Footer and `Tìm hiểu thêm` links point to routes that do not exist (`/services/general`, `/about`, ...) and fall to 404. Remove them or build the pages?
5. Is Be Vietnam Pro acceptable, or should fonts be self-hosted (Google Fonts is a runtime third-party request)?
6. Split the remaining over-200-line files in a follow-up pass?
7. Capture the TV board at 1920x1080 on the real display?
