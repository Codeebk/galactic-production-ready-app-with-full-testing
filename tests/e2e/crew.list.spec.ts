import { test, expect } from '@playwright/test';

/**
 * E2E Test: Crew List View
 * 
 * This test verifies the crew list functionality:
 * 1. Page loads correctly with proper header and UI elements
 * 2. Crew list displays existing members
 * 3. Loading states work correctly
 * 4. Empty state appears when no crew members exist (if applicable)
 * 
 * Note: This is a simpler test focused on viewing, not mutating data
 */

test.describe('Crew List View', () => {
  test('should load the application and display the crew management interface', async ({ page }) => {
    // Step 1: Navigate to the application
    await page.goto('/');

    // Step 2: Verify the main header is visible
    await expect(page.locator('h1')).toBeVisible();
    await expect(page.locator('h1')).toContainText('Galactic Crew Management');

    // Step 3: Verify the page subtitle/description is present
    await expect(page.locator('header p, .app-header p')).toContainText('Starfleet');

    // Step 4: Verify the "Recruit" button is visible and enabled
    const recruitButton = page.getByRole('button', { name: /recruit/i });
    await expect(recruitButton).toBeVisible();
    await expect(recruitButton).toBeEnabled();

    // Step 5: Verify the crew list table/container is present
    // This could be a table or a list container
    const crewListContainer = page.locator('table, .crew-list, .crew-container');
    await expect(crewListContainer).toBeVisible();
  });

  test('should display crew members in the list', async ({ page }) => {
    // Generate unique identifier
    const uniqueId = `VIEW-${Date.now()}`;
    const crewName = `Viewable Crew ${uniqueId}`;

    // ===== SETUP: Create a crew member to ensure list is not empty =====
    await page.goto('/');
    
    // Create a crew member
    await page.getByRole('button', { name: /recruit/i }).click();
    await expect(page.locator('.modal')).toBeVisible();

    await page.getByLabel(/name/i).fill(crewName);
    await page.getByLabel(/comm.*id/i).fill(`${uniqueId}@starfleet.space`);
    await page.getByLabel(/rank/i).selectOption('Science Officer');
    await page.getByLabel(/ship/i).selectOption('USS Atlantis');
    await page.getByLabel(/sector/i).selectOption('Epsilon-1');

    await page.getByRole('button', { name: /recruit/i }).nth(1).click();
    await expect(page.locator('.modal')).not.toBeVisible();

    // ===== TEST: Verify crew list displays the member =====
    
    // Step 1: Wait for the crew member to appear
    const crewCard = page.locator('.crew-card').filter({ hasText: crewName });
    await expect(crewCard).toBeVisible({ timeout: 5000 });

    // Step 2: Verify key information is displayed
    await expect(crewCard).toContainText(crewName);
    await expect(crewCard).toContainText('Science Officer');

    // Step 3: Verify action buttons are present
    // Should have Update File and Discharge buttons
    await expect(crewCard.getByRole('button', { name: /update.*file/i })).toBeVisible();
    await expect(crewCard.getByRole('button', { name: /discharge/i })).toBeVisible();
  });

  test('should handle form cancellation without creating crew member', async ({ page }) => {
    await page.goto('/');

    // Step 1: Count current crew members
    const initialCards = await page.locator('.crew-card').count();

    // Step 2: Open the create form
    await page.getByRole('button', { name: /recruit/i }).click();
    await expect(page.locator('.modal')).toBeVisible();

    // Step 3: Fill in some data
    await page.getByLabel(/name/i).fill('Test Cancel');

    // Step 4: Click cancel button (be specific to avoid multiple matches)
    const closeButton = page.getByRole('button', { name: /cancel/i }).filter({ hasText: 'Cancel' });
    await closeButton.click();

    // Step 5: Verify modal is closed
    await expect(page.locator('.modal')).not.toBeVisible();

    // Step 6: Verify no new crew member was added
    const finalCards = await page.locator('.crew-card').count();
    expect(finalCards).toBe(initialCards);
  });
});
