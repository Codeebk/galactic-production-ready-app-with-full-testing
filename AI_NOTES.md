# AI_NOTES
This document includes notes for each section (1-8) of the core requirements.

## Section: 1. Test Strategy & Systems Thinking (ADR-0001)


### What I used AI for
- Drafted **ADR-0001** that covers: risks & journeys, test types (unit/integration/E2E), in/out of scope, mocks vs real, determinism, and how it evolves.

### Prompts / Seeds I gave
- Used notes that I wrote while reviewing the project, researching, and creating a plan- and prompted to format them in an ADR-style test strategy for this repo with clear, accessible language.
- Trained a GPT with full knowlege of the entire codebase & my new ADR
- Provided repo constraints: React + Vite + TypeScript; Go (Gin) with in-memory store; `api/openapi.yaml`.
- directed changes to:
  - Prefer **`make`** targets: `make dev`, `make run-backend`, `make run-frontend`, `make test`, `make test-backend`.
  - Set Playwright **baseURL** to **`http://localhost:5173`**, not `:8080`. (incorrect)

### How I verified the AI output
- [x] cross checked `README`, `PROJECT_README`, and `Makefile` files.
- [x] Commands use repo **Makefile** targets.
- [x] E2E baseURL is **5173** and run flow starts with `make dev`.
- [x] Required sections are present per the assignment.
- [x] Determinism rules: unique IDs, no fixed sleeps, no exact timestamp assertions.
- [x] Mocks limited to unit/integration (MSW / Go `httptest`); E2E hits the real in-memory backend.

### Notes / Edits I made
- Updated incorrect Playwright `baseURL`: **8080 → 5173** in config and examples.
- Run flow: use **`make dev`** (or `make run-backend` + `make run-frontend`) before tests.
- E2E command: `BASE_URL=http://localhost:5173 npx playwright test`.


## Section: 2. Backend (Go) Testing Mastery


### What I used AI for
- This is where I implemented the use of an AI agent in my editor running Claude Sonnet 3.7. This actually did a lot of the heavy lifting with creating test files, boiler plates, and even formatting and writing the tests that I requested. Having never written tests for a Go backend this proved very useful because I did not have to learn any new syntax. I just used my knowledge of the general way unit tests work.

### Prompts / Seeds I gave
- Initial prompt surveying the entire repo structure and requesting implementation of a comprehensive test suite following my ADR guidelines (exact prompt availible upon request)
- Follow-up prompts to fix issues with the tests like hanging tests and package declarations
- To avoid monkey patching in favor of dependency injection, asked for a replacement. 
- Requested help with Go-specific test patterns like table tests and httptest for API endpoint validation

### How I verified the AI output
- [x] manually reviewed and accepted all changes proposed by agent in all files
- [x] ran tests locally using the make targets to ensure they passed and were deterministic
- [x] verified test coverage reached acceptable levels across models, datastore, and handlers
- [x] checked that tests ran without flakiness using race detection
- [x] ensured no test logic was leaking into production code

### Notes / Edits I made
- Made a significant architectural improvement to the models/user.go file by introducing a Clock interface. This change was necessary because the original code had direct time.Now() calls embedded in business logic, making deterministic testing impossible.
- The Clock abstraction follows the dependency injection pattern, allowing us to swap the default system clock with a fixed test clock during tests while maintaining the same behavior in production.
- This pattern is a standard approach for testing time-dependent code in Go and provides several benefits:
  1. Tests become deterministic and reliable (same input = same output)
  2. No need for unsafe runtime assembly patching via monkey patching libraries
  3. The code is more explicit about its dependencies
  4. The tests are more maintainable and less brittle across Go version updates
- The changes maintain backward compatibility - all existing code continues to work exactly as before, but now with improved testability
- Added comprehensive test coverage for all key components: models (100%), datastore (100%), and handlers (72%)
- Fixed RealClock implementation to use value receiver instead of pointer receiver for consistency
- Added tests for GetAllCrew method to ensure complete coverage of the datastore

## Section: 3. API & Contract Testing


### What I used AI for
- Created a contract testing framework that validates API responses against the OpenAPI specification
- Designed a reusable schema validator utility using kin-openapi library to validate HTTP responses
- Implemented comprehensive contract tests covering all API endpoints with proper status code validation
- Fixed critical issues with error response formats and idempotent operations
- Reorganized contract testing code into a more maintainable structure with separate packages
- Created clear documentation explaining contract testing concepts

### Prompts / Seeds I gave
- Prompted for implementation of contract testing that validates against the `/api/openapi.yaml` schema
- Specified that tests should check for correct HTTP status codes (200/201/204/400/404/409) as defined in the ADR
- Requested specific test coverage for idempotency (DELETE should return 204 on first call, 404 on subsequent calls)
- Asked for help fixing corrupted contract test file that had syntax errors
- Requested guidance on best practices for thread-safe handling of deleted IDs for idempotency testing

### How I verified the AI output
- [x] Fixed corrupted contract_test.go file and validated syntax with `go vet`
- [x] Ran tests to ensure they pass consistently with `make test-contract`
- [x] Verified that all API endpoints from the OpenAPI spec are properly tested
- [x] Confirmed error responses include required "error" field in the JSON response
- [x] Tested idempotent operations by executing DELETE requests multiple times
- [x] Checked that schema validation correctly handles different response types
- [x] Validated thread safety of the deleted IDs tracking with `-race` flag

### Notes / Edits I made to AI prompts/outputs
- Requested changes to improve error handling with consistent error response format
- Adjusted prompt to ensure proper thread-safe handling of deleted IDs using a mutex
- Modified AI output to separate contract test logic from the validator utility
- Consolidated documentation to avoid redundancy between READMEs and other docs
- Refined example prompts to better clarify the idempotency requirements for DELETE operations
- Requested clearer explanations in the documentation to improve accessibility
- Considered using Pact for consumer-driven contract testing but opted for OpenAPI schema validation as it better fit our single-team project structure and provided sufficient validation against our API specification

## Section: 4. E2E Harness (Playwright)

### What I used AI for
- Installed and configured Playwright for E2E testing with proper TypeScript support
- Created comprehensive test suite covering the complete CRUD lifecycle (Recruit → Edit → Discharge)
- Implemented best practices including stable locators, explicit waits, and proper test isolation
- Configured automatic server startup in Playwright config to ensure tests run reliably
- Created clear documentation explaining E2E testing concepts and usage
- Set up failure artifacts (screenshots, videos, traces) for easier debugging
- Debugged test failures caused by invalid test data format (HTML5 email validation)

### Prompts / Seeds I gave
- Requested implementation of Playwright E2E tests following the ADR strategy (complete crew lifecycle: recruit, edit, discharge)
- Specified use of semantic locators (getByRole, getByLabel) rather than CSS selectors for stability
- Emphasized explicit waits over arbitrary timeouts to avoid flaky tests
- Requested unique test data generation using timestamps to ensure test isolation
- Asked for clear comments in tests to explain each step
- When tests failed, requested debugging assistance using network logging and console output

### How I verified the AI output
- [x] Installed Playwright and verified browser installation with `npx playwright install chromium`
- [x] Ran tests and confirmed they connect to the application successfully
- [x] **Verified ALL 8 tests pass completely (100% pass rate)**
- [x] Reviewed test structure follows best practices (semantic locators, explicit waits, unique IDs)
- [x] **Manually triggered test failure to verify artifact generation:**
  - Intentionally broke assertion in crew.create.spec.ts (expected wrong text)
  - Confirmed test failed with clear error message showing expected vs actual
  - Verified failure artifacts were generated: screenshot (365KB), video (331KB), error-context.md (27KB)
  - Reviewed HTML report showing visual playback and DOM snapshot at failure
  - Reverted changes and confirmed tests return to 100% pass rate
  - **Result:** Failure debugging workflow validated - artifacts provide actionable debugging info
- [x] Tested that tests use proper baseURL configuration from environment
- [x] Validated webServer configuration automatically starts backend and frontend
- [x] Verified complete CRUD lifecycle: CREATE → READ → UPDATE → DELETE all working

### Notes / Edits I made to AI prompts/outputs
- Troubleshot Node.js version compatibility (needed v22.20.0 for Vite)
- **KEY TEST FIX:** Directed AI to debug failing test assertions. Root cause: test data used invalid email format ("TEST-12345") but `comm_id` field has `type="email"` validation. Solution: use valid email format `test-{timestamp}@test.starfleet.space`. This fixed all test failures.
- Updated button locators to match actual UI text ("Recruit", "✅ Update File", "⚠️ Discharge")
- Fixed crew selectors from `.crew-list-item` to `.crew-card` (UI uses grid layout, not table)
- Scoped button selectors to modal context to avoid ambiguity (22 "Update File" buttons on page)
- Added webServer configuration to auto-start backend/frontend before tests
- Created Makefile targets for various test modes (headed, UI, debug, report)
- **RESULT:** Complete critical flow (RECRUIT → EDIT → DISCHARGE) with 100% test pass rate (8/8 tests)

## Section: 5. Data & Environment Management


### What I used AI for
- Created test data factories with fluent builder pattern for deterministic test data generation
- Implemented store helper utilities for creating isolated test environments
- Built idempotent setup and reset scripts for "clone → one command → green" experience
- Designed comprehensive documentation for data management best practices
- Created test utilities that ensure test isolation and prevent flakiness from shared state

### Prompts / Seeds I gave
- Requested factory pattern implementation for generating unique test crew members with atomic counters
- Asked for fluent builder API to create readable, maintainable test data
- Specified need for deterministic testing with fixed clocks for timestamp control
- Requested idempotent store helpers (ClearStore, PopulateStore, StoreWithCrew)
- Asked for setup script that checks dependencies, installs packages, and verifies with tests
- Requested reset script for cleaning build artifacts (normal and deep clean modes)
- Specified Makefile targets for setup and reset operations

### How I verified the AI output
- [x] Ran factory tests to verify unique ID generation and fluent API functionality
- [x] Tested CrewMemberBuilder with various customization combinations
- [x] Verified deterministic crew member creation with fixed clocks
- [x] Confirmed SampleCrewMembers creates diverse test data
- [x] Tested store helper functions (ClearStore, PopulateStore, StoreWithCrew)
- [x] Verified store isolation - each test gets independent store
- [x] Confirmed ClearStore is idempotent (safe to call multiple times)
- [x] Tested setup script checks Go/Node.js versions and installs dependencies
- [x] Verified reset script cleans artifacts without errors
- [x] Ran all backend tests including new testx package (100% pass rate)
- [x] Confirmed factories work with existing tests without breaking them

### Notes / Edits I made
- **REFACTORING:** Renamed `backend/internal/testx/` to `backend/internal/testfactory/` to avoid confusion with `handlers/testx/`
- Created `backend/internal/testfactory/factories.go` with CrewMemberBuilder using atomic counter for unique IDs
- Implemented convenience functions: QuickCrewMember(), CrewMemberWithCommID(), DeterministicCrewMember()
- Created `backend/internal/testfactory/store_helpers.go` for store management
- **IMPROVEMENT:** Renamed MinimalStore() → SingleMemberStore() and added EmptyStore() for clarity
- **FIX:** Added panic on error in SingleMemberStore() instead of silently returning broken store
- Built `scripts/setup.sh` with dependency checks, installation, build, and test verification
- **IMPROVEMENT:** Updated setup.sh to read Node version from `.nvmrc` instead of hardcoding
- Built `scripts/reset.sh` with normal and deep clean modes (--deep removes node_modules)
- **ONE-COMMAND EXPERIENCE:** Added `make quick-start` target that runs setup + starts services
- **DOCUMENTATION:** Created `SETUP_README.md` - comprehensive setup guide with troubleshooting
- **DOCUMENTATION:** Created `backend/internal/testfactory/README.md` - detailed API reference and examples
- Added setup, reset, and quick-start targets to Makefile
- Created `.nvmrc` file to specify Node.js version (22.20.0)
- **ACCURACY:** Changed setup.sh success message from "Setup complete" to "Dependencies installed" (more accurate since services still need to be started manually)
- Fixed duplicate Makefile targets that were causing warnings
- All factory and store helper functions are thoroughly tested with dedicated test files

## Section: 6. Reliability & Flake Resistance


### What I used AI for
- Created clear, concise flake resistance strategy document
- Documented anti-flake patterns already implemented in Steps 1-5
- Justified retry strategy with clear safe vs. unsafe criteria
- Added verification command to prove 0% flake rate

### Prompts / Seeds I gave
- "Document our flake resistance approach"
- "Show code evidence of anti-flake patterns, don't just describe theory"
- "Justify when retries are safe vs. dangerous with specific examples"
- "Create a simple verification command to prove no flakes"

### How I verified the AI output
- [x] Ran `make verify-no-flakes` (10 consecutive runs) - 100% pass rate
- [x] Reviewed doc for clarity (clear examples, no jargon)
- [x] Verified code examples match actual implementation
- [x] Confirmed retry justification is sound (unique IDs = safe retries)
- [x] Checked doc length is appropriate (~150 lines, not 300+)

### Notes / Edits I made
- Created `docs/FLAKE_RESISTANCE.md` - concise, practical doc with clear examples
- **MVP APPROACH:** Focused on what staff SDET would deliver in 20-30 min, not over-engineer
- **KEY INSIGHT:** Step 6 is mostly showing work we already did in Steps 1-5:
  - Unique IDs (Step 5 factories)
  - Explicit waits (Step 4 Playwright)
  - Test isolation (Step 2 backend tests)
  - Deterministic time (Step 5 WithFixedClock)
- **RETRY JUSTIFICATION:** 
  - E2E: 2 retries in CI (safe - unique IDs prevent duplicates)
  - Backend: 0 retries (fast, deterministic, no need)
- Added `make verify-no-flakes` target to prove stability
- **DOC STRUCTURE:** Problem → Solution → Code Evidence (easy to skim)
- Included pre-commit checklist for test quality verification
- **RESULT:** Concise doc proving we understand and prevent flakes

## Section: 7. Observability & Debuggability


### What I used AI for
- TBD

### Prompts / Seeds I gave
- TBD

### How I verified the AI output
- [] TBD

### Notes / Edits I made
- TBD

## Section: 8. AI Tooling & Safety


### What I used AI for
- TBD

### Prompts / Seeds I gave
- TBD

### How I verified the AI output
- [] TBD

### Notes / Edits I made
- TBD