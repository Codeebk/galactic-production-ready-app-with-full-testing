# Observability & Debuggability Guide

> When tests fail, you need answers fast. This guide shows how to debug failures efficiently.

## 🎯 Goal: Minimize Time-to-Triage

Every test failure should lead you directly to the root cause, not send you on a debugging treasure hunt.

## 📊 What We Track

### 1. Request IDs

Every HTTP request gets a unique ID that flows through the entire request lifecycle.

**How it works:**
```
Client/Test → Backend → Logs → Response Headers
     ↓
X-Request-ID: 550e8400-e29b-41d4-a716-446655440000
```

**Backend implementation:**
```go
// Middleware adds request ID automatically
r.Use(middleware.RequestID())

// Access in handlers
requestID := middleware.GetRequestID(c)
log.Printf("[%s] Creating crew member: %s", requestID, req.CommID)
```

**Current implementation:**
- Request ID middleware is active on all endpoints
- CreateCrewMember and DeleteCrewMember handlers log with request IDs
- Other handlers use Gin's default logger (can be enhanced with request IDs)

**Usage in tests:**
```typescript
// E2E test sends request ID
const testID = `test-${Date.now()}`;
await page.setExtraHTTPHeaders({
  'X-Request-ID': testID
});

// Later, search backend logs for this exact ID
// Logs will show: [550e8400-...] Creating crew member: test@example.com
```

---

### 2. Test Identifiers

E2E tests include unique identifiers in test data for easy log correlation.

**Pattern:**
```typescript
const timestamp = Date.now();
const testCrewID = `test-${timestamp}@test.starfleet.space`;

// Later in logs:
// "Creating crew member: test-1696444800000@test.starfleet.space"
```

**Why this helps:**
- Instant log filtering: `grep "test-1696444800000" backend.log`
- No confusion with real data
- Timestamp tells you when test ran

---

### 3. Actionable Error Messages

**❌ Bad (vague):**
```
Error: expected 200, got 500
```

**✅ Good (actionable):**
```
✗ Failed to create crew member
  Expected: 201 Created
  Received: 500 Internal Server Error
  Request ID: 550e8400-e29b-41d4-a716-446655440000
  Test Data: test-1696444800000@test.starfleet.space
  
  Debugging:
  1. Check backend logs: grep "550e8400" backend.log
  2. View screenshot: test-results/crew-create-failure-1.png
  3. Check trace: playwright-report/trace.zip
```

---

## 🔍 Debugging Workflow

### When a Test Fails

**1. Check the error message** (should tell you exactly what failed)

**2. Look at failure artifacts:**
```bash
# E2E test failures
ls test-results/           # Screenshots
open playwright-report/    # HTML report with traces
```

**3. Correlate with backend logs:**
```bash
# Find request by ID (works for CreateCrew and DeleteCrew operations)
grep "550e8400" backend.log

# Example output:
# [550e8400-e29b-41d4-a716-446655440000] Creating crew member: test@example.com
# [550e8400-e29b-41d4-a716-446655440000] Successfully created crew member: test@example.com (ID: abc-123)

# Find by test data
grep "test-1696444800000" backend.log
```

**4. Inspect the trace** (E2E only):
```bash
npx playwright show-trace test-results/trace.zip
# See: Network requests, DOM snapshots, console logs, timeline
```

---

## 📁 Where to Find Artifacts

### E2E Test Failures

| Artifact | Location | What It Shows |
|----------|----------|---------------|
| Screenshot | `test-results/*.png` | Visual state at failure |
| Video | `test-results/*.webm` | Full test playback |
| Trace | `playwright-report/trace.zip` | Network, DOM, console, timeline |
| HTML Report | `playwright-report/index.html` | Interactive failure analysis |

**View artifacts:**
```bash
make playwright-report  # Opens HTML report
npx playwright show-trace test-results/trace.zip
```

### Backend Test Failures

| Artifact | Location | What It Shows |
|----------|----------|---------------|
| Test output | Terminal/CI logs | Exact assertion failure |
| Request/Response | Test logs | HTTP details |
| Coverage | `backend/cover.out` | Code paths exercised |

**View coverage:**
```bash
cd backend
go test ./... -coverprofile=cover.out
go tool cover -html=cover.out
```

---

## 💡 Best Practices

### Writing Debuggable Tests

**1. Use descriptive test names:**
```typescript
// ❌ Bad
test('create works', async ({ page }) => { ... });

// ✅ Good  
test('Creating crew member with valid data returns 201 and shows in list', async ({ page }) => { ... });
```

**2. Include context in assertions:**
```typescript
// ❌ Bad
expect(status).toBe(201);

// ✅ Good
expect(status, `Failed to create crew member ${testCrewID}`).toBe(201);
```

**3. Log important state:**
```typescript
const response = await fetch('/api/crew', { ... });
console.log(`[${testID}] Create response:`, response.status);
```

**4. Use unique test data:**
```typescript
// Always include timestamp or test ID
const uniqueID = `test-${Date.now()}@test.starfleet.space`;
```

---

## 🚨 Common Issues & Solutions

| Symptom | Likely Cause | How to Debug |
|---------|--------------|--------------|
| "Test passed locally, failed in CI" | Timing/environment | Check trace for slow network, enable `trace: 'on'` |
| "Can't find why API returned 500" | Missing request correlation | Add `X-Request-ID`, grep backend logs |
| "Test failed but screenshot shows success" | Race condition | Check trace timeline, add explicit waits |
| "Error message just says 'Failed'" | Poor error handling | Improve error messages with context |

---

## 🎓 Example: Full Debug Workflow

**Scenario:** E2E test "recruit crew member" fails with 500 error

**Step 1: Check test output**
```
✗ tests/e2e/crew.create.spec.ts:15:1 › Recruiting crew member with valid data
  Expected: 201 Created
  Received: 500 Internal Server Error
  Request ID: 550e8400-e29b-41d4-a716-446655440000
  Test Data: test-1696444800000@test.starfleet.space
```

**Step 2: View screenshot**
```bash
open test-results/crew-create-chromium/test-failed-1.png
# Shows error modal on screen
```

**Step 3: Check backend logs**
```bash
grep "550e8400" backend.log
# Example output:
# [550e8400-...] Creating crew member: test-1696444800000@test.starfleet.space
# [550e8400-...] ERROR: Failed to create crew member: duplicate comm_id
```

**Step 4: View trace for full context**
```bash
npx playwright show-trace test-results/trace.zip
# Network tab shows: POST /api/crew → 500
# Console shows: "Failed to connect to database"
```

**Root cause found:** Database connection issue  
**Time to triage:** < 2 minutes ✅

---

## 📚 Further Reading

- [Playwright Trace Viewer](https://playwright.dev/docs/trace-viewer)
- [Gin Logging](https://gin-gonic.com/docs/examples/custom-log-file/)
- [Go Testing Best Practices](https://go.dev/doc/tutorial/add-a-test)
- Our test factory docs: `backend/internal/testfactory/README.md`
