// Reviewer probe: which interaction on /test/city raises "Property assignments are prohibited in the CSP build", and which resource 404s.
import { chromium } from '@playwright/test';

const base = 'http://localhost:18797';
const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium' });
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
let errors = [];
page.on('pageerror', e => errors.push(String(e.stack || e).slice(0, 1200)));
page.on('response', r => { if (r.status() >= 400) errors.push(`HTTP ${r.status()} ${r.url()}`); });
const step = async (label, fn) => {
    errors = [];
    await fn();
    await page.waitForTimeout(400);
    console.log(`${label}: ${errors.length ? '\n  ' + errors.join('\n  ') : 'no errors'}`);
};
await step('load', async () => { await page.goto(base + '/test/city'); await page.waitForLoadState('load'); await page.waitForTimeout(600); });
await step('Escape x2 on body', async () => { await page.keyboard.press('Escape'); await page.keyboard.press('Escape'); });
const region = page.locator('#filter-Region');
console.log('Region filter visible:', await region.isVisible());
await step('click Region filter', async () => { await region.click({ force: true }); });
await step('fill abc', async () => { await region.fill('abc'); });
await step('Escape in the field', async () => { await page.keyboard.press('Escape'); });
await step('fill empty', async () => { await region.fill(''); });
await step('open notifications', async () => { await page.locator('.ir-persisted-notifications-trigger:visible').first().click(); });
await step('Escape', async () => { await page.keyboard.press('Escape'); });
const html = await page.evaluate(() => {
    const el = document.getElementById('filter-Region');
    return el ? el.outerHTML.slice(0, 600) + '\n  parent: ' + el.closest('[x-data]')?.getAttribute('x-data') : null;
});
console.log('Region input:', html);
await browser.close();
