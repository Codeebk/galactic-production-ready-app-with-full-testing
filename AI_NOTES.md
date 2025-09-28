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
- TBD

### Prompts / Seeds I gave
- TBD

### How I verified the AI output
- [] TBD

### Notes / Edits I made
- TBD

## Section: 3. API & Contract Testing


### What I used AI for
- TBD

### Prompts / Seeds I gave
- TBD

### How I verified the AI output
- [] TBD

### Notes / Edits I made
- TBD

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