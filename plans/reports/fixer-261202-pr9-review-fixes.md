# Fixer report: PR #9 (feat/ui-redesign), Track B

Worktree: scratchpad/ui-redesign-wt. Not pushed. Commits on top of 9d4a941:
- afcd462 fix(frontend): keep modal focus stable, trap Tab and lock body scroll
- 4443253 fix(frontend): drop invented queue board room and doctor, harden maskName
- 03b7c4d ci(frontend): add npm test script and run it in frontend job

## Items
| Item | Status | Notes |
|---|---|---|
| H1 Modal onClose via ref, effect deps `[isOpen]` | DONE | Modal.jsx |
| M1 Tab trap + body scroll lock/restore | DONE | Wrap logic extracted to `utils/focus-trap.js` (pure, testable). Previous body overflow restored on cleanup. Panel with no focusables swallows Tab. |
| M2 `test` script + CI `npm test` | DONE (deviation) | Script is `node --test src/utils/*.test.js`, not `node --test src/utils`. On Node 22+/24 a bare directory arg is treated as a module path and fails (`Cannot find module .../src/utils`); unquoted shell glob works on Node 20 (CI) and 24 (local). |
| L2 now-serving fallback `'—'` | DONE | room and doctor |
| L3 maskName `trim().split(/\s+/)` | DONE | Also blank/whitespace-only name now falls back to `Bệnh nhân` (previously produced `''`). |

## Gate (local, Node v24.21.0)
- `npm ci`: ok
- `npm run build`: pass
- `npm run lint`: 0 problems
- `npm test`: 25 tests, 25 pass (14 pre-existing + 11 new)

Not run: Docker, Postgres, Redis, RabbitMQ, Stripe are not running; irrelevant to this frontend-only track. `rtk` is not installed in this shell, plain commands used. No browser run of the Modal; focus behaviour (H1 re-render stealing, scroll lock) is verified by code reading only, only the pure Tab-wrap logic is unit-tested.

## Rule-to-test
| Rule | Test |
|---|---|
| Tab on last focusable wraps to first | focus-trap.test.js "Tab on last element wraps to first" |
| Shift+Tab on first wraps to last | "Shift+Tab on first element wraps to last" |
| Mid-list Tab left to browser | "Tab in the middle is left to the browser" |
| Focus outside panel pulled back in | "focus outside the panel is pulled back in" |
| Empty panel yields no target | "panel without focusables yields no target" |
| Single focusable wraps to itself | "single focusable wraps onto itself" |
| maskName masks given names | mask-name.test.js "masks given names..." |
| Double space never yields `undefined` (L3) | "double spaces never yield undefined" |
| Surrounding whitespace ignored | "surrounding whitespace is ignored" |
| Single word unchanged | "single word is returned as is" |
| Missing/blank name -> generic label | "missing or blank name falls back..." |
| Payment/continue-payment rules (existing) | continue-payment*.test.js, payment-success-copy.test.js, now gated in CI |

Untested: H1 ref/effect-deps behaviour, scroll lock, L2 fallback strings (JSX, need DOM/component test infra not present; adding jsdom/RTL judged out of scope).

## Unresolved questions
1. Accept the `src/utils/*.test.js` glob deviation from the plan's literal script (needed for Node 22+)?
2. Want a component test setup (vitest + RTL) to cover H1/M1/L2 for real? Not added (YAGNI, new deps).
3. Review Q1/Q4 (backend CI red on base; client-supplied `patient_id`) not in this track.
4. L1, L4, L5, L6, L7 not in plan scope, left untouched.
