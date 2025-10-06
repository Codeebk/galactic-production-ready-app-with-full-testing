# ADR-0001: Test Strategy & Systems Thinking — Galactic Crew Management

**Status:** Proposed  
**Date:** 2025-09-27  
**Context:** We have a small app: React (Vite/TypeScript) frontend and Go (Gin) backend with an **in-memory** data store. The backend exposes REST endpoints (see `api/openapi.yaml`). The user’s main tasks are: view crew list, create/update a crew member, and delete a crew member. The backend sets timestamps with the current server time.

---

## Context

We want reliable tests that can be run the same way **locally and in CI**, with failures that are **easy to understand**. The biggest risks to cover first:

- **Data correctness:** prevent duplicate `comm_id`, validate inputs, correct HTTP codes (200/201/204/400/404/409).
- **Time-based flakiness:** timestamps use `time.Now()` -> they change every run.
- **State drift:** one test’s changes can break the next test if data isn’t isolated.
- **Contract drift:** frontend types may not match the OpenAPI schema.
- **Network variability:** frontend depends on backend being up.

Primary user journeys to protect:

1. **Roster browsing:** load `/`, see crew list (loading, empty, and error states).  
2. **Create crew:** open form → fill in → submit → success → new row appears.  
3. **Edit crew:** open existing member → change fields → save → row updates.  
4. **Discharge crew:** delete a member → confirm → row disappears.  
5. **Resilience:** if backend errors, user sees a helpful message and can try again.

---

## Decision

Use a **layered test strategy**:

- Emphasize **unit** and **integration** tests for fast feedback.
- Keep a **Playwright E2E** suite that hits the **real** in-memory backend.
- Make runs deterministic by controlling test data, avoiding exact timestamp comparisons, and waiting for **UI signals** instead of using sleeps.

### Scope

**In scope**
- CRUD flows for crew.  
- Form validation (required fields, `comm_id` format).  
- UI states: loading, empty, error.  
- API conformance to `api/openapi.yaml`.

**Out of scope (for now)**
- Performance, chaos, and deep security testing.  
- Cross-browser beyond Chromium.  
- Mobile/responsive layout checks.

### Test types & investment (what *you* will build)

- **Unit tests (high investment)**
  - Frontend: **[Stretch goal - minimal implementation]** Basic tests for `services/api.ts` to demonstrate frontend testing capability. Full component testing deferred due to time constraints.
  - Backend: handlers return correct status codes (200/201/204/400/404/409) and enforce uniqueness.
- **Integration tests (medium-high)**
  - **API contract tests:** call real handlers and validate responses match OpenAPI for each verb on `/api/crew`. Cover success and key errors.
  - **Frontend integration (component-level):** **[Deferred due to time constraints]** Render `CrewList` and `CrewForm` with a **mocked API layer** to verify loading/empty/error and submit flows. This would be prioritized in a real project but is a stretch goal for this assessment.
- **E2E tests (small count, but real value)**
  - 4–6 Playwright specs that execute the real flows against a real backend instance.
  - Optional low-churn visual snapshots for sanity (list header, empty state).

### Mocks vs. real services (when to use which)

- **Unit & frontend integration:** use **mocks** (route interception or msw/jest) to simulate success and failures (200/400/404/409) and latency.
- **API contract tests:** use the **real** Go handlers against the in-memory store.
- **E2E:** run against the **real** backend (no mocks). We want to catch wiring issues end-to-end.

### Determinism strategy (how to avoid flaky tests)

- **Fresh state per run:** start the backend clean. It seeds deterministic sample data.
- **Unique test data:** when creating a member, suffix fields with a unique id (e.g., `comm_id: "PW-" + Date.now()`).
- **Time assertions:** never compare exact timestamps. Instead check they exist and that `updated >= enlisted` when appropriate.
- **Explicit UI waits:** in E2E, wait for toasts, row counts, or specific selectors—**do not** use `waitForTimeout`.
- **Visuals:** fix viewport and font; snapshot small, stable areas only.

---

## Consequences

**Positive**
- Quick feedback from unit/integration; E2E verifies real wiring and UX.
- Lower flakiness due to data isolation and explicit waits.
- Clearer failures (traces/videos in Playwright).

**Negative**
- Less cross-browser coverage during the exercise.
- Some upkeep for mocks and schema validation as code evolves.

**Future evolution**
- Add **one more browser** in CI (Firefox) to catch obvious cross-browser issues.
- Add **basic a11y check** (axe) on the main pages during E2E.
- Use the **OpenAPI file to generate TS types** for the frontend so types stay in sync.
- Run a **small nightly E2E smoke** (just the 4 core flows) with retries and keep traces/videos.
- Add a **reset script/endpoint** to wipe and reseed data before test runs.

---

## What to implement now (step-by-step)

> **You can copy/paste these.** If something fails, read the error, don’t guess—failures should be actionable.

### 1) E2E (Playwright) — “happy path” first

**Playwright config (snippet)**
```ts
// playwright.config.ts
import { defineConfig } from '@playwright/test';

export default defineConfig({
  use: {
    baseURL: process.env.BASE_URL || 'http://localhost:5173',
    trace: 'on-first-retry',
    video: 'retain-on-failure',
  },
  reporter: [['html', { outputFolder: 'pw-report' }]],
  timeout: 30_000,
});
```

## Run commands

~~~bash

# Start both backend (:8080) and frontend (:5173)
make dev

# Or start them separately (two terminals)
make run-backend
make run-frontend

~~~

~~~bash
# Then run E2E (in another terminal)
BASE_URL=http://localhost:5173 npx playwright test
npx playwright show-report  # view the HTML report


~~~
~~~bash
# run unit tests with Make commands in Makefile.

~~~

---

## Spec skeletons to create

~~~
e2e/crew.list.spec.ts
e2e/crew.create.spec.ts
e2e/crew.update.spec.ts
e2e/crew.delete.spec.ts
~~~

---

## Example: create spec outline

~~~ts
import { test, expect } from '@playwright/test';

test('create crew member shows up in list', async ({ page }) => {
  const id = `PW-${Date.now()}`;

  await page.goto('/');
  await page.getByRole('button', { name: /add crew/i }).click();

  await page.getByLabel(/name/i).fill(`Playwright User ${id}`);
  await page.getByLabel(/comm id/i).fill(id);
  await page.getByLabel(/rank/i).selectOption('Ensign');
  await page.getByRole('button', { name: /save/i }).click();

  // Wait for success signal (toast or row)
  await expect(page.getByText(/created/i)).toBeVisible();
  await expect(page.getByRole('row', { name: new RegExp(id) })).toBeVisible();
});
~~~

> **Tip:** Always wait for a **specific** UI signal (toast, exact row text, etc.). Do **not** use `page.waitForTimeout`.

---

## 2) API contract tests (TypeScript hitting real server)

**Goal:** For each endpoint on `/api/crew`, assert **status code** and **response body shape** match OpenAPI. At minimum:

- `GET /api/crew` → 200, array shape  
- `GET /api/crew/:id` → 200 when exists; 404 when not  
- `POST /api/crew` → 201; **409** on duplicate `comm_id`; **400** on invalid input  
- `PUT /api/crew/:id` → 200 or 404  
- `DELETE /api/crew/:id` → 204 or 404

**Command:**
~~~bash
# with backend running
pnpm tsx tests/api/crew.contract.test.ts   # or: npx tsx tests/api/crew.contract.test.ts
~~~

**Minimal test snippet:**
~~~ts
import { strict as assert } from 'assert';

const BASE = process.env.BASE_URL || 'http://localhost:8080';

async function json(res: Response) {
  assert.ok(res.headers.get('content-type')?.includes('application/json'));
  return res.json();
}

(async () => {
  const list = await fetch(`${BASE}/api/crew`);
  assert.equal(list.status, 200);
  const data = await json(list);
  assert.ok(Array.isArray(data));
})();
~~~

> **Tip:** Generate unique `comm_id` values to avoid 409 unless you are **intentionally** testing 409.

---

## 3) Frontend integration tests (component-level)

**Render `CrewList` with a mocked API client:**
- Case A: server returns items → list renders  
- Case B: server returns empty array → empty state appears  
- Case C: server returns 500/404 → error state appears

**Render `CrewForm` with a mocked client:**
- Validate required fields and `comm_id` format  
- On success, “created” callback fires

Use existing test runner (Vitest/Jest). Keep each test tiny and focused.

---

## Acceptance criteria (you’re done when…)

- You can run E2E locally and in CI, and **all E2E specs** pass:
  ~~~bash
  make dev
  BASE_URL=http://localhost:5173 npx playwright test
  ~~~

- API contract tests cover every /api/crew verb (GET list/by id, POST, PUT, DELETE) and pass against the real server.
- Frontend integration tests cover:
CrewList: loading, empty, and error states
CrewForm: field validation and successful submit
- No fixed sleeps anywhere; all waits use clear UI signals (e.g., element visible, row count updated).
- Data is isolated: tests use unique IDs and clean up as needed so reruns don’t fail from leftovers.

---

## Common pitfalls (read this before you run)

- **Flaky waits:** if you ever write `waitForTimeout`, replace it with an assertion on an element or text.  
- **Duplicate IDs:** 409 errors usually mean you reused a `comm_id`. Suffix with `Date.now()` (or a uuid).  
- **Timestamp checks:** never assert exact timestamp values—assert existence/format or monotonicity.  
- **Backend not running:** Playwright will fail fast. Check Terminal A for server logs.

