// Reviewer probe (pair/js SC-5): a tooltip shown on keyboard focus cannot be dismissed with Escape.
// Focus is used instead of hover because Escape also resizes the sidebar (SC-1), which moves content out
// from under a hovering pointer.
import { chromium } from '@playwright/test';

const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium' });
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
await page.goto('http://localhost:18797/test/city');
await page.waitForLoadState('load');
await page.waitForTimeout(700);
const shownTips = () => page.evaluate(() => [...document.querySelectorAll('.ir-tooltip')]
    .filter(t => { const s = getComputedStyle(t); const r = t.getBoundingClientRect(); return s.display !== 'none' && s.visibility !== 'hidden' && Number(s.opacity) > 0 && r.width > 0; })
    .map(t => t.textContent.trim().slice(0, 40)));
const sidebar = () => page.evaluate(() => document.querySelector('[data-sidebar]')?.getAttribute('data-sidebar-state'));
const wrappers = page.locator('[x-data="global_tooltip"]:visible');
const n = await wrappers.count();
console.log('visible tooltip wrappers in #content:', n);
let done = false;
for (let i = 0; i < n && !done; i++) {
    const w = wrappers.nth(i);
    const focusable = w.locator('button, a[href], input, [tabindex="0"]').first();
    if (!(await focusable.count())) continue;
    await page.mouse.move(0, 790);
    await focusable.focus();
    await page.waitForTimeout(1300);
    const before = await shownTips();
    if (!before.length) continue;
    console.log('focused:', (await focusable.evaluate(el => el.outerHTML)).slice(0, 140));
    console.log('  shown before Escape:', JSON.stringify(before), 'sidebar', await sidebar());
    await page.keyboard.press('Escape');
    await page.waitForTimeout(600);
    const stillFocused = await focusable.evaluate(el => el === document.activeElement);
    console.log('  after Escape (focus still on it:', stillFocused + '):', JSON.stringify(await shownTips()), 'sidebar', await sidebar());
    done = true;
}
if (!done) console.log('no tooltip became visible on focus');
await browser.close();
