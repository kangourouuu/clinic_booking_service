# Stacked PR split (option A)

Goal: two branches.
- `feat/microservices-architecture` (PR into `main`): backend, helm, compose, CI, env, render.yaml, plans, docs, and frontend BUG FIXES only. No redesign.
- `feat/ui-redesign` (PR into `feat/microservices-architecture`): frontend redesign on top. Its tree equals the full working-tree state.

Backups (do not delete): `/private/tmp/claude-501/-Users-kangourouuu-kangourouuu-clinic-booking-service/86caeb8d-5aa3-4d03-bc64-402646eefb01/scratchpad/backup/` (full-tracked.patch, untracked.tgz, frontend-full-snapshot.tgz).

Frontend fix sources (pass reports): fixer-261202-infra-frontend.md, fixer-261202-infra-pass2.md, fixer-261202-frontend-pass4-expired-checkout.md, fixer-261202-frontend-pass5-deadline.md. Redesign source: ui-redesign-261202-summary.md and docs/design-system.md.

Procedure for frontend fixes-only tree:
1. Base = `git show HEAD:<path>`.
2. Files touched only by fixes: take the fixed version from the full snapshot.
3. Files touched by both: start from the HEAD version and port only the fix hunks from the snapshot. Keep lint fixes (unused imports and vars) because the lint gate requires them.
4. Files touched only by the redesign: restore HEAD version. New redesign-only files are removed from the fixes tree.
5. New files that fixes need (utils, hooks, api modules) stay.
6. Gate on the fixes tree: `npm run build`, `npm run lint` (exit 0, no rules disabled), `node --test src/utils/*.test.js` all pass.

Commit plan (conventional, focused):
- feat(backend): security hardening
- feat(booking-payment): expired checkout, deadline, refund, reopen
- chore(infra): helm, compose, CI, env, render, Dockerfiles
- fix(frontend): API routes, cookies, websocket, booking form, lint
- docs/plans: plans and reports
Then branch 2: restore the full snapshot, commit `feat(ui): redesign frontend with design tokens`.
