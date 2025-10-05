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
- **AI ERROR FIX:** AI initially suggested Playwright baseURL as `http://localhost:8080` (backend port). Corrected to `http://localhost:5173` (frontend port) since E2E tests interact with the UI, not the API directly.
- **CLARIFICATION:** AI's run instructions were ambiguous. Specified explicit command sequence: `make dev` first, then run Playwright tests.
- **REASONING:** Frontend serves the UI that Playwright automates, so tests must point to Vite dev server (5173), not Go API (8080).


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
- **REJECTED AI APPROACH:** AI initially suggested using a monkey-patching library to mock `time.Now()` in tests. Rejected this as unsafe and brittle (breaks across Go versions).
- **ALTERNATIVE IMPLEMENTED:** Introduced Clock interface with dependency injection instead. This is the idiomatic Go approach for time-dependent testing.
- **REASONING:** Dependency injection is explicit, type-safe, and maintainable. Monkey patching is implicit runtime magic that can break unexpectedly.
- **TRADE-OFF:** Required minimal production code changes (add Clock parameter to NewCrewMember), but gained deterministic testing without unsafe hacks.
- **AI GUIDANCE FIX:** AI suggested pointer receiver for RealClock. Changed to value receiver for consistency with Go conventions (stateless implementations use value receivers).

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

### Notes / Edits I made
- **AI OMISSION:** AI didn't include error response validation. Added requirement that all error responses must have `"error"` field to match OpenAPI spec.
- **RACE CONDITION FIX:** AI's initial idempotency tracking for DELETE wasn't thread-safe. Added mutex to prevent race conditions in concurrent tests.
- **ARCHITECTURE DECISION:** Evaluated Pact for consumer-driven contracts vs OpenAPI validation. Chose OpenAPI because:
  - Single-team project (no consumer/provider split)
  - OpenAPI spec already exists and is source of truth
  - Simpler tooling for this use case
- **REASONING:** Pact is overkill for monorepo with single team. OpenAPI validation is sufficient and matches our existing workflow.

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

### Notes / Edits I made
- **CRITICAL BUG FIX:** AI generated test data with invalid email format (`TEST-12345`). Tests failed because HTML5 `<input type="email">` validation rejected it. Changed to valid format: `test-{timestamp}@test.starfleet.space`.
- **LOCATOR CORRECTIONS:** AI used generic selectors (`.crew-list-item`) that didn't match actual UI. Updated to match real DOM structure (`.crew-card` grid layout).
- **AMBIGUITY FIX:** AI's button selector matched 22 buttons on page. Scoped to modal context to select the correct one.
- **REASONING:** AI can't see the actual rendered UI, only the code. Manual verification against running app caught these mismatches.
- **ENHANCEMENT:** Added webServer config so Playwright auto-starts services. AI initially required manual `make dev` step - this automates it.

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
- **NAMING CONFLICT:** AI initially used `testx` package name, which conflicted with existing `handlers/testx/`. Renamed to `testfactory` for clarity.
- **POOR NAMING:** AI suggested `MinimalStore()` function. Renamed to `SingleMemberStore()` because "minimal" is vague - does it mean empty or one item? "Single" is explicit.
- **ERROR HANDLING:** AI's SingleMemberStore silently ignored creation errors. Changed to panic - if test setup fails, test should fail loudly, not continue with broken state.
- **HARDCODED VERSION:** AI hardcoded Node v22.20.0 in setup.sh. Created `.nvmrc` as single source of truth and updated script to read from it.
- **MISLEADING MESSAGE:** AI's setup script said "Setup complete!" but services weren't started. Changed to "Dependencies installed and tests passing!" for accuracy.
- **REASONING:** These changes improve code clarity and prevent subtle bugs from ignored errors or incorrect assumptions.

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
- **SCOPE REDUCTION:** AI initially generated 312-line academic paper on flake resistance. Reduced to ~150 lines
- **KEY REALIZATION:** Step 6 doesn't require new code - we already implemented anti-flake patterns in Steps 1-5.
- **STRUCTURE CHANGE:** AI organized by theory. Reorganized as Problem → Solution → Code Evidence for faster comprehension.
- **REMOVED:** Verbose explanations, academic references, over-engineered retry framework proposals.
- **KEPT:** Concrete code examples, retry justification, verification command, pre-commit checklist.

## Section: 7. Observability & Debuggability ✅


### What I used AI for
- Created request ID middleware for correlating requests across logs
- Built observability guide with debugging workflows and artifact locations
- Demonstrated request ID usage in E2E health check test
- Documented actionable error message patterns

### Prompts / Seeds I gave
- "Create request ID middleware that generates/accepts UUIDs"
- "Show how to correlate E2E tests with backend logs using request IDs"
- "Document where to find failure artifacts (screenshots, traces, videos)"
- "Create debugging workflow: error → artifacts → logs → root cause"

### How I verified the AI output
- [x] Ran request ID middleware tests - 100% pass
- [x] Verified request ID appears in response headers
- [x] Tested UUID generation when no ID provided
- [x] Confirmed all backend tests still pass with new middleware
- [x] Created example E2E test demonstrating request tracing
- [x] Documented artifact locations (playwright-report, test-results)

### Notes / Edits I made
- **MVP FOCUS:** AI wanted to add structured logging library, distributed tracing, and correlation ID propagation. Scoped down to just request IDs.
- **REASONING:** This is a 20-30 min step. Request IDs solve 80% of the debugging problem with 20% of the effort. Distributed tracing is overkill for a single-service app.
- **CRITICAL FIX AFTER CODE REVIEW:** Initial implementation had request ID middleware but NO handlers actually logging with it. Added logging to CreateCrewMember and DeleteCrewMember handlers to demonstrate actual usage.
- **UUID VALIDATION FIX:** Test initially just checked string length (36 chars). Fixed to actually parse UUID to verify valid format.
- **DOCUMENTATION HONESTY:** Updated docs to accurately reflect which handlers log request IDs (CreateCrew, DeleteCrew) vs which use default Gin logger (others). No fake examples.
- **TRADE-OFF:** Could add request ID to all handlers and configure Gin's logger formatter, but kept scope minimal for assessment timing (20-30 min). Demonstrated the pattern in 2 handlers as proof of concept.

## Section: 8. AI Tooling & Safety ✅


### What I used AI for
- **Meta-Analysis**: Used AI (Claude Sonnet 3.7 in VS Code) throughout all 7 previous steps to accelerate development
- **Code Generation**: Generated test frameworks, middleware, factories, and configuration files
- **Edge Case Discovery**: AI helped identify missing error cases (e.g., duplicate comm_id handling, context timeouts)
- **Refactoring**: AI suggested design patterns (Clock interface, factory pattern, fluent builders)
- **Documentation**: AI drafted ADRs, setup guides, and technical documentation
- **Debugging**: AI helped diagnose file corruption, race conditions, and test failures
- **Privacy Review**: Analyzed codebase to ensure no sensitive data in prompts or generated code

### Prompts / Seeds I gave
**Throughout this assessment, I used these AI interaction patterns:**

1. **Contextual Prompts**: Provided full repo structure and constraints before requesting implementations
2. **Iterative Refinement**: "Fix the race condition in idempotency tracking" → AI adds mutex
3. **Constraint-Based**: "Use dependency injection instead of monkey patching for time mocking"
4. **Verification-Driven**: "Run tests and show me the failures" → AI debugs based on actual output
5. **Quality Gates**: "Do a brutal code review, don't be nice" → AI finds critical issues (missing logging, fake docs)

**Specific AI Tool Configuration:**
- **Model**: Claude Sonnet 3.7 (via GitHub Copilot in VS Code)
- **Context**: Full workspace access, file reading, terminal execution
- **Verification**: Always ran tests after AI-generated code, manually reviewed all changes

### How I verified the AI output
**Verification Strategy Applied to ALL AI-Generated Code:**

- [x] **Compilation Check**: Ensured all Go code compiles without errors (`go build`, `go vet`)
- [x] **Test Execution**: Ran full test suite after every AI change (`make test`, `make test-backend`)
- [x] **Race Detection**: Validated thread safety with `go test -race ./...`
- [x] **Manual Code Review**: Read every line of AI-generated code before accepting
- [x] **Behavioral Testing**: Manually tested features in browser/API to verify correctness
- [x] **Documentation Accuracy**: Cross-referenced AI docs with actual implementation (caught fake examples in Step 7)
- [x] **Integration Testing**: Verified AI changes didn't break existing functionality
- [x] **Performance Check**: Ensured no obvious performance regressions (e.g., no N+1 queries)

**Red Flags That Triggered Manual Fixes:**
- AI hallucinated log examples that didn't match code → Fixed in Step 7
- AI used string length check instead of UUID parsing → Fixed UUID validation
- AI created file corruption during multi-replace → Manually fixed imports
- AI suggested monkey patching → Rejected for dependency injection

### Privacy & Safety Safeguards

**Data Privacy:**
- ✅ **No Sensitive Data**: Codebase uses only synthetic/test data (starfleet emails, fake crew names)
- ✅ **No Secrets**: No API keys, tokens, or credentials in code or prompts
- ✅ **Public Repo Safe**: All code can be safely committed to public repositories
- ✅ **No PII**: Test data contains no personally identifiable information

**AI Safety Practices:**
- ✅ **Verification Required**: Never merged AI code without testing and manual review
- ✅ **Incremental Changes**: Used AI for small, testable changes rather than large rewrites
- ✅ **Rollback Ready**: Git commits after each step enable easy rollback if AI introduces bugs
- ✅ **Test Coverage**: AI-generated code is always covered by tests to catch regressions
- ✅ **Code Ownership**: Understood all AI-generated code before accepting (no blind trust)

**Known AI Limitations Encountered:**
1. **Can't See UI**: AI doesn't know actual DOM structure → Manual verification required (Step 4 locator fixes)
2. **Optimistic Documentation**: AI tends to document ideal state, not actual state → Brutal reviews needed (Step 7)
3. **File Corruption Risk**: Multi-file edits can corrupt imports → Single-file edits safer
4. **Pattern Over-Application**: AI loves design patterns even when simple code is better → Push back on complexity

### Notes / Edits I made

**Key Insight: AI Accelerates, Humans Verify**

This assessment demonstrates a **trust-but-verify** approach to AI tooling:

- **What AI Did Well:**
  - Generated boilerplate code (test files, factories, middleware) 10x faster than manual
  - Suggested Go idioms I didn't know (table-driven tests, httptest patterns)
  - Identified edge cases I missed (context timeouts, race conditions)
  - Formatted documentation consistently
  
- **What Required Human Oversight:**
  - Architectural decisions (Clock interface vs monkey patching, OpenAPI vs Pact)
  - Quality standards (brutal code review revealed missing logging)
  - UI verification (AI can't see rendered frontend)
  - Naming clarity (renamed vague function names)
  - Scope control (prevented over-engineering)

**Time Savings:**
- **Estimated AI Acceleration**: ~40% faster than without AI
- **Where AI Helped Most**: Steps 2-5 (code generation, factories, setup scripts)
- **Where AI Helped Least**: Step 1 (strategy/thinking), Step 6 (realized no new code needed)

**Would I Use AI Differently Next Time?**
- **YES**: Request smaller, more atomic changes to avoid file corruption
- **YES**: Do brutal code reviews earlier to catch "documentation theater"
- **NO**: Won't blindly trust AI-generated tests without running them
- **NO**: Won't skip manual verification of AI-generated documentation

**Privacy Note:**
This entire codebase uses synthetic data only. No company secrets, real user data, or proprietary algorithms were shared with AI during this assessment.