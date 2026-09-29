// Reviewer probe (pair/js SC-6): each admin tab holds an EventSource; over HTTP/1.1 Chromium allows 6 connections per host,
// so tab 7 of the same browser profile waits for a connection.
import { chromium } from '@playwright/test';

const url = 'http://localhost:18797/test/city';
const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium' });
const context = await browser.newContext({ viewport: { width: 1280, height: 800 } });
const streams = [];
context.on('request', r => { if ((r.headers()['accept'] || '').includes('text/event-stream')) streams.push(r.url()); });
const pages = [];
for (let i = 1; i <= 8; i++) {
    const page = await context.newPage();
    const started = Date.now();
    let outcome;
    try {
        await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 8000 });
        outcome = `loaded in ${Date.now() - started} ms`;
    } catch (e) {
        outcome = `NOT loaded after ${Date.now() - started} ms (${String(e).split('\n')[0].slice(0, 80)})`;
    }
    await page.waitForTimeout(700);
    console.log(`tab ${i}: ${outcome}; event streams opened so far: ${streams.length}`);
    pages.push(page);
}
console.log('stream URL:', streams[0]);
await browser.close();
