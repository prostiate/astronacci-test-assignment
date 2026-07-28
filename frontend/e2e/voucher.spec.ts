import { test, expect, type Page } from '@playwright/test';

// Use a distinct flight number per run so the "already exists" state never
// leaks between test executions against a persistent database.
const runId = Date.now().toString().slice(-6);
const FLIGHT = `GA${runId}`;
// The MUI DatePicker uses a dd-MM-yyyy sectioned input; type digits in order
// (12-07-2025 → ISO 2025-07-12 sent to the API).
const FLIGHT_DATE_DIGITS = '12072025';

async function fillForm(page: Page, flightNumber: string) {
  await page.getByLabel('Crew Name').fill('Sarah Johnson');
  await page.getByLabel('Crew ID').fill('98123');
  await page.getByLabel('Flight Number').fill(flightNumber);
  const dateField = page.getByLabel('Flight Date');
  await dateField.click();
  await dateField.pressSequentially(FLIGHT_DATE_DIGITS);
  // Aircraft defaults to ATR; that is sufficient for the flow.
}

test('generates three seats for a new flight', async ({ page }) => {
  await page.goto('/');
  await fillForm(page, FLIGHT);
  await page.getByRole('button', { name: /generate vouchers/i }).click();

  const pass = page.getByTestId('boarding-pass');
  await expect(pass).toBeVisible();

  const seats = page.getByTestId('assigned-seats').locator('> div');
  await expect(seats).toHaveCount(3);

  // Every ATR seat must be a valid row (1-18) and column (A, C, D, F).
  const labels = await seats.allInnerTexts();
  for (const label of labels) {
    expect(label.trim()).toMatch(/^(1[0-8]|[1-9])[ACDF]$/);
  }
});

test('rejects duplicate vouchers for the same flight and date', async ({ page }) => {
  const dupFlight = `GB${runId}`;
  await page.goto('/');

  // First generation succeeds.
  await fillForm(page, dupFlight);
  await page.getByRole('button', { name: /generate vouchers/i }).click();
  await expect(page.getByTestId('boarding-pass')).toBeVisible();

  // Start over and submit the same flight + date.
  await page.getByRole('button', { name: /generate for another flight/i }).click();
  await fillForm(page, dupFlight);
  await page.getByRole('button', { name: /generate vouchers/i }).click();

  await expect(page.getByTestId('error-message')).toContainText(/already been generated/i);
});

test('shows validation errors for empty required fields', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: /generate vouchers/i }).click();

  await expect(page.getByText('Crew name is required.')).toBeVisible();
  await expect(page.getByText('Crew ID is required.')).toBeVisible();
  await expect(page.getByText('Flight number is required.')).toBeVisible();
});
