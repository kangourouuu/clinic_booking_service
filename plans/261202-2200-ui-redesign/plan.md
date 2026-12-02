# UI Redesign (frontend)

Goal: redesign the whole patient, staff, admin, queue-board and payment UI with the ui-ux-pro-max skill. Learning project: keep the design-token approach explicit so it can be reused by a future native iOS app.

Owner: one redesign agent, `frontend/**` only. Start only after pass 5 frontend work is finished (no overlapping edits).

## Hard constraints
- No backend or API changes. Keep every route path, request, and response shape.
- Keep Vietnamese UI text. Do not change business copy except where layout requires it.
- Keep behavior: booking, reopen-and-pay ("Continue payment"), queue board live updates, payment success/cancel copy, role-based nav.
- Mobile-first. Works at phone width (16px gutter, no horizontal scroll) and on the TV queue board at 1080p.
- Accessible: contrast AA, visible focus, labels on inputs, keyboard navigation.
- Design tokens (colors, type scale, spacing, radius, elevation) defined once as CSS variables, with light and dark values. Components consume tokens only.
- No new runtime dependencies unless the skill's recommendation is clearly better and the reason is recorded.
- Files under 200 lines. Kebab-case names. No code comments.

## Deliverables
1. Design system doc: `docs/design-system.md` (tokens, type scale, components, usage rules).
2. Token file and shared UI primitives reused across pages.
3. Restyled pages for all routes in `frontend/src/routes/AppRoutes.jsx`.
4. Before and after screenshots of key pages (login, patient dashboard, booking form, queue board, admin dashboard) in `plans/reports/` as a short list, not embedded images.

## Verification
- `cd frontend && npm run build && npm run lint` exit 0.
- `cd frontend && node --test src/utils/*.test.js` passes.
- Check each route renders at 375px and 1280px width with no console errors.
- Report any route not checked.
