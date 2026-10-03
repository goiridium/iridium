import { test, expect, Page } from '../fixtures';

const STORED = '2026-09-22T13:05:56Z';

// What the date pickers hold: the hidden input each submits and the text
// each shows.
async function pickers(page: Page) {
  const form = page.locator('form.ir-form');
  const read = async (name: string) => ({
    submits: await form.locator(`input[type="hidden"][name="${name}"]`).inputValue(),
    shows: await form.locator(`input#${name}`).inputValue(),
  });
  return { founded: await read('Founded'), inspected: await read('Inspected') };
}

test.describe('Form refresh with date pickers', () => {
  // A refresh (a live update for another component, or the page catching up
  // after its stream was down) re-renders the form from its draft. It must
  // render the pickers as the first render did, and a save afterwards must
  // keep the stored times: the date-only Founded holds a time of day it
  // doesn't show, and Inspected is a date and time.
  test('a refreshed form shows and saves its dates as before', async ({ page }) => {
    const reset = await page.request.post(`/e2e/reset?founded=${STORED}&inspected=${STORED}`);
    expect(reset.status()).toBe(204);
    await page.goto('/test/city/1/dates');
    const form = page.locator('form.ir-form');
    await expect(form.locator('input[name="Name"]')).toBeVisible();
    await page.waitForFunction(() => !!(window as any).Alpine);

    const before = await pickers(page);

    // The page asks for this refresh itself when its event stream comes back
    // (a tab shown again) or the user reloads a form whose record changed.
    const formId = await form.getAttribute('id');
    const [refresh] = await Promise.all([
      page.waitForResponse(response =>
        response.request().method() === 'POST'
        && !response.url().includes('/form/action')
        && !response.url().includes('/form/live'),
      ),
      page.evaluate(id => new Promise<void>(resolve => {
        document.body.addEventListener('htmx:after:settle', () => setTimeout(resolve, 50), { once: true });
        document.body.dispatchEvent(new CustomEvent(`sync-${id}`, { bubbles: true, composed: true, detail: { sse: true } }));
      }), formId),
    ]);
    expect(refresh.status()).toBe(200);
    await expect(form.locator('input[name="Name"]')).toBeVisible();

    const after = await pickers(page);
    expect(after).toEqual(before);

    await form.locator('input[name="Name"]').fill('Refreshed and saved');
    const [save] = await Promise.all([
      page.waitForResponse(response =>
        response.url().includes('/form/action') && response.request().method() === 'POST',
      ),
      form.locator('button[type="submit"]').click(),
    ]);
    const stored = await (await page.request.get('/e2e/city?id=1')).json();
    expect(save.status()).toBe(200);
    expect(stored).toEqual({ name: 'Refreshed and saved', founded: STORED, inspected: STORED });
  });
});
