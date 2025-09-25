# Candidate Instructions

## 📗 Problem Brief & Business Context

This is an SDET take‑home focused on testing depth. Your goal is to design and implement a pragmatic, end‑to‑end test strategy and harness for a small Galactic Crew Management app. We’re evaluating how you identify risks, choose the right test types (unit, contract, E2E), and build reliable, maintainable tests that pin down behavior across API and UI layers.

Use the provided API contract as the source of truth. Center your work on the testability of key journeys: view roster, view a member’s record, recruit, edit, discharge, and verify system health. Emphasize deterministic data, precise assertions for status codes and payloads, idempotent create/update flows, flake resistance, and thoughtful handling of timeouts/cancellation. Optimize for a “clone → one command → green” experience with actionable failure artifacts. Thoughtful use of AI to accelerate your work is encouraged—document prompts/seeds and how you verified AI output in `AI_NOTES.md`.

## ⏱️ Timebox

**Target: 6–8 hours**

- Do the Core first
- If time remains, pick any Stretch items

## 📋 Assumptions

You may make reasonable assumptions; document them briefly in your strategy doc.

## 📦 What to Submit

1. **Code/tests** plus a short **Strategy/ADR** (PDF or markdown)
2. **AI_NOTES.md** with prompts, seeds/versioning, and how you verified AI output
3. **Short README** with:
   - Setup instructions
   - One-command run
   - How to reproduce failures
   - Where to find artifacts

## 🛠️ What We Provide

- Repo skeleton with a small Go service + minimal UI
- A couple of endpoints
- Fake data source
- Basic OpenAPI file
- **Note:** No real secrets; data is synthetic

## ❌ What's Not Required

- Pixel-perfect UI
- Broad performance testing
- Fully production-grade CI
- 100% test coverage

**Focus:** Depth over breadth

# 🎯 Core Requirements

**Aim for ~5–6 hours, 80% of score**

## 1. Test Strategy & Systems Thinking (≈45–60 min) — **8 pts**

**Deliverable:** 1–2 page brief (ADR style)

**Must cover:**

- Risks & user journeys
- Test types to invest in (unit/integration/E2E)
- In/out of scope
- Mocks vs. real services
- Determinism strategy
- How this evolves post-exercise

---

## 2. Backend (Go) Testing Mastery (≈90–120 min) — **18 pts**

Build table-driven unit tests and small HTTP/service tests (e.g., with `httptest`). Cover context timeouts and cancellation paths, and demonstrate thoughtful coverage of edge cases. Favor clean fixtures/builders and deterministic results.

---

## 3. API & Contract Testing (≈30–45 min) — **8 pts**

Add contract-level assertions (OpenAPI/schema checks) that validate payloads and status codes for both happy and negative paths. Account for idempotency and safe retries where appropriate.

---

## 4. E2E Harness (Playwright) (≈90–120 min) — **18 pts**

Create a small but solid Playwright suite that exercises 1–2 critical flows (e.g., recruit, edit, discharge). Use stable locators, explicit waits (no sleeps), and produce useful failure artifacts (screenshots/videos/traces).

---

## 5. Data & Environment Management (≈30–45 min) — **8 pts**

Provide deterministic seeds/factories and minimal scripts (or Docker/Compose) to spin up dependencies. Make setup/cleanup idempotent to enable a reliable "clone → one command → green" experience.

---

## 6. Reliability & Flake Resistance (≈20–30 min) — **6 pts**

Document and implement approaches to mitigate flakiness (timing, eventual consistency, external dependencies). Use retries only when safe and justify tradeoffs briefly.

---

## 7. Observability & Debuggability (≈20–30 min) — **6 pts**

Include request IDs/test IDs in logs and ensure failures surface actionable messages with links to artifacts when possible to minimize time-to-triage.

---

## 8. AI Tooling & Safety (≈45–60 min) — **8 pts**

Demonstrate purposeful AI use (e.g., generating realistic test data, discovering edge cases, or refactoring helper code). Include `prompts/` or `AI_NOTES.md` with prompts, seeds/versioning, verification steps, and privacy safeguards.

# 🎯 Stretch Goals

**Do any subset if time remains, ~1–2 hours, 20% of score total**

Each stretch area is up to **5 pts**. Make them optional; candidates choose based on interest.

---

## S1) Non-Functional / Perf Check (≈30–45 min) — **5 pts**

Add a small smoke perf probe (e.g., k6/autocannon for API or basic page timing for TTI/LCP proxy) and provide a brief budget/readout.

---

## S2) Concurrency in Go (≈45–60 min) — **5 pts**

Implement a small concurrent path (or simulated workload) with tests that assert ordering/invariants. Demonstrate `-race` locally if feasible.

---

## S3) CI/CD Skeleton (≈30–45 min) — **5 pts**

Create a minimal CI workflow that runs `go test -race`, unit/contract tests, Playwright, caches dependencies, and uploads Playwright traces/screenshots as artifacts.

---

## S4) Frontend React Testing (≈45–60 min) — **5 pts**

Write React Testing Library specs for one meaningful component or hook, covering behavior-first testing, accessible queries, async states, and error/empty cases.
