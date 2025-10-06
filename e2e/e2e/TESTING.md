# E2E Tests with Playwright

End-to-end tests that verify the entire application (frontend + backend) works from a user's perspective.

## What This Tests

Complete user workflows by simulating real browser interactions:
- Viewing crew roster
- Creating crew members  
- Updating crew records
- Deleting crew members
- Health check observability

## Test Files

- **crew.list.spec.ts** - Viewing crew roster
- **crew.create.spec.ts** - Creating new crew members
- **crew.update.spec.ts** - Editing existing crew
- **crew.delete.spec.ts** - Deleting crew members
- **health.observability.spec.ts** - Health endpoint and observability

## Running Tests

```bash
# Start backend + frontend first
make dev

# Then run tests
make test-e2e              # Headless mode
make test-e2e-headed       # Visible browser
make test-e2e-ui           # Interactive UI mode
make test-e2e-debug        # Debug mode
make playwright-report     # View HTML report
```

## Key Principles

### 1. Stable Locators
Use semantic locators (how users/screen readers see the page):

```typescript
// ✅ Good: Role + accessible name
await page.getByRole('button', { name: /recruit/i });
await page.getByLabel(/name/i);

// ❌ Bad: CSS classes
await page.locator('.btn-primary');
```

### 2. Explicit Waits (No Sleeps)
Wait for UI signals, not arbitrary time:

```typescript
// ✅ Good: Wait for specific element
await expect(page.locator('.modal')).toBeVisible();

// ❌ Bad: Arbitrary wait
```

### 4. Test Isolation
Each test is independent and creates its own test data.

## Failure Artifacts

On test failure, Playwright captures:
- **Screenshots** - Visual state when test failed
- **Videos** - Recording of test execution
- **Traces** - Detailed timeline for debugging

Artifacts saved in `test-results/`, viewable in HTML report.

## Troubleshooting

**Connection refused error?**  
→ Start backend + frontend: `make dev`

**Flaky tests?**  
→ Check for `waitForTimeout()` - use explicit waits instead  
→ Verify unique test data generation

**Need to debug?**  
→ Run: `make test-e2e-debug` (opens Playwright Inspector)

For the complete E2E testing strategy, see `/docs/adr/0001-test-strategy-and-systems-thinking.md`

✅ **DO**:
- Use semantic locators (`getByRole`, `getByLabel`)
- Wait for specific UI signals
- Generate unique test data
- Keep tests focused on one flow
- Add helpful comments
- Capture failure artifacts

❌ **DON'T**:
- Use `waitForTimeout` (arbitrary waits)
- Rely on CSS classes or IDs that might change
- Share data between tests
- Make tests depend on other tests running first
- Ignore test failures (fix them or mark as known issues)

## Integration with CI/CD

The E2E tests are configured to run on CI with:
- Retries enabled (to handle occasional flakiness)
- Parallel execution disabled (more stable on CI)
- Automatic artifact uploads (screenshots, videos, traces)

See `playwright.config.ts` for CI-specific settings.
