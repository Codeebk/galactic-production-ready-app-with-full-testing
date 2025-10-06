import { test, expect } from '@playwright/test';

/**
 * E2E Test: Delete Crew Member (Discharge)
 * 
 * This test verifies the complete flow of deleting a crew member:
 * 1. Create a crew member first (test setup)
 * 2. Find and click the delete/discharge button
 * 3. Confirm the deletion in the confirmation dialog
 * 4. Verify the crew member is removed from the list
 * 
 * Note: This test includes confirmation dialog handling
 */

test.describe('Delete Crew Member Flow', () => {
  test('should successfully delete a crew member after confirmation', async ({ page }) => {
    // Generate unique identifier
    const uniqueId = `DELETE-${Date.now()}`;
    const crewName = `To Be Deleted ${uniqueId}`;

    // ===== SETUP: Create a crew member first =====
    await page.goto('/');
    await page.getByRole('button', { name: /recruit/i }).click();
    await expect(page.locator('.modal')).toBeVisible();

    // Fill in crew member data
    await page.getByLabel(/name/i).fill(crewName);
    await page.getByLabel(/comm.*id/i).fill(`${uniqueId}@starfleet.space`);
    await page.getByLabel(/rank/i).selectOption('Cadet');
    await page.getByLabel(/ship/i).selectOption('USS Discovery');
    await page.getByLabel(/sector/i).selectOption('Gamma-1');

    // Save the new crew member
    await page.getByRole('button', { name: /recruit/i }).nth(1).click();
    await expect(page.locator('.modal')).not.toBeVisible();

    // Wait for the crew member to appear in the list
    const crewCard = page.locator('.crew-card').filter({ hasText: crewName });
    await expect(crewCard).toBeVisible();

    // ===== TEST: Delete the crew member =====
    
    // Step 1: Set up dialog handler to accept the confirmation
    // Playwright automatically handles browser dialogs when we set this up
    page.on('dialog', dialog => {
      expect(dialog.type()).toBe('confirm');
      expect(dialog.message()).toContain(crewName);
      dialog.accept();
    });

    // Step 2: Click the discharge button
    await crewCard.getByRole('button', { name: /discharge/i }).click();

    // Step 3: Wait for the crew member to be removed from the list
    // We expect the card to disappear
    await expect(crewCard).not.toBeVisible({ timeout: 5000 });

    // Step 4: Verify the crew member is truly gone by checking the list doesn't contain it
    await expect(page.locator('.crew-card').filter({ hasText: crewName })).toHaveCount(0);
  });

  test('should not delete crew member if confirmation is cancelled', async ({ page }) => {
    // Generate unique identifier
    const uniqueId = `CANCEL-${Date.now()}`;
    const crewName = `Not To Be Deleted ${uniqueId}`;

    // ===== SETUP: Create a crew member first =====
    await page.goto('/');
    await page.getByRole('button', { name: /recruit/i }).click();
    await expect(page.locator('.modal')).toBeVisible();

    // Fill in crew member data
    await page.getByLabel(/name/i).fill(crewName);
    await page.getByLabel(/comm.*id/i).fill(`${uniqueId}@starfleet.space`);
    await page.getByLabel(/rank/i).selectOption('Cadet');
    await page.getByLabel(/ship/i).selectOption('USS Discovery');
    await page.getByLabel(/sector/i).selectOption('Delta-1');

    // Save the new crew member
    await page.getByRole('button', { name: /recruit/i }).nth(1).click();
    await expect(page.locator('.modal')).not.toBeVisible();

    // Wait for the crew member to appear
    const crewCard = page.locator('.crew-card').filter({ hasText: crewName });
    await expect(crewCard).toBeVisible();

    // ===== TEST: Cancel deletion =====
    
    // Step 1: Set up dialog handler to dismiss the confirmation
    page.on('dialog', dialog => {
      expect(dialog.type()).toBe('confirm');
      dialog.dismiss();
    });

    // Step 2: Click the discharge button
    await crewCard.getByRole('button', { name: /discharge/i }).click();

    // Step 3: Wait a moment and verify the crew member is still in the list
    await page.waitForTimeout(1000);
    await expect(crewCard).toBeVisible();

    // Step 4: Verify the crew member details are still correct
    await expect(crewCard).toContainText(crewName);
  });
});
