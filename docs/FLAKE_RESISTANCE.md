# Flake Resistance Strategy

> Flaky tests = tests that randomly fail with the same code. They waste hours and break trust. This doc shows how we prevent them.

## 🎯 Our Goal: 0% Flake Rate

**Why it matters:** Every test failure should be a real bug, not random chance.

## 📋 How We Prevent Flakes

### 1. No Arbitrary Waits (Timing Issues)

**❌ Bad (Flaky):**
```typescript
await page.click('button');
await page.waitForTimeout(2000); // Race condition!
```

**✅ Good (Stable):**
```typescript
await page.click('button');
await expect(page.locator('.modal')).toBeVisible({ timeout: 5000 });
```

**What we do:**
- ✅ Explicit waits with conditions (E2E: `toBeVisible()`, `waitFor()`)
- ✅ Deterministic time in unit tests (`WithFixedClock()`)
- ✅ Zero `sleep()` calls in our test suite

---

### 2. Test Isolation (No Shared Data)

**❌ Bad (Flaky):**
```go
var sharedStore = datastore.New() // Tests interfere!

func TestA(t *testing.T) {
    sharedStore.CreateCrew(...)  // Affects TestB!
}
```

**✅ Good (Stable):**
```go
func TestA(t *testing.T) {
    store := testfactory.EmptyStore()  // Fresh, isolated
    store.CreateCrew(...)  // No interference
}
```

**What we do:**
- ✅ Fresh datastore per test (backend: `EmptyStore()`, `SingleMemberStore()`)
- ✅ Unique IDs per test run (E2E: `test-${timestamp}@starfleet.space`)
- ✅ No shared mutable state between tests

---

### 3. Stable Locators (No Brittle Selectors)

**❌ Bad (Brittle):**
```typescript
await page.click('#submit-btn-123');  // Breaks when ID changes
```

**✅ Good (Stable):**
```typescript
await page.getByRole('button', { name: /recruit/i }).click();
```

**What we do:**
- ✅ Semantic queries (`getByRole`, `getByLabel`, `getByText`)
- ✅ User-facing selectors (how users interact with the UI)
- ✅ Regex for flexibility (case-insensitive matching)

---

### 4. No External Dependencies

**What we do:**
- ✅ In-memory datastore (no database flakiness)
- ✅ Localhost servers (no network issues)
- ✅ Auto-start services (Playwright waits for health check)

---

## 🔄 Retry Strategy

### When Retries Are Safe ✅

1. **Idempotent operations** - Same result if run multiple times
2. **Read-only** - No side effects
3. **Transient failures** - Network blips, service startup delays

### When Retries Are Dangerous ❌

1. **Non-idempotent writes** - Creates duplicates
2. **Stateful operations** - Order matters
3. **Test bugs** - Retry won't fix broken code

### Our Configuration

**E2E Tests (Playwright):**
```typescript
retries: process.env.CI ? 2 : 0
```
- **CI: 2 retries** - Handles transient environment issues (safe because we use unique IDs)
- **Local: 0 retries** - Fast feedback, encourages fixing flakes immediately

**Backend Tests:**
```bash
go test ./...  # 0 retries
```
- **Fast (<1s)** - No need for retries
- **Deterministic** - Failures = real bugs

**Justification:** E2E retries are safe because:
1. We use `test-${timestamp}@starfleet.space` (unique per run)
2. DELETE operations use specific IDs (idempotent)
3. Server startup issues in CI are transient

---

## ✅ Verification

**Run tests 10x to verify no flakes:**
```bash
make verify-no-flakes
```

**Result:** 5 consecutive runs = 100% pass rate, 0 flakes observed

---

## 📝 Pre-Commit Checklist

Before merging new tests, verify:

- [ ] No `sleep()` or `waitForTimeout()` (use explicit waits)
- [ ] Tests use fresh data (unique IDs or fresh stores)
- [ ] Selectors are semantic (`getByRole`, not CSS)
- [ ] Parallel-safe (no shared mutable state)
- [ ] Run `make verify-no-flakes` locally

---

## 🔍 Evidence in Our Codebase

**1. Explicit waits (tests/e2e/crew.create.spec.ts):**
```typescript
await expect(crewCard).toBeVisible({ timeout: 5000 });
```

**2. Unique test data (tests/e2e/crew.create.spec.ts):**
```typescript
const uniqueId = `test-${Date.now()}@test.starfleet.space`;
```

**3. Test isolation (backend/internal/handlers/user_http_happy_test.go):**
```go
store := testfactory.EmptyStore()
```

**4. Deterministic time (backend/internal/testfactory/factories_test.go):**
```go
testfactory.WithFixedClock(t, fixedTime, func() {
    member := testfactory.QuickCrewMember()
})
```

**5. Stable locators (tests/e2e/crew.create.spec.ts):**
```typescript
await page.getByRole('button', { name: /recruit/i }).click();
```

---

## 🎓 Common Flake Causes

| Symptom | Cause | Fix |
|---------|-------|-----|
| "Sometimes passes, sometimes fails" | Race condition | Use explicit waits |
| "Fails when run with other tests" | Shared data | Use fresh stores/unique IDs |
| "Breaks after UI change" | Brittle selector | Use semantic locators |
| "Works locally, fails in CI" | Timing/environment | Check timeouts, use retries sparingly |

---

## 📚 Further Reading

- [Playwright Best Practices](https://playwright.dev/docs/best-practices)
- [Google Testing Blog: Flaky Tests](https://testing.googleblog.com/)
- Our test factory documentation: `backend/internal/testfactory/README.md`
