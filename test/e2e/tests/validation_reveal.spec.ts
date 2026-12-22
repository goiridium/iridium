import { test, expect, Page } from '../fixtures';

/**
 * A refused save opens whatever hides the problem. The form at
 * /test/city/errors keeps its required fields, Name and Region, in two of its
 * three tabs (test/e2e/server/resources/city_errors.go).
 */
async function gotoErrors(page: Page) {
  await page.goto('/test/city/errors');
  await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
  await expect(page.locator('input[name="Name"]')).toBeVisible();
}

const tab = (page: Page, name: string) => page.locator('#content [role="tab"]', { hasText: name });
const submit = (page: Page) => page.locator('#content button[type="submit"]').click();

/** Sends the form whatever the browser thinks of it, so the server answers. */
const skipBrowserChecks = (page: Page) =>
  page.evaluate(() => { document.querySelector<HTMLFormElement>('#content form')!.noValidate = true; });

test.describe('A refused save', () => {
  // Every tab with a problem opened itself, so the last one stayed open and
  // the first problem was passed over.
  test('opens the first tab the browser finds a problem in', async ({ page }) => {
    await gotoErrors(page);
    await tab(page, 'Notes').click();
    await submit(page);
    await expect(tab(page, 'Basics')).toHaveAttribute('aria-selected', 'true');
    await page.waitForTimeout(200);
    await expect(tab(page, 'Basics')).toHaveAttribute('aria-selected', 'true');
    // The browser shows its message beside the field it focuses. It found
    // none to focus while the field's tab was still closed, so the tab opened
    // without a word about why.
    await expect(page.locator('input[name="Name"]')).toBeFocused();
  });

  test('opens the first tab the server finds a problem in', async ({ page }) => {
    await gotoErrors(page);
    await tab(page, 'Notes').click();
    await skipBrowserChecks(page);
    await submit(page);
    await expect(page.locator('.ir-validation-message')).toHaveCount(2);
    await expect(tab(page, 'Basics')).toHaveAttribute('aria-selected', 'true');
    await page.waitForTimeout(200);
    await expect(tab(page, 'Basics')).toHaveAttribute('aria-selected', 'true');
    // Focus was looked for before the opened tab was showing, and went nowhere.
    await expect(page.locator('input[name="Name"]')).toBeFocused();
  });

  // A message that is still there from the last refusal opened nothing the
  // second time: the save seemed to do nothing at all.
  test('opens the tab again when the same save is refused again', async ({ page }) => {
    await gotoErrors(page);
    await skipBrowserChecks(page);
    await submit(page);
    await expect(page.locator('.ir-validation-message')).toHaveCount(2);

    await tab(page, 'Notes').click();
    await expect(page.locator('.ir-validation-message').first()).toBeHidden();
    await skipBrowserChecks(page);
    await submit(page);
    await expect(tab(page, 'Basics')).toHaveAttribute('aria-selected', 'true');
    await expect(page.locator('input[name="Name"]')).toBeFocused();
  });

  // A live update checked the fields the user had edited, so the errors a
  // refused save showed on the others went with the first letter typed
  // anywhere, though nothing had been fixed.
  test('keeps its errors through live updates until they are fixed', async ({ page }) => {
    const messages = page.locator('.ir-validation-message');
    const describe = async (text: string) => {
      const live = page.waitForResponse(response => response.url().includes('/form/live'));
      await page.locator('input[name="Description"]').fill(text);
      await live;
      await expect(page.locator('#content form')).toHaveAttribute('data-iridium-state-dirty', 'true');
      await page.waitForTimeout(200);
    };
    const region = async (value: string) => {
      await tab(page, 'Location').click();
      await page.locator('input[name="Region"]').fill(value);
      await tab(page, 'Notes').click();
    };

    await gotoErrors(page);
    await tab(page, 'Notes').click();
    await describe('before any save');
    await expect(messages).toHaveCount(0);

    await skipBrowserChecks(page);
    await submit(page);
    await expect(messages).toHaveCount(2);

    await tab(page, 'Notes').click();
    await describe('after it');
    await expect(messages).toHaveCount(2);
    // They were there already, so the tab being typed in stays open.
    await expect(tab(page, 'Notes')).toHaveAttribute('aria-selected', 'true');
    await expect(page.locator('input[name="Description"]')).toBeFocused();

    await region('Alberta');
    await describe('with a region');
    await expect(messages).toHaveCount(1);
  });

  // The page scrolls under the top bar, and the browser scrolls a field only
  // just into view: the field it refused ended up behind the bar.
  test('scrolls the field the browser refuses clear of the top bar', async ({ page }) => {
    await page.setViewportSize({ width: 1200, height: 290 });
    await gotoErrors(page);
    await submit(page);
    await expect(page.locator('input[name="Name"]')).toBeFocused();
    const bar = (await page.locator('.ir-nav-header').boundingBox())!;
    const label = (await page.locator('label[for="Name"]').boundingBox())!;
    expect(label.y).toBeGreaterThanOrEqual(bar.y + bar.height);
  });

  // A top bar whose actions wrap onto more lines (many actions, a phone, a
  // longer translation) was taller than the room the page left for it, so
  // the refused field ended up behind it again.
  test('scrolls the field the browser refuses clear of a top bar that wraps', async ({ page }) => {
    await page.setViewportSize({ width: 1200, height: 400 });
    await gotoErrors(page);
    await page.evaluate(() => {
      const actions = document.querySelector('.ir-nav-header-right')!;
      for (let i = 1; i <= 8; i++) {
        const action = document.createElement('button');
        action.type = 'button';
        action.textContent = `A header action with a long label, number ${i}`;
        action.style.whiteSpace = 'nowrap';
        action.style.padding = '0.5rem 1rem';
        actions.prepend(action);
      }
    });
    const bar = page.locator('.ir-nav-header');
    await expect.poll(async () => (await bar.boundingBox())!.height).toBeGreaterThan(100);

    await submit(page);
    await expect(page.locator('input[name="Name"]')).toBeFocused();
    const box = (await bar.boundingBox())!;
    const label = (await page.locator('label[for="Name"]').boundingBox())!;
    expect(label.y).toBeGreaterThanOrEqual(box.y + box.height);
  });

  // The browser keeps the text being typed clear of the space the page reserves
  // for its bar. Reserving more than the bar moved the page under a user who
  // typed into a field that was already on screen.
  test('typing into a field just below the top bar leaves the page where it is', async ({ page }) => {
    await page.setViewportSize({ width: 1200, height: 200 });
    await gotoErrors(page);
    const name = page.locator('input[name="Name"]');
    const gap = await name.evaluate(input => {
      const main = document.querySelector('[data-main]')!;
      const bar = document.querySelector('.ir-nav-header')!.getBoundingClientRect().bottom;
      main.scrollTop += input.getBoundingClientRect().top - bar - 4;
      return input.getBoundingClientRect().top - bar;
    });
    expect(gap, 'the field is just below the bar').toBeLessThan(6);
    const before = (await name.boundingBox())!.y;
    await page.mouse.click(600, before + 18);
    await page.keyboard.type('a');
    await expect(name).toHaveValue('a');
    await page.waitForTimeout(100);
    expect((await name.boundingBox())!.y).toBe(before);
  });
});

test.describe('A field with several errors', () => {
  // The list of a field's errors was 384px wide, wider than a phone held
  // upright or a window zoomed to 400%, so its end was off the screen.
  test('lists them inside a narrow window', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 640 });
    await page.goto('/test/city/many-errors');
    await page.locator('input[name="Name"]').fill('ab1');
    await skipBrowserChecks(page);
    await submit(page);
    const summary = page.locator('.ir-validation-multiple-summary');
    await expect(summary).toBeVisible();
    await summary.hover();
    const list = page.locator('.ir-validation-popover');
    await expect(list).toBeVisible();
    await expect(list).toContainText('Must be uppercase');
    await expect.poll(async () => {
      const box = await list.boundingBox();
      return !!box && box.x >= 0 && box.x + box.width <= 360;
    }).toBe(true);
  });
});
