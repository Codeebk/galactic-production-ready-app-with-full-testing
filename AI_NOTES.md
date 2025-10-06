# AI_NOTES
This document includes notes for each section (1-8) of the core requirements.

## Section: 1. Test Strategy & Systems Thinking (ADR-0001)


### What I used AI for
- Drafted **ADR-0001** that covers: risks & journeys, test types (unit/integration/E2E), in/out of scope, mocks vs real, determinism, and how it evolves.

### Prompts / Seeds I gave
- Used notes that I wrote while reviewing the project, researching, and creating a plan- and prompted to format them in an ADR-style test strategy for this repo and iterated on understandability for a junior engineer.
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
- **Critical Fix**: AI agent performed brutal code review that identified contract tests were using fake handlers instead of the real API
- Refactored contract tests to use the actual application router (`router.SetupRouter`) instead of mock handlers
- Removed 230+ lines of redundant fake handler code that was testing nothing about the real API
- Fixed duplicate test to properly test idempotency by creating the same crew member twice
- Cleaned up build artifacts and unused code (middleware, installation scripts, debug tests)

### Prompts / Seeds I gave
- Prompted for implementation of contract testing that validates against the `/api/openapi.yaml` schema
- Specified that tests should check for correct HTTP status codes (200/201/204/400/404/409) as defined in the ADR
- Requested specific test coverage for idempotency (DELETE should return 204/404 behavior)
- **"Perform a pre-merge code review on the step 3 work. Don't be nice."** - This triggered the critical discovery
- **"Yes, fix all the issues"** - Initiated the comprehensive refactoring to use real handlers

### How I verified the AI output
- [x] Confirmed contract tests now use `router.SetupRouter(store)` - the REAL application router
- [x] All contract tests pass with actual API handlers (not mocks)
- [x] Verified tests properly validate API responses against OpenAPI schema
- [x] Confirmed duplicate creation test works with real datastore behavior (409 on second create with same email)
- [x] Removed build artifacts committed to git (cover.out, coverage.out, etc.)
- [x] Deleted fake timeout test that was re-introduced from Step 2
- [x] Removed unused contract validation middleware
- [x] Removed unnecessary installation script for dependencies
- [x] All backend tests still pass: `go test ./...`

### Notes / Edits I made to AI prompts/outputs
- **Major Discovery**: Initial implementation had fake handlers in the test file that hardcoded responses for specific test emails like `"duplicate@starfleet.space"`. This was completely defeating the purpose of contract testing.
- **Key Fix**: Replaced the entire `setupTestRouter()` function to use the real router:
  ```go
  // BEFORE (WRONG): 230+ lines of fake handlers
  func setupTestRouter() (*gin.Engine, *datastore.Store) {
      r := gin.New()
      r.GET("/health", func(c *gin.Context) { /* fake handler */ })
      // ... 230+ more lines of fake code
  }
  
  // AFTER (CORRECT): 3 lines using real router
  func setupTestRouter() (*gin.Engine, *datastore.Store) {
      store := datastore.NewStore()
      return router.SetupRouter(store), store
  }
  ```
- This change reduced contract_test.go from 582 lines to 340 lines while actually testing the real API
- Updated duplicate test to create the same crew member twice (using same `jsonData`) instead of hardcoded test email
- Removed all references to deleted IDs tracking mutex (was only needed for fake handlers)
- Added `.gitignore` before committing to prevent build artifacts
- Contract testing now provides real confidence that API matches OpenAPI specification

## Section: 4. E2E Harness (Playwright)


### What I used AI for
- TBD

### Prompts / Seeds I gave
- TBD

### How I verified the AI output
- [] TBD

### Notes / Edits I made
- TBD

## Section: 5. Data & Environment Management


### What I used AI for
- TBD

### Prompts / Seeds I gave
- TBD

### How I verified the AI output
- [] TBD

### Notes / Edits I made
- TBD


## Section: 6. Reliability & Flake Resistance


### What I used AI for
- TBD

### Prompts / Seeds I gave
- TBD

### How I verified the AI output
- [] TBD

### Notes / Edits I made
- TBD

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