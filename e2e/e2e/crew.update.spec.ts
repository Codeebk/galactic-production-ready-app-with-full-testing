import { test, expect } from '@playwright/test';

/**
 * E2E Test: Update Crew Member
 * 
 * This test verifies the complete flow of updating an existing crew member:
 * 1. Create a crew member first (test setup)
 * 2. Find and click the edit button for that crew member
 * 3. Modify the crew member's details
 * 4. Save the changes
 * 5. Verify the updated information appears in the list
 * 
 * Note: Each test creates its own crew member to ensure test isolation
 */

test.describe('Update Crew Member Flow', () => {
  test('should successfully update an existing crew member', async ({ page }) => {
    // Generate unique identifiers
    const uniqueId = `EDIT-${Date.now()}`;
    const originalName = `Original Name ${uniqueId}`;
    const updatedName = `Updated Name ${uniqueId}`;

    // ===== SETUP: Create a crew member first =====
    await page.goto('/');
    await page.getByRole('button', { name: /recruit/i }).click();
    await expect(page.locator('.modal')).toBeVisible();

    // Fill in initial crew member data
    await page.getByLabel(/name/i).fill(originalName);
    await page.getByLabel(/comm.*id/i).fill(`${uniqueId}@starfleet.space`);
    await page.getByLabel(/rank/i).selectOption('Ensign');
    await page.getByLabel(/ship/i).selectOption('USS Enterprise');
    await page.getByLabel(/sector/i).selectOption('Beta-1');

    // Save the new crew member
    await page.getByRole('button', { name: /recruit/i }).nth(1).click();
    await expect(page.locator('.modal')).not.toBeVisible();

    // Wait for the crew member to appear in the list
    await expect(page.locator('.crew-card').filter({ hasText: originalName })).toBeVisible();

    // ===== TEST: Update the crew member =====
    
    // Step 1: Find the crew member card and click the update button
    // We look for the "Update File" button within the card that contains our crew member
    const crewCard = page.locator('.crew-card').filter({ hasText: originalName });
    await crewCard.getByRole('button', { name: /update.*file/i }).click();

    // Step 2: Wait for the edit form to appear
    await expect(page.locator('.modal')).toBeVisible();
    await expect(page.locator('.modal').getByRole('heading', { name: /update personnel file/i })).toBeVisible();

    // Step 3: Verify the form is pre-filled with existing data
    await expect(page.getByLabel(/name/i)).toHaveValue(originalName);
    await expect(page.getByLabel(/comm.*id/i)).toHaveValue(`${uniqueId}@starfleet.space`);

    // Step 4: Update the crew member's information
    await page.getByLabel(/name/i).clear();
    await page.getByLabel(/name/i).fill(updatedName);
    await page.getByLabel(/rank/i).selectOption('Lieutenant');
    await page.getByLabel(/ship/i).selectOption('USS Voyager');

    // Step 5: Save the changes
    // The submit button says "✅ Update File" for existing crew members (within the modal)
    await page.locator('.modal').getByRole('button', { name: /update.*file/i }).click();

    // Step 6: Wait for modal to close
    await expect(page.locator('.modal')).not.toBeVisible({ timeout: 5000 });

    // Step 7: Verify the updated information appears in the list
    const updatedCard = page.locator('.crew-card').filter({ hasText: updatedName });
    await expect(updatedCard).toBeVisible({ timeout: 5000 });
    await expect(updatedCard).toContainText('Lieutenant');
    await expect(updatedCard).toContainText('USS Voyager');

    // Step 8: Verify the old name is no longer visible
    await expect(page.locator('.crew-card').filter({ hasText: originalName })).not.toBeVisible();
  });
});
