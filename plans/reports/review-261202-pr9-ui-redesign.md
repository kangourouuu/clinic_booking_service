# Review: PR #9 `feat/ui-redesign` -> `feat/microservices-architecture`

Reviewer: fresh independent. Read-only. Head `9d4a941`, 94 files, +3390/-3608. Frontend + docs/plans only; no backend, no `services/*`, no `api*` files touched.

## Verified locally (head extracted to scratchpad, nothing in repo touched)
- `npm ci` + `vite build`: pass.
- `eslint src --max-warnings 0`: pass (0 errors, 0 warnings).
- `node --test src/utils/*.test.js`: 14/14 pass.
- Every Tailwind-looking class in `src` resolved against built CSS: 4 unresolved, all pre-existing on base (`bg-danger-600` dead Topbar, `max-w-8xl`, `text-md` x2).
- GitHub CI at review time: Frontend Build & Lint pending; Backend Test & Build FAIL, but base `731dde5` run is also FAIL, PR touches no backend.

## Merge blockers
None attributable to PR code. One High regression (H1) should be fixed before merge; it is small.

## Findings

### H1 High: Modal steals focus on every parent re-render, breaks prescription entry
- `frontend/src/components/ui/Modal.jsx:9-21` (new focus logic; effect deps `[isOpen, onClose]`, calls `panelRef.current?.focus()` at :12).
- Only consumer: `DoctorDashboard.jsx:224-225` passes inline `onClose={() => setCreateReceiptModalOpen(false)}` (new identity each render). Same page re-renders on every WS `queue_list/queue_updated/queue_added/queue_removed` (`DoctorDashboard.jsx:28-48`).
- Failure: doctor typing a drug receipt in `CreateDrugReceiptModal`; a queue WS message arrives -> parent re-renders -> effect cleanup refocuses trigger element, effect reruns and focuses dialog panel -> input loses focus mid-typing, keystrokes go nowhere. Base Modal had no focus code, so this is PR-introduced. Form state survives (local to modal component), so no data loss, but live clinic workflow breaks.
- Fix: read `onClose` through a ref, depend on `isOpen` only.
```
const onCloseRef = useRef(onClose)
onCloseRef.current = onClose
useEffect(() => {
    if (!isOpen) return undefined
    const previouslyFocused = document.activeElement
    panelRef.current?.focus()
    const onKeyDown = (event) => {
        if (event.key === 'Escape') onCloseRef.current()
    }
    document.addEventListener('keydown', onKeyDown)
    return () => {
        document.removeEventListener('keydown', onKeyDown)
        previouslyFocused?.focus?.()
    }
}, [isOpen])
```

### M1 Medium: `aria-modal` dialog has no focus trap, no scroll lock
- `Modal.jsx:28-33` declares `role="dialog" aria-modal="true"` but Tab walks out to header/page behind the overlay; body scrolls under it.
- Fix: trap Tab inside `panelRef` in the same keydown handler (wrap first/last focusable), set `document.body.style.overflow='hidden'` while open and restore in cleanup.

### M2 Medium: payment/continue-payment unit tests exist but are never run in CI
- `frontend/package.json` has no `test` script; `.github/workflows/ci.yml:61-70` only runs build + lint. `continue-payment.test.js`, `continue-payment-runner.test.js`, `payment-success-copy.test.js` (14 tests, pass locally) guard the reopen/checkout idempotency and "no false confirmation" copy rules, and PR restyles every consumer of them.
- Fix: add `"test": "node --test src/utils"` and a `npm test` step in the frontend job.
- No new tests added for new logic extracted by the PR (`use-booking-form.js`, `useQueueBoard.js`, `queue-board-format.js`). Behavior verified identical by diff read, so Medium not High.

### L1 Low: time-slot picker is a fake radiogroup
- `booking-form/schedule-picker.jsx:25-39`: `role="radio"` buttons with no arrow-key navigation or roving tabindex; 14 tab stops, keyboard/AT users get wrong radio semantics.
- Fix: use `<input type="radio" className="sr-only">` inside `<label>` like `doctor-picker.jsx:17-30`.

### L2 Low (pre-existing, carried): public queue board invents room/doctor
- `queue-board/now-serving-panel.jsx:13` falls back to `'Phòng 101'`, `:45` to `'BS. Nguyễn Văn A (CKI)'` when API omits fields. Public TV tells a patient the wrong room.
- Fix: fallback `'—'`.

### L3 Low (pre-existing, carried): `maskName` can print `undefined***`
- `queue-board/queue-board-format.js:2-5`: `split(' ')` on a name with double space yields `''`, `''[0]` is `undefined`.
- Fix: `name.trim().split(/\s+/)`.

### L4 Low (pre-existing, carried): chime leaks an AudioContext per WS message
- `hooks/useQueueBoard.js:10`: new `AudioContext` on every message, never closed. All-day TV board hits browser context limits (Safari ~4) and context starts suspended without a prior click, so chime silently stops.
- Fix: one lazily created context in a ref, `resume()` on sound-toggle click.

### L5 Low: mixed-language status/CTA copy
- `utils/continue-payment.js` labels and `patient/continue-payment-button.jsx:15` ("Continue payment", "Pending payment", "Book again") are English; rest of UI and dashboard `booking-status.js` Vietnamese. Test file pins English, so change both together.

### L6 Low (pre-existing, verified on base): dead links render NotFound
- Footer (`Footer.jsx:8-37`), `home-services.jsx:12-33` (`/services/general|specialist|lab|imaging`), `PatientLoginPage.jsx:43` (`/auth/forgot-password`) have no route in `AppRoutes.jsx`. Not a regression; redesign is a good moment to point services to `/patient/services`.

### L7 Low (pre-existing): fabricated admin metrics in product code
- `pages/Admin/analytics/analytics-sample-data.js` hard-codes revenue, ratings, doctor workload. Labelled "Dữ liệu mẫu" in `AnalyticsDashboard.jsx:15-19` and filters disabled, so honest, but conflicts with repo "no mocks" rule. Hide the tab until real API.

## Checked and OK (no defect)
- Routes: `AppRoutes.jsx` only changes a bg class; all `nav-items.js` hrefs match registered routes; `/patient/booking/new|:serviceId` intact.
- API contract: `apiServices.js`/`api.js` untouched. Calls kept verbatim: `GET /v1/catalog/services/:id` (gateway `/api/v1/catalog/*`, `catalog-service/main.go:75`), `POST /v1/bookings` (`booking-service/routes.go:29`), `POST /v1/payments/checkout` (`payment-service/main.go:121`, role patient), `GET /v1/queues/board` + WS `/ws/queues` (`routes.go:22-23`), `history`, `reopen`.
- Booking+payment: `use-booking-form.js` equals old `BookingForm` submit path line for line (submit guard ref, `pageshow` reset, payload fields, redirect-without-reset, error branch). Button disabled while `!service || serviceLoading`; `loading` disables via `Button`.
- Login pages (patient/doctor/nurse/admin): same payloads and response shape handling as base.
- Queue board: same endpoints, 15s poll, WS-triggered refetch, sound gating moved to ref (correct), fullscreen state now synced via `fullscreenchange` (improvement), debug `console.log` of WS payload removed.
- Secrets: diff scanned for keys/tokens/PEM/VITE secrets: none. `TestModePanel` still `import.meta.env.DEV`-gated. No new storage/cookie use.
- A11y basics present: skip-link + `#main-content`, labelled inputs with `aria-invalid/describedby`, 44px targets, `aria-current` nav, menu/Escape handling, `lang="vi"`, dark board via `data-theme`.

## Unresolved questions
1. Backend Test & Build fails on base `731dde5` too; is that known and non-gating for this PR?
2. Frontend CI job was still running; confirm green (local build/lint/tests green).
3. Is Modal intended to be reused beyond `CreateDrugReceiptModal`? If yes, M1 trap is worth doing now.
4. Hard-coded `DOCTORS` UUIDs and client-supplied `patient_id` in booking payload (`booking-options.js`, `use-booking-form.js`) are pre-existing; confirm booking-service ignores client `patient_id` and takes it from the JWT (not verifiable from this PR).
