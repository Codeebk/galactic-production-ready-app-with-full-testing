# START HERE

**Staff SDET Assessment - Galactic Crew Management**

---

## Run the Tests

```bash
make test              # All tests (backend + frontend + contract)
make test-e2e          # E2E tests (Playwright)
make verify-no-flakes  # Run tests 10x to verify stability
```

**Results:** All tests passing (Backend, Contract, Frontend, E2E). 0% flake rate.

---

## Documentation

**Primary Document:** `docs/assessment/AI_NOTES.md`  
→ Complete notes for all 8 requirements with AI usage documentation

**Test Strategy:** `docs/adr/01-requirement-1.md`  
→ ADR covering test strategy and systems thinking (Requirement 1)

**AI Safety:** `docs/assessment/AI_SAFETY_GUIDELINES.md`  
→ AI usage safety practices (Requirement 8)

---

## Assessment Requirements

| # | Requirement | Status | Evidence |
|---|-------------|--------|----------|
| 1 | Test Strategy & Systems Thinking | ✅ | `docs/adr/01-requirement-1.md` |
| 2 | Backend Testing Mastery | ✅ | `backend/internal/*/` (90.7% coverage) |
| 3 | API & Contract Testing | ✅ | `backend/internal/contracttest/` |
| 4 | E2E Harness (Playwright) | ✅ | `e2e/e2e/*.spec.ts` (8 tests) |
| 5 | Data & Environment Management | ✅ | `backend/internal/testfactory/`, `scripts/` |
| 6 | Reliability & Flake Resistance | ✅ | See AI_NOTES.md Section 6 |
| 7 | Observability & Debuggability | ✅ | `backend/pkg/middleware/request_id.go` |
| 8 | AI Tooling & Safety | ✅ | `docs/assessment/AI_NOTES.md` + `AI_SAFETY_GUIDELINES.md` |

**Stretch Goals:**
| # | Requirement | Status | Evidence |
|---|-------------|--------|----------|
| S4 | Frontend React Testing | ✅ | `frontend/src/test/api.test.ts` |

---

