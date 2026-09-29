// Reviewer probe (pair/js SC-1, part 2): Escape that closes the pagination select; plus the CSP page error source.
import { chromium } from '@playwright/test';

const base = 'http://localhost:18797';
const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium' });
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
const errors = [];
page.on('pageerror', e => errors.push(String(e.stack || e).slice(0, 900)));
page.on('console', m => { if (m.type() === 'error' || m.type() === 'warning') errors.push(`console.${m.type()}: ${m.text().slice(0, 600)}`); });
await page.goto(base + '/test/city');
await page.waitForLoadState('load');
await page.waitForTimeout(800);
const state = () => page.evaluate(() => document.querySelector('[data-sidebar]')?.getAttribute('data-sidebar-state'));

const trigger = page.locator('#pagination-trigger');
await trigger.scrollIntoViewIfNeeded();
await trigger.click();
await page.waitForTimeout(300);
const before = await state();
const openBefore = await trigger.getAttribute('aria-expanded');
await page.keyboard.press('Escape');
await page.waitForTimeout(300);
console.log(`Escape to close the pagination select (aria-expanded ${openBefore} -> ${await trigger.getAttribute('aria-expanded')}): sidebar ${before} -> ${await state()}`);

// Row highlight via keyboard, then Escape (table.js clears the highlight on Escape).
const row = page.locator('#content tbody tr').first();
if (await row.count()) {
    await row.click({ position: { x: 200, y: 10 } }).catch(() => {});
    await page.waitForTimeout(200);
    const b = await state();
    await page.keyboard.press('Escape');
    await page.waitForTimeout(300);
    console.log(`Escape after clicking a table row: sidebar ${b} -> ${await state()}`);
}
console.log('errors:\n' + (errors.length ? errors.join('\n---\n') : 'none'));
await browser.close();
