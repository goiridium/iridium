// Reviewer probe (pair/js SC-6, part 2): with N admin tabs open over HTTP/1.1, does a request from an already-open tab complete?
import { chromium } from '@playwright/test';

const url = 'http://localhost:18797/test/city';
for (const tabs of [5, 6]) {
    const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium' });
    const context = await browser.newContext({ viewport: { width: 1280, height: 800 } });
    const pages = [];
    for (let i = 1; i <= tabs; i++) {
        const page = await context.newPage();
        await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 8000 });
        await page.waitForTimeout(500);
        pages.push(page);
    }
    const result = await pages[0].evaluate(async () => {
        const started = performance.now();
        const controller = new AbortController();
        const timer = setTimeout(() => controller.abort(), 6000);
        try {
            const r = await fetch('/test/city?page=2', { headers: { 'HX-Request': 'true' }, signal: controller.signal });
            await r.text();
            return `status ${r.status} in ${Math.round(performance.now() - started)} ms`;
        } catch (e) {
            return `no response after ${Math.round(performance.now() - started)} ms (${e.name})`;
        } finally { clearTimeout(timer); }
    });
    // Also a real UI action: go to the next table page in tab 1.
    console.log(`${tabs} tabs open: an HTMX fetch from tab 1 -> ${result}`);
    await browser.close();
}
