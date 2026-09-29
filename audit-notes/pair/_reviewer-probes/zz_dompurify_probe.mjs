// Reviewer probe: what the safe-html directive's DOMPurify config (ADD_ATTR: every hx-* name) lets through.
import { chromium } from '@playwright/test';
import path from 'node:path';

const root = process.cwd();
const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium' });
const page = await browser.newPage();
await page.setContent('<!doctype html><body></body>');
await page.addScriptTag({ path: path.join(root, 'node_modules/dompurify/dist/purify.min.js') });
const results = await page.evaluate(() => {
    const config = { ADD_ATTR: name => name.startsWith('hx-') };
    const inputs = [
        '<button hx-on:click="alert(1)">x</button>',
        '<button hx-on::before-request="alert(1)">x</button>',
        '<div hx-get="/admin/users/delete-all" hx-trigger="load">x</div>',
        '<div hx-vals="js:{a: alert(1)}">x</div>',
        '<img src=x onerror="alert(1)">',
    ];
    return inputs.map(input => ({ input, output: window.DOMPurify.sanitize(input, config) }));
});
for (const { input, output } of results) console.log(`${input}\n  -> ${output}`);
await browser.close();
