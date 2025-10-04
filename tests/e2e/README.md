# E2E Tests with Playwright

This directory contains end-to-end (E2E) tests for the Galactic Crew Management System. E2E tests verify that the entire application works correctly from a user's perspective, testing the frontend and backend together.

## What Are E2E Tests?

End-to-end tests simulate real user interactions with your application. Unlike unit tests that test individual functions, or integration tests that test how components work together, E2E tests verify complete user workflows from start to finish.

Think of E2E tests as a robot user that:
1. Opens a web browser
2. Navigates to your application
3. Clicks buttons and fills in forms
4. Verifies that the expected results appear on the screen

## Test Structure

Our E2E tests are organized by user flow:

- **crew.list.spec.ts**: Tests viewing the crew list and basic page functionality
- **crew.create.spec.ts**: Tests creating new crew members
- **crew.update.spec.ts**: Tests editing existing crew members
- **crew.delete.spec.ts**: Tests deleting (discharging) crew members

Each test file focuses on one main user journey to keep tests organized and easy to understand.

## Running the Tests

### Prerequisites

Before running E2E tests, you need both the backend and frontend running:

```bash
# In one terminal, start both services
make dev

# This starts:
# - Backend on http://localhost:8080
# - Frontend on http://localhost:5173
```

### Running Tests

Once your services are running, you can run E2E tests in several ways:

```bash
# Run all E2E tests (headless mode - no visible browser)
make test-e2e

# Run tests with visible browser (helpful for watching what happens)
make test-e2e-headed

# Open Playwright UI for interactive testing
make test-e2e-ui

# Debug a specific test (step through test line by line)
make test-e2e-debug

# View the HTML report after tests finish
make playwright-report
```

## Key Testing Principles

### 1. Use Stable Locators

We use locators that match how users interact with the application:

```typescript
// ✅ Good: Uses role and accessible name (how screen readers see it)
await page.getByRole('button', { name: /recruit/i });
await page.getByLabel(/name/i);

// ❌ Bad: Uses CSS classes that might change
await page.locator('.btn-primary');
```

### 2. Explicit Waits (No Sleeps)

We wait for specific UI signals rather than arbitrary time periods:

```typescript
// ✅ Good: Wait for modal to appear
await expect(page.locator('.modal')).toBeVisible();

// ❌ Bad: Wait for arbitrary time
await page.waitForTimeout(2000);
```

### 3. Unique Test Data

Each test generates unique identifiers to avoid conflicts:

```typescript
// Generate unique ID using timestamp
const uniqueId = `TEST-${Date.now()}`;
const crewName = `Test Crew ${uniqueId}`;
```

This ensures tests don't interfere with each other, even when run multiple times.

### 4. Test Isolation

Each test is independent and sets up its own data. If a test needs a crew member to exist, it creates one as part of the test setup.

## Failure Artifacts

When a test fails, Playwright automatically captures helpful debugging information:

- **Screenshots**: Saved when a test fails
- **Videos**: Recorded when a test fails (can see what went wrong)
- **Traces**: Detailed timeline of what happened during the test

These are saved in the `test-results/` directory and can be viewed in the HTML report.

## Configuration

The Playwright configuration is in `playwright.config.ts` at the project root. Key settings:

- **baseURL**: `http://localhost:5173` (the frontend URL)
- **timeout**: 10 seconds per action
- **retries**: 0 locally, 2 on CI (gives flaky tests a second chance on CI)
- **screenshots**: Only on failure
- **videos**: Only retained on failure
- **traces**: Captured when retrying a failed test

## Writing New Tests

When adding new E2E tests:

1. **Create a new spec file** in `tests/e2e/` following the naming pattern: `feature.action.spec.ts`
2. **Use descriptive test names** that explain what the test does
3. **Add comments** to explain each step (helps future developers understand the test)
4. **Generate unique IDs** for any data you create
5. **Use explicit waits** - wait for specific UI elements, never use `waitForTimeout`
6. **Clean up if needed** - though our in-memory backend resets between runs

Example test structure:

```typescript
import { test, expect } from '@playwright/test';

test.describe('Feature Name', () => {
  test('should do something specific', async ({ page }) => {
    // Step 1: Setup (if needed)
    
    // Step 2: Navigate to the page
    await page.goto('/');
    
    // Step 3: Perform actions
    
    // Step 4: Verify results
    await expect(page.locator('...')).toBeVisible();
  });
});
```

## Troubleshooting

### Tests fail with "page.goto: net::ERR_CONNECTION_REFUSED"

The backend or frontend is not running. Make sure both services are up:
```bash
make dev
```

### Tests are flaky (pass sometimes, fail other times)

1. Check if you're using `waitForTimeout` - replace with explicit waits
2. Ensure unique test data is being generated
3. Run with `--headed` to see what's happening in the browser

### Need to debug a failing test

Run in debug mode:
```bash
make test-e2e-debug
```

This opens the Playwright Inspector where you can step through the test line by line.

## Best Practices Summary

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
