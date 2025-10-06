# AI_NOTES

**AI Tool Used:** Claude Sonnet 3.7 & 4.5 via GitHub Copilot (VS Code)

This document covers AI usage, prompts, and verification for all 8 core requirements.

---

## 1. Test Strategy & Systems Thinking

### AI Usage
Drafted ADR covering risks, test types, scope, mocks vs real services, and determinism strategy.

### Prompts
- "Format my test strategy notes into ADR-style documentation for this repo"
- Provided repo constraints: React+Vite+TypeScript, Go+Gin, OpenAPI spec
- "Use Makefile targets, set Playwright baseURL to :5173"

### Verification
- Cross-checked against README, Makefile
- Confirmed E2E baseURL points to frontend (5173), not backend (8080)
- Validated determinism rules (unique IDs, no sleeps, no timestamp assertions)

### Key Edits
- Corrected AI's baseURL error (:8080 → :5173)
- Updated ADR post-review to mark frontend tests as stretch goals
---

## 2. Backend Testing Mastery

### AI Usage
Generated test files, table-driven tests, and httptest patterns for API validation.

### Prompts
- "Implement comprehensive Go test suite following ADR guidelines"
- "Use dependency injection instead of monkey patching for time mocking"
- "Create table tests and httptest for handlers"

### Verification
- Ran `make test-backend` and `go test -race ./...`
- Verified 90.7% test coverage across models, datastore, handlers
- Confirmed tests are deterministic (no flakiness across runs)

### Key Edits
- Rejected AI's monkey-patching suggestion for `time.Now()` 
- Implemented Clock interface with dependency injection instead
- Fixed pointer vs value receiver for RealClock per Go conventions

---

## 3. API & Contract Testing

### AI Usage
Built contract testing framework validating API responses against OpenAPI spec using kin-openapi.

### Prompts
- "Implement contract tests validating against `/api/openapi.yaml`"
- "Test status codes (200/201/204/400/404/409) and idempotency"
- **"Perform pre-merge code review. Don't be nice."** ← Critical discovery
- "Fix all issues" ← Triggered refactor to use real router

### Verification
- Confirmed contract tests use `router.SetupRouter(store)` (real router, not mocks)
- All tests pass with actual API handlers
- Responses validated against OpenAPI schema
- Idempotency test verified (409 on duplicate email)

### Key Edits
- **Major Fix**: Initial implementation used 230+ lines of fake handlers. Replaced with real router (3 lines).
- Reduced contract_test.go from 582 → 340 lines while actually testing real API
- Removed hardcoded test emails, used actual datastore behavior

---

## 4. E2E Harness (Playwright)

### AI Usage
Created Playwright test suite covering CRUD lifecycle with semantic locators, explicit waits, and failure artifacts.

### Prompts
- "Implement Playwright E2E tests: recruit → edit → discharge flow"
- "Use semantic locators (getByRole, getByLabel), explicit waits, unique test data"
- "Configure webServer to auto-start backend and frontend"

### Verification
- All 8 tests pass (100% pass rate)
- Manually triggered failure to verify artifacts (screenshots, videos, traces)
- Validated complete CRUD lifecycle works
- Confirmed webServer auto-starts services

### Key Edits
- Fixed invalid email format (`TEST-12345` → `test-{timestamp}@test.starfleet.space`)
- Corrected locators to match actual DOM (`.crew-list-item` → `.crew-card`)
- Scoped button selectors to avoid ambiguity (22 buttons → specific modal button)

---

## 5. Data & Environment Management

### AI Usage
Built test factories with fluent builder pattern, store helpers, and idempotent setup scripts.

### Prompts
- "Create factory pattern for unique test crew members with atomic counters"
- "Build fluent builder API for deterministic test data"
- "Create idempotent setup/reset scripts for 'clone → one command → green'"

### Verification
- Factory tests pass (unique IDs, fluent API, deterministic timestamps)
- Store helpers verified (isolation, idempotency)
- Setup script checks dependencies and runs tests
- All backend tests pass including factories

### Key Edits
- Renamed `testx` → `testfactory` (package naming conflict)
- Renamed `MinimalStore()` → `SingleMemberStore()` (clarity)
- Added error handling (panic on setup failures)
- Created `.nvmrc` for Node version (single source of truth)

---

## 6. Reliability & Flake Resistance

### AI Usage
Documented anti-flake patterns already implemented, justified retry strategy.

### Prompts
- "Document flake resistance approach with code evidence"
- "Justify when retries are safe vs unsafe"
- "Create verification command for 0% flake rate"

### Verification
- Ran `make verify-no-flakes` (10 runs) - 100% pass rate
- Confirmed code examples match implementation
- Validated retry justification (unique IDs = safe retries)

### Key Edits
- Reduced from 312-line academic paper to ~150 lines
- Reorganized: Theory → Problem → Solution → Evidence

---

## 7. Observability & Debuggability

### AI Usage
Created request ID middleware, debugging workflows, artifact documentation.

### Prompts
- "Create request ID middleware (generate/accept UUIDs)"
- "Document debugging workflow: error → artifacts → logs → root cause"
- "Show request ID correlation between E2E tests and backend logs"

### Verification
- Request ID middleware tests pass
- Request IDs appear in response headers
- E2E test demonstrates request tracing
- Artifact locations documented

### Key Edits
- Scoped down AI's over-engineering (structured logging, distributed tracing)
- Added actual logging to handlers (CreateCrew, DeleteCrew) - initial implementation had middleware but no usage
- Fixed UUID validation (string length check → proper UUID parsing)

---

## 8. AI Tooling & Safety

### AI Usage
Used Claude Sonnet 3.7 throughout all steps for code generation, edge case discovery, refactoring, and debugging.

### Prompts
- Contextual: Provided full repo structure before requesting implementations
- Iterative: "Fix the race condition" → "Add mutex for thread safety"
- Constraint-based: "Use dependency injection, not monkey patching"
- Quality gates: "Do brutal code review, don't be nice" → Found critical issues

### Verification Strategy
- Compiled all Go code (`go build`, `go vet`)
- Ran full test suite after every change (`make test`, `go test -race ./...`)
- Manual code review before accepting AI suggestions
- Cross-referenced AI docs with actual implementation (caught fake examples)

### Privacy & Safety
- **No sensitive data**: Synthetic test data only (starfleet emails, fake names)
- **No secrets**: No API keys or credentials
- **Verification required**: Never merged AI code without testing
- **Incremental changes**: Small, testable changes over large rewrites

### Key AI Limitations Encountered
- Can't see rendered UI → Manual locator verification needed (Step 4)
- Optimistic documentation → Brutal reviews required (Step 7 fake logs)
- File corruption risk → Prefer single-file edits

---

## Post-Assessment: Code Review & Fixes

### AI Usage
Comprehensive code review identified gaps, implemented targeted fixes.

### Prompts
- "Review all 8 requirements. Don't be nice."
- "Fix issues. Frontend tests are stretch goals - minimal implementation only."

### Issues Fixed
1. **Missing frontend tests**: Added Vitest + 2 tests (API service)
2. **Broken Makefile**: Removed deleted script reference
3. **Build artifacts**: Added coverage.* to clean target
4. **ADR mismatch**: Added stretch goal markers for time constraints

### Verification
- `make test-frontend` works (2/2 tests pass)
- `make test-backend` passes
- `make test-contract` works (no broken references)
- ADR accurately reflects implementation

