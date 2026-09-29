// Reviewer probe: which request 404s after clicking the first table row on /test/city.
import { chromium } from '@playwright/test';

const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium' });
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
const seen = [];
page.on('response', r => { if (r.status() >= 400) seen.push(`HTTP ${r.status()} ${r.request().method()} ${r.url()}`); });
await page.goto('http://localhost:18797/test/city');
await page.waitForLoadState('load');
await page.waitForTimeout(600);
console.log('after load:', seen.length ? seen : 'none');
const row = page.locator('#content tbody tr').first();
console.log('first row:', (await row.evaluate(e => e.outerHTML)).slice(0, 400));
await row.click({ position: { x: 200, y: 10 } });
await page.waitForTimeout(800);
console.log('after row click:', seen.length ? seen : 'none', 'url', page.url());
await browser.close();
