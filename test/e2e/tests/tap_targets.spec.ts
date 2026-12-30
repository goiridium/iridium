import { test, expect, Locator, Page } from '../fixtures';

// On a phone, a table's boxes and a form's checkboxes and radios (16px square)
// and its switches (32 by 18px) took a tap only right on them, or on a label.
// Their targets are 24px, the least WCAG 2.2 asks for, and look the same.

test.use({ hasTouch: true, isMobile: true, viewport: { width: 375, height: 812 } });

// Clicks 11px from a control's centre: within 24px, and outside what shows. A
// click, as Chromium moves a tap that just misses a control onto it, which not
// every browser does.
async function clickBeside(page: Page, control: Locator, dx: number, dy: number) {
  await control.scrollIntoViewIfNeeded();
  const box = (await control.boundingBox())!;
  await page.mouse.click(box.x + box.width / 2 + dx * 11, box.y + box.height / 2 + dy * 11);
}

// The controls a tap beside another one would have taken instead.
async function coveredControls(page: Page) {
  return page.evaluate(() => {
    const interactive = 'a, button, input, select, textarea, [tabindex]:not([tabindex="-1"])';
    const covered: string[] = [];
    let checked = 0;
    for (const control of document.querySelectorAll('input[type="checkbox"], input[type="radio"]')) {
      if (control.getClientRects().length === 0) continue;
      control.scrollIntoView({ block: 'center' });
      const box = control.getBoundingClientRect();
      checked++;
      for (let x = box.left - 6; x <= box.right + 6; x += 2) {
        for (let y = box.top - 6; y <= box.bottom + 6; y += 2) {
          const [top, ...under] = document.elementsFromPoint(x, y);
          if (top !== control) continue;
          const other = under.find(el => el.matches(interactive) && !el.contains(control));
          if (other) covered.push(`${control.outerHTML.slice(0, 80)} covers ${other.outerHTML.slice(0, 80)}`);
        }
      }
    }
    window.scrollTo(0, 0);
    return { checked, covered: [...new Set(covered)] };
  });
}

test("a table's boxes take a tap within 24px of their centre", async ({ page }) => {
  await page.goto('/test/city/shortcuts');
  const rows = page.locator('table tbody tr[data-row-id]');
  await expect(rows.nth(1)).toBeVisible();

  const box = rows.first().locator('[data-table-select-row]');
  await clickBeside(page, box, -1, -1);
  await expect(box).toBeChecked();
  await expect(rows.nth(1).locator('[data-table-select-row]')).not.toBeChecked();
  await clickBeside(page, box, 1, 1);
  await expect(box).not.toBeChecked();

  const all = page.locator('[data-table-select-all]');
  await clickBeside(page, all, 1, -1);
  await expect(rows.nth(1).locator('[data-table-select-row]')).toBeChecked();

  const { checked, covered } = await coveredControls(page);
  expect(checked).toBeGreaterThan(2);
  expect(covered).toEqual([]);
});

test("a form's switches and radios take a tap within 24px of their centre", async ({ page }) => {
  await page.goto('/test/city/create-another');
  const toggle = page.locator('input[role="switch"][name="Featured"]');
  await expect(toggle).toBeVisible();
  for (const dy of [-1, 1]) {
    const before = await toggle.isChecked();
    await clickBeside(page, toggle, 0, dy);
    await expect(toggle).toBeChecked({ checked: !before });
  }

  const radios = page.locator('input[type="radio"][name="Logo"]');
  for (const [index, dx] of [[0, -1], [1, -1]]) {
    // To the left of a radio its label doesn't take the tap.
    await clickBeside(page, radios.nth(index), dx, 0);
    await expect(radios.nth(index)).toBeChecked();
  }

  const { checked, covered } = await coveredControls(page);
  expect(checked).toBeGreaterThan(2);
  expect(covered).toEqual([]);
});
