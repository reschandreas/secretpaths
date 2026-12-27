import { test, expect } from '@playwright/test';

test('discover renders subway chart canvas', async ({ page }) => {
	await page.goto('/discover');
	const canvas = page.getByLabel('Subway chart of secret paths');
	await expect(canvas).toBeVisible();
	await page.waitForTimeout(500);

	await expect(page).toHaveScreenshot('subway.png', { maxDiffPixelRatio: 0.02 });
});
