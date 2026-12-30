import { test, expect, Page, e2eTempPath } from '../fixtures';
import * as fs from 'fs';
import {
  DELAY_MS,
  delayFormRoutes,
  failOnErrorNotifications,
  formRequests,
  gotoForm,
  multipartValue,
  recordErrorNotifications,
  waitForCoordinator,
  waitForIdle,
} from '../support/live_form';

/**
 * Alpine-backed fields under latency. These components keep their state in
 * Alpine rather than the DOM, so a morph and the server-state reconciliation
 * that follows it must not overwrite an edit made while a request was in
 * flight.
 */

const WIDGETS_URL = '/test/city/widgets';

failOnErrorNotifications();

async function gotoWidgets(page: Page) {
  await delayFormRoutes(page);
  await gotoForm(page, WIDGETS_URL);
}

// Starts a live request on the Population field and resolves once it is sent.
async function startPopulationRequest(page: Page, value = '8') {
  const sent = page.waitForRequest(request => request.url().includes('/form/live'));
  await page.locator('input[name="Population"]').fill(value);
  await sent;
}

function tagsSelect(page: Page) {
  return page.locator('[x-data="global_select"]').filter({ has: page.locator('input[name="Tags"]') });
}

async function submit(page: Page, requests: { url: string; body: string }[]) {
  await page.locator('button[type="submit"]').click();
  await waitForIdle(page);
  const action = requests.find(request => request.url.includes('/form/action'));
  expect(action).toBeTruthy();
  return action!;
}

test.describe('Alpine widgets under latency', () => {
  test('a date picked during a live request keeps its value', async ({ page }) => {
    await gotoWidgets(page);
    const requests = formRequests(page);

    await startPopulationRequest(page);
    await page.locator('input#Founded').click();
    await page.locator('.flatpickr-day:not(.prevMonthDay):not(.nextMonthDay)').nth(14).click();
    const picked = await page.locator('input#Founded').inputValue();
    expect(picked).not.toBe('');
    await waitForIdle(page);

    await expect(page.locator('input#Founded')).toHaveValue(picked);
    await expect(page.locator('input[type="hidden"][name="Founded"]')).toHaveValue(new RegExp(`^${picked}`));
    await expect(page.locator('input[name="Description"]')).toHaveValue('population set');

    const action = await submit(page, requests);
    expect(multipartValue(action.body, 'Founded')[0]).toMatch(new RegExp(`^${picked}`));
  });

  test('multi-select choices made during a live request are all kept', async ({ page }) => {
    await gotoWidgets(page);
    const requests = formRequests(page);

    await startPopulationRequest(page);
    await tagsSelect(page).locator('[x-ref="trigger"]').click();
    await page.getByRole('option', { name: 'Coastal' }).click();
    await page.getByRole('option', { name: 'Historic' }).click();
    await page.keyboard.press('Escape');
    await waitForIdle(page);

    await expect(tagsSelect(page).locator('[x-ref="trigger"]')).toContainText('Coastal');
    await expect(tagsSelect(page).locator('[x-ref="trigger"]')).toContainText('Historic');
    const hidden = await page.locator('input[name="Tags"]').evaluateAll(inputs =>
      inputs.map(input => (input as HTMLInputElement).value).filter(Boolean));
    expect(hidden.sort()).toEqual(['coastal', 'historic']);

    const action = await submit(page, requests);
    expect(multipartValue(action.body, 'Tags').sort()).toEqual(['coastal', 'historic']);
  });

  test('a live radio changed during another request is sent once that request ends', async ({ page }) => {
    await gotoWidgets(page);
    const requests = formRequests(page);

    await startPopulationRequest(page);
    await page.locator('input[name="Region"][value="Kamloops"]').check();
    await waitForIdle(page);

    const live = requests.filter(request => request.url.includes('/form/live'));
    expect(live).toHaveLength(2);
    expect(multipartValue(live[1].body, 'Region')).toEqual(['Kamloops']);
    await expect(page.locator('input[name="Region"][value="Kamloops"]')).toBeChecked();
    await expect(page.locator('input[name="Population"]')).toHaveValue('8');
  });

  test('a live radio is locked while its own request is in flight', async ({ page }) => {
    await gotoWidgets(page);
    const requests = formRequests(page);

    const sent = page.waitForRequest(request => request.url().includes('/form/live'));
    await page.locator('input[name="Region"][value="Kamloops"]').check();
    await sent;
    // The second choice is refused rather than racing the morph, which only
    // the pointer over it says.
    const second = page.locator('input[name="Region"][value="Edmonton"]');
    const cursors = () => second.evaluate(input =>
      [input, input.closest('label')!, input.closest('form')!].map(element => getComputedStyle(element).cursor));
    expect(await cursors()).toEqual(['progress', 'progress', 'auto']);
    await second.click({ force: true });
    await waitForIdle(page);
    expect(await cursors()).not.toContain('progress');

    await expect(page.locator('input[name="Region"][value="Kamloops"]')).toBeChecked();
    expect(requests.filter(request => request.url.includes('/form/live'))).toHaveLength(1);

    await page.locator('input[name="Region"][value="Edmonton"]').check();
    await waitForIdle(page);
    await expect(page.locator('input[name="Region"][value="Edmonton"]')).toBeChecked();
    expect(requests.filter(request => request.url.includes('/form/live'))).toHaveLength(2);
  });
});

function makeTempPng(name: string): string {
  const filePath = e2eTempPath(name);
  fs.writeFileSync(filePath, Buffer.from(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
    'base64',
  ));
  return filePath;
}

test.describe('Uploads under latency', () => {
  test('a submit waits for an upload that started during a live request', async ({ page }) => {
    await delayFormRoutes(page);
    // Registered last, so it runs first: uploads take longer than live requests.
    await page.route('**/form/upload**', async route => {
      await new Promise(resolve => setTimeout(resolve, 1_500));
      await route.continue();
    });
    await gotoForm(page, '/test/city/create');
    await page.waitForSelector('.filepond--root');
    const requests = formRequests(page);
    const order: string[] = [];
    page.on('response', response => {
      if (response.url().includes('/form/upload')) order.push('upload');
      if (response.url().includes('/form/action')) order.push('action');
    });

    await page.locator('input[name="Name"]').fill('Uploaded city');
    await startPopulationRequest(page, '15');
    const uploadRequest = page.waitForRequest(request => request.url().includes('/form/upload'));
    const uploadResponse = page.waitForResponse(response => response.url().includes('/form/upload'));
    await page.locator('.filepond--browser').first().setInputFiles([makeTempPng('latency-logo.png')]);
    await uploadRequest;
    const actionResponse = page.waitForResponse(response => response.url().includes('/form/action'));
    await page.locator('button[type="submit"]').click();
    const fileID = (await (await uploadResponse).text()).trim();
    await actionResponse;
    await waitForIdle(page);

    expect(order).toEqual(['upload', 'action']);
    const action = requests.find(request => request.url.includes('/form/action'))!;
    expect(multipartValue(action.body, 'Logo')).toEqual([fileID]);
    expect(multipartValue(action.body, 'Population')).toEqual(['15']);
  });
});

test.describe('Modal forms under latency', () => {
  const MODAL = '#global-modal';

  async function openModal(page: Page) {
    await delayFormRoutes(page);
    await page.goto('/test/city/modal');
    await page.waitForSelector('table tbody tr', { state: 'visible' });
    await recordErrorNotifications(page);
    await page.locator('table tbody tr').first().click();
    await expect(page.locator(MODAL)).toHaveClass(/pointer-events-auto/);
    await waitForCoordinator(page, `${MODAL} form`);
    await waitForIdle(page, `${MODAL} form`);
  }

  test('edits made during a live request survive and submit with the modal open', async ({ page }) => {
    await openModal(page);
    const form = page.locator(`${MODAL} form`);
    const requests = formRequests(page);

    const sent = page.waitForRequest(request => request.url().includes('/form/live'));
    await form.locator('input[name="Population"]').fill('21');
    await sent;
    await form.locator('input[name="Name"]').fill('Edited in flight');
    await waitForIdle(page, `${MODAL} form`);

    await expect(form.locator('input[name="Name"]')).toHaveValue('Edited in flight');
    await expect(form.locator('input[name="Description"]')).toHaveValue('population set');

    await form.locator('button[type="submit"]').click();
    await waitForIdle(page, `${MODAL} form`);
    const action = requests.find(request => request.url.includes('/form/action'))!;
    expect(multipartValue(action.body, 'Name')).toEqual(['Edited in flight']);
    await expect(page.locator(MODAL)).toHaveClass(/pointer-events-auto/);
    await expect(page.locator(`${MODAL} input[name="Name"]`)).toHaveValue('Edited in flight');
  });

  test('closing the modal while a live request is in flight is quiet', async ({ page }) => {
    const consoleErrors: string[] = [];
    page.on('console', message => { if (message.type() === 'error') consoleErrors.push(message.text()); });
    await openModal(page);
    const form = page.locator(`${MODAL} form`);

    const sent = page.waitForRequest(request => request.url().includes('/form/live'));
    await form.locator('input[name="Population"]').fill('30');
    await sent;
    await page.keyboard.press('Escape');
    await expect(page.locator(MODAL)).not.toHaveClass(/pointer-events-auto/);
    await page.waitForTimeout(DELAY_MS + 500);

    expect(consoleErrors).toEqual([]);
    // The table is still usable, and a fresh modal opens with a working form.
    await page.locator('table tbody tr').nth(1).click();
    await expect(page.locator(MODAL)).toHaveClass(/pointer-events-auto/);
    await waitForCoordinator(page, `${MODAL} form`);
    await expect(page.locator(`${MODAL} input[name="Population"]`)).not.toHaveValue('30');
  });
});
