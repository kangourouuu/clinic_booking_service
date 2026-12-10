# Design System

Source of truth: `frontend/src/styles/tokens.css` (values), `frontend/tailwind.config.js` (token → utility mapping), `frontend/src/styles/components.css` (shared component classes).
Components consume tokens only. No raw hex or raw Tailwind palette (`blue-500`, `red-600`) in pages.
Token names are platform-neutral so a native iOS app can mirror them 1:1 (color sets, text styles, spacing, corner radius, shadow, motion).

## Direction

Calm clinical. Cyan primary, health green for success, flat surfaces with 1px borders and light elevation. Source: ui-ux-pro-max design-system query (healthcare patient portal). Deviations from the query result:

| Query result | Used | Reason |
|---|---|---|
| Primary `#0891B2` | `primary-600` = `#0E7490` | White on `#0891B2` is 3.7:1 (fails AA). `#0E7490` is 5.4:1 |
| Accent `#059669` | `success-600` = `#047857` | White on `#059669` is 3.8:1. `#047857` is 5.5:1 |
| Neumorphism | Flat + border + elevation 1-3 | Style rated high accessibility risk |
| Atkinson Hyperlegible | Be Vietnam Pro (headings), Inter (body) | Atkinson has no Vietnamese subset; UI text is Vietnamese |

## Color tokens

Stored as space-separated RGB channels so Tailwind alpha works (`bg-primary-600/20`).

| Token | Light | Dark | Use |
|---|---|---|---|
| `--primary-50..950` | cyan scale, 600 = `0E7490` | tints 50-300 mixed into `canvas`; 700-900 = light text shades | Brand, links, focus, selected state |
| `--teal-50..950` | teal scale | same rule | Secondary accent |
| `--success-50..950` | green, 600 = `047857` | same rule | Paid, completed, available |
| `--warning-50..950` | amber, 600 = `B45309` | same rule | Pending, caution |
| `--error-50..950` | red, 600 = `DC2626` | same rule | Expired, failed, destructive |
| `--neutral-50..950` | slate, 400 = `5F6F86` | inverted | Aliased to `gray-*` and `slate-*` |
| `--canvas` | `F8FAFC` | `0B1220` | Page background |
| `--surface` / `--surface-raised` | `FFFFFF` | `111A2C` / `18233A` | Cards, menus, modals. `bg-white` is remapped to `--surface` |
| `--ink` / `--ink-muted` | `0F172A` / `475569` | `F1F5F9` / `B6C2D2` | Text |
| `--line` | `CBD5E1` | `334155` | Borders |
| `--brand` / `--brand-hover` / `--on-brand` | primary-600 / 700 / white | primary-600 / 500 / white | Filled actions |
| `--focus-ring` | `0891B2` | `67E8F9` | 3px outline on `:focus-visible` |
| `--overlay` | `0F172A` | `020617` | Modal scrim at 60% |

Tailwind: `bg-canvas bg-surface text-ink text-ink-muted border-line bg-brand text-on-brand outline-focus` plus the scales.

Checked contrast (light): ink on surface 17:1, ink-muted on surface 7.5:1, gray-500 on white 4.8:1, gray-400 on gray-50 4.9:1, white on brand 5.4:1, white on error-600 4.8:1, primary-700 on primary-100 6.5:1, success-800 on success-100 6.5:1, warning-800 on warning-100 6.4:1.

Dark theme is opt-in: put `data-theme="dark"` on a root element. Today only the queue board uses it. In dark, `*-700/800/900` flip to light shades for text on tinted backgrounds; do not use `hover:bg-*-700` for filled buttons inside a dark root (use `bg-brand hover:bg-brand-hover`).

## Typography

| Token | Value | Tailwind |
|---|---|---|
| `--font-sans` | Inter | `font-sans` |
| `--font-display` | Be Vietnam Pro | `font-display`, `font-medical` |
| `--text-xs..5xl` | 12, 14, 16, 18, 20, 24, 30, 36, 48 px | `text-xs..text-5xl` |
| `--text-board` | `clamp(3rem, 8vw, 9rem)` | `text-board` (queue ticket number) |
| `--leading-body` / `--leading-tight` | 1.5 / 1.25 | set by the font-size utilities |

Body is 16px. h1-h3 are responsive (`text-3xl md:text-4xl`, etc.) and inherit color from the parent, so headings on a brand surface stay readable.

## Spacing, radius, elevation, motion

| Token | Value | Utility |
|---|---|---|
| `--space-unit` | 4px (Tailwind scale) | `p-4`, `gap-6`, ... |
| `--space-gutter` / `--space-gutter-lg` | 16px / 32px | `px-gutter`, `.page-container` |
| `--space-section` | 48px | `py-section` |
| `--touch-target` | 44px | `min-h-touch min-w-touch` |
| `--container-max` | 1280px | `max-w-container` |
| `--radius-sm/md/lg/pill` | 6 / 10 / 16 / 9999 px | `rounded-sm/md/lg`, `rounded-full` |
| `--shadow-1/2/3` | resting / raised / overlay | `shadow-elevation-1/2/3` |
| `--duration-fast/base/slow` | 120 / 200 / 320 ms | `duration-fast/base/slow` |
| `--ease-out` | `cubic-bezier(.2,.7,.2,1)` | `ease-out` |

Legacy aliases kept so untouched markup still renders on tokens: `rounded-medical*`, `shadow-soft*`, `shadow-medical*`, `font-medical`, `bg-medical-hero`.

## Shared primitives

| Primitive | Where | Rules |
|---|---|---|
| `Button` | `components/ui/Button.jsx` | Variants primary, secondary, outline, ghost, danger, success, teal. Min height 44px. `loading` sets `aria-busy` and disables |
| `Input`, `Textarea`, `Select` | `components/ui/Input.jsx` | Label bound with `htmlFor`, `aria-invalid`, `aria-describedby`, error in `role="alert"` |
| `Card` family | `components/ui/Card.jsx` | Surface + border + elevation-1 |
| `Badge` | `components/ui/Badge.jsx` | Tint 100 background, 800 text |
| `Modal` | `components/ui/Modal.jsx` | `role="dialog"`, `aria-modal`, Escape closes, focus restored, bottom sheet on phones |
| `Loading` | `components/ui/Loading.jsx` | `role="status"` |
| `StatusPage` | `components/ui/StatusPage.jsx` | 403 and 404 |
| `CredentialLoginForm` | `components/auth/credential-login-form.jsx` | Patient, nurse, doctor login |
| CSS classes | `styles/components.css` | `.btn-*`, `.card`, `.input-field`, `.badge-*`, `.table-medical`, `.page-container`, `.skip-link`, `.link-medical` |

## Usage rules

1. Colors come from tokens: `bg-surface`, `text-ink`, `bg-brand`, or a scale (`bg-error-100 text-error-800`). Never raw hex.
2. Never build class names dynamically (`bg-${color}-100`); Tailwind cannot see them. Map status to full class strings.
3. Status is never color alone: pair with text or icon.
4. Interactive targets are at least 44px (`min-h-touch`). Icon-only buttons need `aria-label`.
5. Page shell: `Layout` (skip link, header, `main#main-content`, footer). Content width: `.page-container`. 16px gutter on phones.
6. Tables: below `md` render cards (see `pages/Patient/booking-history-cards.jsx`); `md` and up render the table in `overflow-x-auto`.
7. Motion: 120-320ms, opacity/transform only. `MotionConfig reducedMotion="user"` plus a global `prefers-reduced-motion` rule.
8. Queue board (TV, 1080p): `data-theme="dark"`, ticket number uses `text-board`, no hover-only information.
9. Files stay under 200 lines. Split by section; data goes in a sibling `.js` file.
