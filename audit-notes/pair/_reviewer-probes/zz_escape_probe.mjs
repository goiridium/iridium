// Reviewer probe (pair/js SC-1): Escape pressed anywhere toggles the desktop sidebar.
import { chromium } from '@playwright/test';

const base = 'http://localhost:18797';
const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium' });
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
const errors = [];
page.on('pageerror', e => errors.push(String(e)));
await page.goto(base + '/test/city');
await page.waitForLoadState('load');
await page.waitForFunction(() => window.Alpine !== undefined, null, { timeout: 5000 }).catch(() => {});
await page.waitForTimeout(500);

const state = () => page.evaluate(() => document.querySelector('[data-sidebar]')?.getAttribute('data-sidebar-state'));
const log = async (label) => console.log(label.padEnd(58), 'sidebar =', await state());

await log('after load');
await page.keyboard.press('Escape');
await page.waitForTimeout(300);
await log('Escape on the page body');
await page.keyboard.press('Escape');
await page.waitForTimeout(300);
await log('Escape again');

// Inventory of things that close on Escape on this page.
const inventory = await page.evaluate(() => ({
    inputs: [...document.querySelectorAll('#content input:not([type=hidden]), #content textarea')].slice(0, 5).map(e => e.outerHTML.slice(0, 140)),
    popups: [...document.querySelectorAll('[aria-haspopup], [aria-expanded]')].slice(0, 8).map(e => e.outerHTML.slice(0, 160)),
}));
console.log(JSON.stringify(inventory, null, 1));

// Escape inside a text field (e.g. clearing a table search).
const input = page.locator('#content input[type=search], #content input[type=text]').first();
if (await input.count()) {
    await input.click();
    await input.fill('abc');
    const before = await state();
    await page.keyboard.press('Escape');
    await page.waitForTimeout(300);
    console.log(`Escape in a text field: sidebar ${before} -> ${await state()}; field value now ${JSON.stringify(await input.inputValue())}`);
    await input.fill('');
}

// Escape to close a popup menu.
const trigger = page.locator('#content [aria-haspopup]:visible, header [aria-haspopup]:visible, [data-sidebar] [aria-haspopup]:visible').first();
if (await trigger.count()) {
    await trigger.click();
    await page.waitForTimeout(300);
    const expanded = await trigger.getAttribute('aria-expanded');
    const before = await state();
    await page.keyboard.press('Escape');
    await page.waitForTimeout(300);
    console.log(`popup trigger ${JSON.stringify((await trigger.evaluate(e => e.outerHTML)).slice(0, 120))}`);
    console.log(`Escape to close the popup (aria-expanded was ${expanded}, now ${await trigger.getAttribute('aria-expanded')}): sidebar ${before} -> ${await state()}`);
}
let stored = null;
try { stored = await page.evaluate(() => Object.fromEntries(Object.keys(localStorage).map(k => [k, localStorage.getItem(k).slice(0, 80)]))); } catch {}
console.log('localStorage', JSON.stringify(stored));
console.log('page errors', errors.length ? errors : 'none');
await browser.close();
