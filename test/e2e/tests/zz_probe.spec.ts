import { test } from '@playwright/test';
async function setup(page) {
  page.on('console', m => console.log('console:', m.text()));
  await page.goto('/test/city/row-menu');
  await page.waitForSelector('table tbody tr', { state: 'visible' });
  const wrap = page.locator('table tbody tr').nth(1).locator('.ir-table-cell-tooltip');
  return (await wrap.boundingBox())!;
}
async function watch(page, label) {
  const menu = page.locator('.ir-table-context-menu');
  const tip = page.getByRole('tooltip', { name: 'City details' });
  const out = [];
  for (let i = 0; i < 12; i++) {
    await page.waitForTimeout(80);
    out.push(`${await menu.isVisible().catch(() => '-') ? 'M' : 'm'}${(await tip.count()) && await tip.isVisible() ? 'T' : 't'}`);
  }
  console.log(label, out.join(' '));
}
test('right-click before tooltip delay', async ({ page }) => {
  const b = await setup(page);
  await page.mouse.move(b.x + 5, b.y + 10);
  await page.waitForTimeout(100);
  await page.mouse.click(b.x + 5, b.y + 10, { button: 'right' });
  await watch(page, 'early-still');
});
test('right-click before delay then jitter', async ({ page }) => {
  const b = await setup(page);
  await page.mouse.move(b.x + 5, b.y + 10);
  await page.waitForTimeout(100);
  await page.mouse.click(b.x + 5, b.y + 10, { button: 'right' });
  for (let i = 0; i < 6; i++) { await page.mouse.move(b.x + 5 + i, b.y + 10 + (i % 2)); await page.waitForTimeout(100); }
  await watch(page, 'early-jitter');
});
test('right-click after tooltip then jitter', async ({ page }) => {
  const b = await setup(page);
  await page.mouse.move(b.x + 5, b.y + 10);
  await page.waitForTimeout(800);
  await page.mouse.click(b.x + 5, b.y + 10, { button: 'right' });
  for (let i = 0; i < 6; i++) { await page.mouse.move(b.x + 5 + i, b.y + 10 + (i % 2)); await page.waitForTimeout(100); }
  await watch(page, 'late-jitter');
});
test('right-click twice', async ({ page }) => {
  const b = await setup(page);
  await page.mouse.move(b.x + 5, b.y + 10);
  await page.waitForTimeout(800);
  await page.mouse.click(b.x + 5, b.y + 10, { button: 'right' });
  await page.waitForTimeout(300);
  await page.mouse.click(b.x + 5, b.y + 10, { button: 'right' });
  await watch(page, 'twice');
});
