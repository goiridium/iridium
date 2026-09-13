import { test, expect } from '@playwright/test';

test('HTMX download extension streams an attachment', async ({ page }) => {
  await page.goto('/test/city');

  const downloadPromise = page.waitForEvent('download');
  await page.evaluate(async () => {
    const source = document.createElement('button');
    document.body.appendChild(source);
    await (window as any).htmx.ajax('GET', '/e2e/download', {
      source,
      swap: 'download',
    });
  });
  const download = await downloadPromise;

  expect(download.suggestedFilename()).toBe('iridium-download.txt');
  const stream = await download.createReadStream();
  const chunks: Buffer[] = [];
  for await (const chunk of stream) chunks.push(Buffer.from(chunk));
  expect(Buffer.concat(chunks).toString('utf8')).toBe('Iridium HTMX download');
});
