import { test, expect } from '@playwright/test';

/**
 * E2E Test: Health Check with Request Tracing
 * 
 * Demonstrates how to use request IDs for debugging:
 * - Sets X-Request-ID header on requests
 * - Verifies it's returned in response
 * - Shows how to correlate E2E tests with backend logs
 */

test.describe('Health Check with Observability', () => {
  test('should include request ID in response headers for debugging', async ({ page }) => {
    // Generate unique request ID for this test
    const testID = `test-health-${Date.now()}`;
    
    console.log(`[${testID}] Starting health check test`);

    // Set request ID header for all requests from this page
    await page.setExtraHTTPHeaders({
      'X-Request-ID': testID
    });

    // Navigate to health endpoint via API
    const response = await page.request.get('http://localhost:8080/health');
    
    // Verify response
    expect(response.status()).toBe(200);
    
    // Check that request ID is echoed back
    const requestID = response.headers()['x-request-id'];
    expect(requestID).toBe(testID);
    
    console.log(`[${testID}] Health check passed - request ID confirmed in response`);
    console.log(`[${testID}] To debug: grep "${testID}" backend.log`);

    // Verify response body
    const body = await response.json();
    expect(body).toHaveProperty('status', 'ok');
    expect(body).toHaveProperty('systems');
  });

  test('should generate request ID when not provided', async ({ page }) => {
    // Make request WITHOUT setting X-Request-ID
    const response = await page.request.get('http://localhost:8080/health');
    
    expect(response.status()).toBe(200);
    
    // Server should generate one automatically
    const requestID = response.headers()['x-request-id'];
    expect(requestID).toBeTruthy();
    expect(requestID).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/);
    
    console.log(`Server generated request ID: ${requestID}`);
  });
});
