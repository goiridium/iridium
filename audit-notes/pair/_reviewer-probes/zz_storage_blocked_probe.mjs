// Reviewer probe (pair/js SC-9): the admin with localStorage access throwing (blocked site data), as Chromium does
// with "Block third-party cookies and site data" for a framed admin, or Safari in some private modes.
import { chromium } from '@playwright/test';

const run = async (blocked) => {
    const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium' });
    const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
    const errors = [];
    page.on('pageerror', e => errors.push(String(e).slice(0, 300)));
    if (blocked) {
        await page.addInitScript(() => {
            Object.defineProperty(window, 'localStorage', {
                configurable: true,
                get() { throw new DOMException('The operation is insecure.', 'SecurityError'); },
            });
        });
    }
    await page.goto('http://localhost:18797/test/city');
    await page.waitForLoadState('load');
    await page.waitForTimeout(1000);
    const facts = await page.evaluate(() => ({
        alpine: typeof window.Alpine,
        sidebarState: document.querySelector('[data-sidebar]')?.getAttribute('data-sidebar-state'),
        rows: document.querySelectorAll('#content tbody tr').length,
        darkStore: (() => { try { return JSON.stringify(window.Alpine?.store('darkMode')); } catch (e) { return 'error ' + e; } })(),
        cloaked: document.querySelectorAll('[x-cloak]').length,
        htmlClass: document.documentElement.className,
    }));
    // Does the sidebar still respond?
    await page.keyboard.press('Escape');
    await page.waitForTimeout(300);
    facts.afterEscape = await page.evaluate(() => document.querySelector('[data-sidebar]')?.getAttribute('data-sidebar-state'));
    console.log(blocked ? 'localStorage throwing:' : 'normal:', JSON.stringify(facts), '\n  errors:', errors.length ? errors : 'none');
    await browser.close();
};
await run(false);
await run(true);
