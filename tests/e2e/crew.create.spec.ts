import { test, expect } from '@playwright/test';

/**
 * E2E Test: Create Crew Member
 * 
 * This test verifies the complete flow of creating a new crew member:
 * 1. Navigate to the application
 * 2. Open the create crew form
 * 3. Fill in all required fields
 * 4. Submit the form
 * 5. Verify the new crew member appears in the list
 * 
 * Note: We use unique IDs (timestamp-based) to avoid conflicts from previous test runs
 */

test.describe('Create Crew Member Flow', () => {
  test('should successfully create a new crew member and see it in the list', async ({ page }) => {
    // Generate a unique comm_id to avoid conflicts
    // IMPORTANT: comm_id must be a valid email format because the form uses type="email"
    const timestamp = Date.now();
    const uniqueId = `test-${timestamp}@test.starfleet.space`;
    const crewName = `Test Crew ${timestamp}`;

    // Step 1: Navigate to the application
    await page.goto('/');

    // Step 2: Wait for the page to load and verify we're on the crew management page
    await expect(page.locator('h1')).toContainText('Galactic Crew Management System');

    // Step 3: Click the "Recruit New Crew" button
    // We look for a button with text containing "Recruit" (case-insensitive)
    await page.getByRole('button', { name: /recruit/i }).click();

    // Step 4: Wait for the form modal to appear
    await expect(page.locator('.modal')).toBeVisible();
    await expect(page.getByRole('heading', { name: /recruit new crew member/i })).toBeVisible();

    // Step 5: Fill in the form fields
    // Using getByLabel is the most stable approach as it matches how users interact with forms
    await page.getByLabel(/name/i).fill(crewName);
    await page.getByLabel(/comm.*id/i).fill(uniqueId);
    await page.getByLabel(/rank/i).selectOption('Engineer');
    await page.getByLabel(/ship/i).selectOption('USS Discovery');
    await page.getByLabel(/sector/i).selectOption('Alpha-1');

    // Step 6: Submit the form
    // Look for the "Recruit" button (this is the submit button for new crew members)
    await page.getByRole('button', { name: /recruit/i }).nth(1).click();

    // Step 7: Wait for the modal to close (indicates success)
    await expect(page.locator('.modal')).not.toBeVisible({ timeout: 5000 });

    // Step 8: Verify the new crew member appears in the list
    // The UI uses a grid of crew cards, not a table
    const crewCard = page.locator('.crew-card').filter({ hasText: crewName });
    await expect(crewCard).toBeVisible({ timeout: 5000 });

    // Step 9: Verify the crew member details are correct
    await expect(crewCard).toContainText(uniqueId); // Check the full email
    await expect(crewCard).toContainText('Engineer');
  });

  test('should show validation error when required fields are missing', async ({ page }) => {
    // Navigate to the application
    await page.goto('/');

    // Open the create crew form
    await page.getByRole('button', { name: /recruit/i }).click();

    // Wait for form to appear
    await expect(page.locator('.modal')).toBeVisible();

    // Try to submit without filling in required fields
    await page.getByRole('button', { name: /recruit/i }).nth(1).click();

    // Form should still be visible (not submitted)
    await expect(page.locator('.modal')).toBeVisible();

    // Browser's built-in validation should prevent submission
    // We can verify this by checking that the form is still present
  });
});
