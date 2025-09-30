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
- Created a contract testing framework that validates API responses against OpenAPI schema
- Implemented a schema validator utility that can validate both requests and responses
- Created comprehensive contract tests for all API endpoints
- Added middleware for real-time API validation during development
- Updated Makefile with contract testing targets

### Prompts / Seeds I gave
- Asked for implementation of API & Contract Testing following a minimalist MVP approach
- Provided the requirements from README.md which included validating payloads and status codes
- Emphasized the need to account for idempotency and safe retries

### How I verified the AI output
- [x] Checked that all imports and package references were valid for Go
- [x] Verified that the OpenAPI schema validator implementation uses a proper library (kin-openapi)
- [x] Made sure tests cover all API endpoints defined in the OpenAPI spec
- [x] Confirmed validation of both happy paths and error cases
- [x] Validated that tests specifically check for idempotent operations

### Notes / Edits I made
- Added comprehensive contract testing that validates API responses against OpenAPI schemas
- Implemented middleware that can validate API responses in real-time during development
- Created proper test cases for all endpoints including health check and CRUD operations
- Added specific test cases for idempotent operations (DELETE should be idempotent)
- Updated the Makefile to support contract testing as a separate target
- Documentation in README.md for the contract testing approach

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