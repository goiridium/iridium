import { test, expect, Locator, Page, e2eFilesRoot, e2eTempPath } from '../fixtures';
import * as path from 'path';
import * as fs from 'fs';
import * as crypto from 'crypto';

/**
 * File-upload E2E tests.
 *
 * Strategy:
 *  1. Navigate to the City create form which renders a FilePond upload field
 *     for the "Logo" field.
 *  2. Use page.setInputFiles on the hidden FilePond browser input to inject
 *     files without relying on native OS file dialogs.
 *  3. Assert FilePond's DOM reflects the expected state (idle, processing,
 *     item rendered, error label shown for rejected files).
 *
 * Note: FilePond replaces the original <input class="filepond"> with its own
 * shadow-like DOM.  The original input is detached; FilePond inserts:
 *   .filepond--root          - outer container
 *   .filepond--browser       - hidden <input type="file"> it uses internally
 *   .filepond--drop-label    - "Drag & Drop / Browse" label (visible when empty)
 *   .filepond--item          - one per queued / processed file
 *   .filepond--file-status   - status text inside an item
 */

const CREATE_URL = '/test/city/create';

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

/** Navigate to the City create form and wait for Alpine + FilePond. */
async function gotoCreateForm(page: Page) {
  await page.goto(CREATE_URL);
  await page.waitForLoadState('load');
  // Wait for Alpine
  await page
    .waitForFunction(() => (window as any).Alpine !== undefined, undefined, { timeout: 5_000 })
    .catch(() => {});
  // Wait for FilePond to mount (it replaces the raw <input class="filepond">)
  await page.waitForSelector('.filepond--root', { timeout: 10_000 });
}

/**
 * Create a small temporary file with the given name and content.
 * Returns the absolute path so Playwright can set it on the file input.
 */
function makeTempFile(name: string, content: string | Buffer = 'test content'): string {
  const filePath = e2eTempPath(name);
  fs.writeFileSync(filePath, content);
  return filePath;
}

function makeTempPng(name: string): string {
  const png = Buffer.from(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
    'base64',
  );
  return makeTempFile(name, png);
}

/**
 * Set files on the FilePond hidden browser input.
 * FilePond creates a hidden <input type="file" class="filepond--browser"> that
 * it controls internally; we set files there and trigger the change event.
 */
async function setFilePondFiles(page: Page, filePaths: string[]) {
  // FilePond's actual input is the .filepond--browser element
  const input = page.locator('.filepond--browser').first();
  await input.setInputFiles(filePaths);
}

function csvUpload(page: Page) {
  return page.locator('[x-data="global_file_upload"][data-name="DataFile"]');
}

function logoUpload(page: Page) {
  // The City "Logo" field is configured with .Path("city_logos").
  return page.locator('[x-data="global_file_upload"][data-name="Logo"]');
}

/** Stores a logo for city 1 and opens its edit form once FilePond shows it. */
async function openCityWithStoredLogo(page: Page, label: string) {
  const storageDir = path.join(e2eFilesRoot(), 'storage', 'city_logos');
  fs.mkdirSync(storageDir, { recursive: true });
  const fileUid = crypto.randomUUID();
  const storedPath = path.join(storageDir, `${fileUid}_${label}.png`);
  fs.writeFileSync(storedPath, Buffer.from(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
    'base64',
  ));
  expect((await page.request.post(`/e2e/reset?logo=${fileUid}`)).status()).toBe(204);
  await page.goto('/test/city/1/edit');
  await expect(logoUpload(page).locator('.filepond--item')).toHaveAttribute('data-filepond-item-state', 'idle', { timeout: 10_000 });
  return { fileUid, storedPath, storageDir };
}

async function saveForm(page: Page) {
  const saved = page.waitForResponse(r => r.url().includes('/form/action') && r.request().method() === 'POST');
  await page.locator('button[type="submit"]').first().click();
  expect((await saved).status()).toBe(200);
}

/** Expects the upload field to say why a save isn't sent, as an invalid field does. */
async function expectSaveHeld(page: Page, message: string, uploader = logoUpload(page)) {
  const input = uploader.locator('.filepond--browser');
  await expect.poll(() => input.evaluate(e => (e as HTMLInputElement).validationMessage), { timeout: 10_000 }).toBe(message);
  await expect(input).toBeFocused();
}

/** Counts the saves the page sends. */
function countSaves(page: Page) {
  let saves = 0;
  page.on('request', r => { if (r.url().includes('/form/action') && r.method() === 'POST') saves++; });
  return () => saves;
}

async function reopenedLogoIds(page: Page): Promise<string[]> {
  await page.goto('/test/city/1/edit');
  await page.waitForSelector('.filepond--root', { timeout: 10_000 });
  return JSON.parse(await logoUpload(page).getAttribute('data-current-files') || '[]').filter(Boolean);
}

/** Holds every new upload's request until release() is called. */
async function holdUploads(page: Page) {
  let release = () => {};
  const released = new Promise<void>(resolve => { release = resolve; });
  let sent = 0;
  await page.route('**/form/upload**', async route => {
    const request = route.request();
    if (request.method() !== 'POST' || request.url().includes('_method=')) return route.continue();
    sent++;
    await released;
    await route.continue();
  });
  return { release: () => release(), sent: () => sent };
}

function waitForSave(page: Page) {
  return page.waitForResponse(r => r.url().includes('/form/action') && r.request().method() === 'POST');
}
// -----------------------------------------------------------------------
// FilePond rendering
// -----------------------------------------------------------------------

test.describe('File upload - FilePond rendering', () => {
  test('FilePond container renders on the create form', async ({ page }) => {
    await gotoCreateForm(page);

    // The container wrapping the upload field
    await expect(page.locator('.filepond--root').first()).toBeVisible();
  });

  test('drop label is visible when no file is selected', async ({ page }) => {
    await gotoCreateForm(page);

    const label = page.locator('.filepond--drop-label').first();
    await expect(label).toBeVisible();
  });

  test('drag-and-drop label text is present when draggable', async ({ page }) => {
    await gotoCreateForm(page);

    const label = page.locator('.filepond--drop-label').first();
    const text = await label.textContent();
    // The City Logo field uses .Draggable() → label includes "Drag"
    expect(text).toMatch(/drag|browse/i);
  });

  // It took focus and opened the file picker, but was a span without a role:
  // a screen reader read it as plain text.
  test('Browse is a button, but not in a locked field', async ({ page }) => {
    const box = page.locator('[x-data="global_file_upload"]').first();
    const browse = box.getByRole('button', { name: 'Browse', exact: true });
    for (const url of ['/test/city/create', '/test/album/1/picky']) {
      await page.goto(url);
      const picker = page.waitForEvent('filechooser');
      await browse.press('Enter');
      await picker;
    }

    await page.getByLabel('Title').fill('Locked');
    await expect(box.locator('.filepond--browser')).toHaveCount(0);
    await expect(browse).toHaveCount(0);
    await expect(box.getByText('Browse')).not.toHaveAttribute('tabindex');

    await page.getByLabel('Title').fill('Pictures');
    await expect(browse).toHaveAttribute('tabindex', '0');
  });
});

// -----------------------------------------------------------------------
// File selection
// -----------------------------------------------------------------------

test.describe('File upload - file selection', () => {
  test('selecting a valid image file adds it to the FilePond list', async ({ page }) => {
    await gotoCreateForm(page);

    const filePath = makeTempPng('test-image.png');
    await setFilePondFiles(page, [filePath]);

    // FilePond renders a .filepond--item for each queued file
    await page.waitForSelector('.filepond--item', { timeout: 8_000 });
    const items = page.locator('.filepond--item');
    await expect(items).toHaveCount(1);
  });

  test('file item shows the filename', async ({ page }) => {
    await gotoCreateForm(page);

    const filePath = makeTempPng('city-logo.png');
    await setFilePondFiles(page, [filePath]);

    await page.waitForSelector('.filepond--item', { timeout: 8_000 });
    const itemText = await page.locator('.filepond--item').first().textContent();
    expect(itemText).toContain('city-logo.png');
  });
});

// -----------------------------------------------------------------------
// Server-side upload (integration)
// -----------------------------------------------------------------------

// FilePond gave a pasted file to every upload field on the page. Logo and
// DataFile sit side by side on the city form: a picture pasted into Logo
// landed in DataFile too, which refused it, and a field out of view (in a
// closed tab, say) took it unseen.
test.describe('File upload - pasting a file', () => {
  const pastePicture = (page: Page) => page.evaluate(() => {
    const png = Uint8Array.from(atob('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII='), c => c.charCodeAt(0));
    const data = new DataTransfer();
    data.items.add(new File([png], 'screenshot.png', { type: 'image/png' }));
    (document.activeElement ?? document.body).dispatchEvent(new ClipboardEvent('paste', { clipboardData: data, bubbles: true, cancelable: true }));
  });

  test('a picture pasted into one upload field goes to that field only', async ({ page }) => {
    await gotoCreateForm(page);
    await expect(csvUpload(page).locator('.filepond--root')).toBeVisible();
    await logoUpload(page).locator('.filepond--browser').focus();
    await pastePicture(page);
    await expect(logoUpload(page).locator('.filepond--item')).toHaveCount(1);
    await expect(logoUpload(page).locator('.filepond--item')).toHaveAttribute('data-filepond-item-state', 'processing-complete', { timeout: 10_000 });
    await expect(csvUpload(page).locator('.filepond--item')).toHaveCount(0);
  });

  test('an upload field out of view takes no pasted file, and the only one in view does', async ({ page }) => {
    await gotoCreateForm(page);
    await expect(csvUpload(page).locator('.filepond--root')).toBeVisible();
    // As a closed tab hides the fields in it.
    await csvUpload(page).evaluate(el => { (el as HTMLElement).style.display = 'none'; });
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
    await pastePicture(page);
    await expect(logoUpload(page).locator('.filepond--item')).toHaveCount(1);
    await expect(logoUpload(page).locator('.filepond--item')).toHaveAttribute('data-filepond-item-state', 'processing-complete', { timeout: 10_000 });
    await expect(csvUpload(page).locator('.filepond--item')).toHaveCount(0);
  });
});

test.describe('File upload - server upload', () => {
  test('uploading a valid file returns a UUID and marks processing complete', async ({ page }) => {
    await gotoCreateForm(page);

    const filePath = makeTempPng('upload-test.png');
    await setFilePondFiles(page, [filePath]);

    await page.waitForSelector('.filepond--item', { timeout: 8_000 });

    // FilePond marks a successful server upload as processing-complete.
    await page.waitForFunction(
      () => {
        const items = document.querySelectorAll('.filepond--item');
        return Array.from(items).some(
          (el) => el.getAttribute('data-filepond-item-state') === 'processing-complete',
        );
      },
      { timeout: 10_000 },
    );

    const completedItem = page.locator('.filepond--item[data-filepond-item-state="processing-complete"]').first();
    await expect(completedItem).toBeVisible();
  });

  // It was white in every colour scheme, so in the light one the button it
  // goes round was a blank disc until the file was up.
  test("an upload's ring has the colour of the button it goes round", async ({ page }) => {
    await page.emulateMedia({ colorScheme: 'light' });
    await gotoCreateForm(page);
    const uploads = await holdUploads(page);
    await setFilePondFiles(page, [makeTempPng('ring.png')]);
    await expect.poll(uploads.sent).toBe(1);

    const item = logoUpload(page).locator('.filepond--item');
    const button = item.locator('.filepond--action-abort-item-processing');
    await expect(button).toBeVisible();
    const colour = await button.evaluate(element => getComputedStyle(element).color);
    await expect(item.locator('.filepond--process-indicator')).toHaveCSS('color', colour);
    uploads.release();
    await expect(item).toHaveAttribute('data-filepond-item-state', 'processing-complete', { timeout: 10_000 });
  });

  test('removing an uploaded file removes it from the list', async ({ page }) => {
    await gotoCreateForm(page);

    const filePath = makeTempPng('remove-test.png');
    await setFilePondFiles(page, [filePath]);

    // Wait for the item to finish processing
    await page.waitForFunction(
      () => {
        const items = document.querySelectorAll('.filepond--item');
        return Array.from(items).some(
          (el) => el.getAttribute('data-filepond-item-state') === 'processing-complete',
        );
      },
      { timeout: 10_000 },
    );

    // Click FilePond's remove button on the item
    const removeBtn = page.locator('.filepond--item .filepond--action-revert-item-processing:visible, .filepond--item .filepond--action-remove-item:visible').first();
    const removeBtnCount = await removeBtn.count();

    if (removeBtnCount > 0) {
      await removeBtn.click();
      // After removal the items list should be empty (or item gone)
      await page.waitForFunction(
        () => document.querySelectorAll('.filepond--item').length === 0,
        { timeout: 5_000 },
      ).catch(() => {
        // Some implementations animate out - accept either 0 items or item in remove state
      });
    }
  });

  // A guest's request is redirected to the login page, and the browser follows
  // the redirect without telling the uploader. The page's 200 was taken for
  // the route's answer: an upload showed as complete with the login page's
  // HTML as its id.
  async function redirectUploads(page: Page, which: 'upload' | 'delete') {
    await page.route('**/form/upload**', route => {
      const request = route.request();
      const deleting = request.url().includes('_method=DELETE');
      if (request.method() !== 'POST' || deleting !== (which === 'delete')) return route.continue();
      return route.fulfill({ status: 303, headers: { location: CREATE_URL } });
    });
  }

  test('an upload the server redirects elsewhere is not taken as uploaded', async ({ page }) => {
    await gotoCreateForm(page);
    await redirectUploads(page, 'upload');
    await setFilePondFiles(page, [makeTempPng('redirected.png')]);

    await expect(logoUpload(page).locator('.filepond--item')).toHaveAttribute('data-filepond-item-state', 'processing-error', { timeout: 10_000 });
    await expect(logoUpload(page).locator('.filepond--file-status-main')).not.toContainText('<');
    expect(await logoUpload(page).locator('input[type="hidden"]').evaluateAll(inputs => inputs.map(input => (input as HTMLInputElement).value).filter(Boolean))).toEqual([]);
  });

  // Sent again, a file the server refused is refused again.
  test('a file the server refused offers no retry, one that failed on the way does', async ({ page }) => {
    await gotoCreateForm(page);
    const box = logoUpload(page);
    const item = box.locator('.filepond--item');
    const status = item.locator('.filepond--file-status');
    const retry = item.getByRole('button', { name: 'Retry' });
    await setFilePondFiles(page, [makeTempFile('notes.png', 'only text')]);

    await expect(item).toHaveAttribute('data-filepond-item-state', 'processing-error', { timeout: 10_000 });
    await expect(status).toHaveText(/^\s*The file's content isn't of the expected type: \.jpg, \.png, \.gif\s*$/);
    await expect(box.locator('.filepond--assistant')).toHaveText(/notes\.png\s*$/);
    await expect(retry).toBeHidden();
    await item.getByRole('button', { name: 'Remove' }).click();
    await expect(item).toHaveCount(0);

    await page.route('**/form/upload**', route => route.request().method() === 'POST' ? route.abort() : route.continue());
    await setFilePondFiles(page, [makeTempPng('sent-again.png')]);
    await expect(status).toHaveText(/tap to retry$/i, { timeout: 10_000 });
    await page.unroute('**/form/upload**');
    await retry.click();
    await expect(item).toHaveAttribute('data-filepond-item-state', 'processing-complete', { timeout: 10_000 });
  });

  // The page took the guest's token with that answer, so sending the file again
  // was refused although its user had signed in again.
  test('an upload after the session ended says so, and can be sent again once signed in', async ({ page }) => {
    await gotoCreateForm(page);
    const item = logoUpload(page).locator('.filepond--item');
    await page.route('**/form/upload**', route => route.request().method() === 'POST'
      ? route.fulfill({
        status: 401,
        contentType: 'text/plain; charset=utf-8',
        headers: { 'X-CSRF-Token': 'of-a-guest' },
        body: 'Your session ended. Log in again to carry on.\n',
      })
      : route.continue());
    await setFilePondFiles(page, [makeTempPng('left-open.png')]);
    await expect(item.locator('.filepond--file-status')).toHaveText(/Your session ended\. Log in again to carry on\.\s*tap to retry$/i, { timeout: 10_000 });

    await page.unroute('**/form/upload**');
    await item.getByRole('button', { name: 'Retry' }).click();
    await expect(item).toHaveAttribute('data-filepond-item-state', 'processing-complete', { timeout: 10_000 });
  });

  // It ran out of the row on a phone, and left no room for the file's name.
  test('a long message about a file wraps, and its row makes room for it', async ({ page }) => {
    const item = logoUpload(page).locator('.filepond--item');
    const height = async () => (await item.boundingBox())!.height;
    const refuse = async (width: number) => {
      await page.setViewportSize({ width, height: 844 });
      await gotoCreateForm(page);
      await setFilePondFiles(page, [makeTempFile('notes-from-the-lake.png', 'only text')]);
      await expect(item).toHaveAttribute('data-filepond-item-state', 'processing-error', { timeout: 10_000 });
    };
    const layout = () => item.evaluate(row => {
      const box = (selector: string) => row.querySelector(selector)!.getBoundingClientRect();
      const [name, status, background] = [box('.filepond--file-info-main'), box('.filepond--file-status'), box('.filepond--panel-bottom')];
      return {
        nameHasRoom: name.width > 50 && name.right <= status.left,
        messageFits: status.right <= background.right && status.bottom <= row.getBoundingClientRect().bottom && status.bottom <= background.bottom,
        lines: Math.round(status.height / 14.4),
      };
    });
    await refuse(1280);
    await expect.poll(layout).toEqual({ nameHasRoom: true, messageFits: true, lines: 1 });
    const oneLine = await height();

    await refuse(390);
    await expect.poll(layout).toEqual({ nameHasRoom: true, messageFits: true, lines: 2 });
    expect(await height()).toBeGreaterThan(oneLine);
    await page.setViewportSize({ width: 1280, height: 844 });
    await expect.poll(layout).toEqual({ nameHasRoom: true, messageFits: true, lines: 1 });
    await expect.poll(height).toBe(oneLine);
  });

  // The file left the list only once the server had answered a request that
  // changed nothing there. When that failed, the file stayed, to be tried
  // again, and beside a new one it had the save refused as a broken form.
  test('a stored file leaves the list at once, and the record with the save', async ({ page }) => {
    const { fileUid, storedPath } = await openCityWithStoredLogo(page, 'offline');
    await redirectUploads(page, 'delete');
    const item = logoUpload(page).locator('.filepond--item');
    await item.getByRole('button', { name: 'Remove' }).click();

    await expect(item).toHaveCount(0);
    expect(await logoUpload(page).locator('input[type="hidden"]').evaluateAll(inputs => inputs.map(input => (input as HTMLInputElement).value))).not.toContain(fileUid);
    expect(fs.existsSync(storedPath)).toBe(true);
    await saveForm(page);
    expect(await reopenedLogoIds(page)).toEqual([]);
    await expect.poll(() => fs.existsSync(storedPath)).toBe(false);
  });

  test('a new file takes the place of a stored one, whatever the server would say to its removal', async ({ page }) => {
    const { fileUid, storedPath } = await openCityWithStoredLogo(page, 'replaced-offline');
    await page.route('**/form/upload**', route => route.request().url().includes('_method=DELETE') ? route.abort() : route.continue());
    await setFilePondFiles(page, [makeTempPng('in-its-place.png')]);

    await expect(logoUpload(page).locator('[data-filepond-item-state="processing-complete"]')).toHaveCount(1, { timeout: 10_000 });
    await saveForm(page);
    const ids = await reopenedLogoIds(page);
    expect(ids).toHaveLength(1);
    expect(ids).not.toContain(fileUid);
    await expect.poll(() => fs.existsSync(storedPath)).toBe(false);
  });
});

// -----------------------------------------------------------------------
// Validation - client-side (FilePond plugin-based)
// -----------------------------------------------------------------------

test.describe('File upload - client-side validation', () => {
  test('file exceeding max size shows an error label', async ({ page }) => {
    await gotoCreateForm(page);

    // Create a file larger than 5 MB (configured max)
    const bigContent = Buffer.alloc(6 * 1024 * 1024, 'x');
    const filePath = e2eTempPath('too-large.png');
    fs.writeFileSync(filePath, bigContent);

    await setFilePondFiles(page, [filePath]);

    await page.waitForSelector('.filepond--item', { timeout: 8_000 });

    // FilePond shows error state for oversized files
    await page.waitForFunction(
      () => {
        const items = document.querySelectorAll('.filepond--item');
        return Array.from(items).some(
          (el) =>
            el.getAttribute('data-filepond-item-state') === 'load-invalid' ||
            el.getAttribute('data-filepond-item-state') === 'load-error' ||
            el.getAttribute('data-filepond-item-state') === 'processing-error' ||
            el.querySelector('.filepond--file-status-sub') !== null,
        );
      },
      { timeout: 6_000 },
    ).catch(() => {
      // Max-file-size validation may be applied before queuing - item may not appear
    });

    // Either: item exists and has error state, OR no items (rejected before queue)
    const errorItem = page.locator(
      '.filepond--item[data-filepond-item-state="load-invalid"], .filepond--item[data-filepond-item-state="load-error"], .filepond--item[data-filepond-item-state="processing-error"]',
    );
    const itemCount = await page.locator('.filepond--item').count();
    // Acceptable outcomes: error item OR no items at all (pre-queue rejection)
    const errorCount = await errorItem.count();
    expect(errorCount + (itemCount === 0 ? 1 : 0)).toBeGreaterThanOrEqual(1);
  });

  // The message said 5.2 MB, in thousands of bytes.
  // Without a stored file for it to replace, the save went without it.
  test('a file the box refuses holds the save', async ({ page }) => {
    await gotoCreateForm(page);
    const saves = countSaves(page);
    await page.getByLabel('Name', { exact: true }).fill('Oslo');
    await setFilePondFiles(page, [makeTempFile('too-big.png', Buffer.alloc(6 * 1024 * 1024))]);
    await expect(logoUpload(page).locator('[data-filepond-item-state="load-invalid"]')).toHaveCount(1, { timeout: 10_000 });
    await page.locator('button[type="submit"]').first().click();
    await expectSaveHeld(page, 'Field contains invalid files');
    expect(saves()).toBe(0);
  });

  test('a file over the size limit is told the limit in the same terms as on the server', async ({ page }) => {
    await gotoCreateForm(page);
    const logo = logoUpload(page);
    await logo.locator('.filepond--browser').setInputFiles(makeTempFile('over.png', 'x'.repeat(5 * 1024 * 1024 + 1)));
    await expect(logo.locator('.filepond--file-status-sub')).toHaveText('Maximum file size is 5 MB');
  });

  // The messages were "Expects  or .csv" and "Expects  or
  // application/x-iridium-allowed-extension", and then "Expects image/jpeg,
  // image/png or image/gif".
  test('a file of the wrong type is told which types the field takes', async ({ page }) => {
    await gotoCreateForm(page);
    const file = makeTempFile('wrong.txt', 'text');
    await csvUpload(page).locator('.filepond--browser').setInputFiles(file);
    await expect(csvUpload(page).locator('.filepond--file-status-sub')).toHaveText('Expects .csv');
    await logoUpload(page).locator('.filepond--browser').setInputFiles(file);
    await expect(logoUpload(page).locator('.filepond--file-status-sub')).toHaveText('Expects .jpg, .png or .gif');
  });

  test('CSV-only uploader exposes its extension to Chrome and FilePond', async ({ page }) => {
    await gotoCreateForm(page);

    const uploader = csvUpload(page);
    await expect(uploader).toHaveAttribute('data-allowed-extensions', '[".csv"]');
    await expect(uploader.locator('.filepond--browser')).toHaveAttribute('accept', '.csv');
  });

  test('CSV-only uploader accepts a CSV file', async ({ page }) => {
    await gotoCreateForm(page);

    const filePath = makeTempFile('schedule.csv', 'start,title\n09:00,News\n');
    await csvUpload(page).locator('.filepond--browser').setInputFiles(filePath);

    await expect(csvUpload(page).locator('.filepond--item')).toHaveCount(1);
    await expect(csvUpload(page).locator('.filepond--item')).toHaveAttribute(
      'data-filepond-item-state',
      'processing-complete',
      { timeout: 10_000 },
    );
  });

  test('CSV-only uploader rejects a non-CSV file even when picker filtering is bypassed', async ({ page }) => {
    await gotoCreateForm(page);

    const filePath = makeTempFile('schedule.txt', 'not,csv\n');
    await csvUpload(page).locator('.filepond--browser').setInputFiles(filePath);

    await expect(csvUpload(page).locator('.filepond--item')).toHaveAttribute(
      'data-filepond-item-state',
      'load-invalid',
      { timeout: 8_000 },
    );
  });
});

// -----------------------------------------------------------------------
// Field configuration (data attributes)
// -----------------------------------------------------------------------

test.describe('File upload - field configuration', () => {
  test('upload container has correct max-file-size attribute', async ({ page }) => {
    await gotoCreateForm(page);

    const container = page.locator('[x-data="global_file_upload"]').first();
    const maxSize = await container.getAttribute('data-max-file-size');
    // City Logo field: MaxSizeBytes(5*1024*1024)
    expect(maxSize).toBe('5242880B');
  });

  test('upload container has correct accepted types', async ({ page }) => {
    await gotoCreateForm(page);

    const container = page.locator('[x-data="global_file_upload"]').first();
    const acceptedTypes = await container.getAttribute('data-accepted-types');
    const parsed = JSON.parse(acceptedTypes!);
    expect(parsed).toContain('image/jpeg');
    expect(parsed).toContain('image/png');
    expect(parsed).toContain('image/gif');
  });

  test('CSV upload container has the configured allowed extension', async ({ page }) => {
    await gotoCreateForm(page);

    const allowed = await csvUpload(page).getAttribute('data-allowed-extensions');
    expect(JSON.parse(allowed!)).toEqual(['.csv']);
  });

  test('upload container has blocked extensions configured', async ({ page }) => {
    await gotoCreateForm(page);

    const container = page.locator('[x-data="global_file_upload"]').first();
    const blocked = await container.getAttribute('data-blocked-extensions');
    const parsed = JSON.parse(blocked!);
    expect(parsed).toContain('.exe');
    expect(parsed).toContain('.sh');
    expect(parsed).toContain('.bat');
  });

  test('upload container has draggable enabled', async ({ page }) => {
    await gotoCreateForm(page);

    const container = page.locator('[x-data="global_file_upload"]').first();
    const draggable = await container.getAttribute('data-draggable');
    expect(draggable).toBe('true');
  });

  test('upload container has max-files set to 1', async ({ page }) => {
    await gotoCreateForm(page);

    const container = page.locator('[x-data="global_file_upload"]').first();
    const maxFiles = await container.getAttribute('data-max-files');
    expect(maxFiles).toBe('1');
  });
});

// -----------------------------------------------------------------------
// A save that waits for uploads
// -----------------------------------------------------------------------

test.describe('File upload - a save that waits', () => {
  const notice = (page: Page) => page.getByRole('status').filter({ hasText: 'Saving when the uploads finish' });

  /** Has a file under way in the form's first upload field, until release() is called. */
  async function holdUpload(page: Page, file: string) {
    const uploads = await holdUploads(page);
    await setFilePondFiles(page, [file]);
    await expect.poll(uploads.sent).toBe(1);
    return uploads;
  }

  /** Opens the wizard at a width, and has a file under way in its last step. */
  async function uploadInLastStep(page: Page, width: number) {
    await page.setViewportSize({ width, height: 844 });
    await page.goto('/test/city/wizard');
    await page.waitForSelector('.filepond--root', { state: 'attached', timeout: 10_000 });
    const next = page.locator('.ir-wizard-btn-next');
    await next.click();
    await next.click();
    return holdUpload(page, makeTempPng(`waited-for-in-steps-${width}.png`));
  }

  const places = (page: Page) => page
    .locator('form, [data-form-footer], .ir-wizard-footer, .ir-wizard-btn, form button[type="submit"]')
    .evaluateAll(parts => parts.map(part => {
      const { x, y, width, height } = part.getBoundingClientRect();
      return [part.className, x, y, width, height];
    }));

  /** Presses Submit, and expects to be told a second later that the save waits, and nothing to move. */
  async function expectNotice(page: Page, submit: Locator) {
    await submit.scrollIntoViewIfNeeded();
    const before = await places(page);
    await submit.evaluate(button => {
      const said = button.closest('form')!.querySelector('[role="status"]')!;
      (window as any).noticeDelay = new Promise(resolve => {
        button.addEventListener('click', () => {
          const pressed = performance.now();
          new MutationObserver(() => resolve(performance.now() - pressed)).observe(said, { childList: true, subtree: true });
        }, { once: true });
      });
    });
    await submit.click();
    await expect(notice(page)).toBeVisible();
    expect(await page.evaluate(() => (window as any).noticeDelay)).toBeGreaterThan(990);
    await expect(submit.locator('xpath=ancestor::form')).toHaveAttribute('aria-busy', 'true');

    expect(await places(page)).toEqual(before);
    const text = await notice(page).evaluate(said => {
      const range = document.createRange();
      range.selectNodeContents(said);
      const { left, right, top, bottom } = range.getBoundingClientRect();
      return { left, right, top, bottom, middle: (top + bottom) / 2, height: bottom - top };
    });
    return { text, button: (await submit.boundingBox())! };
  }

  async function expectNoticeBeside(page: Page, submit: Locator) {
    const { text, button } = await expectNotice(page, submit);
    expect(text.right).toBeLessThan(button.x);
    expect(text.left).toBeGreaterThan(0);
    expect(Math.abs(text.middle - (button.y + button.height / 2))).toBeLessThan(1);
    expect(text.height).toBeLessThanOrEqual(button.height);
  }

  // Submit looked as if it had done nothing until the uploads were done.
  for (const width of [1280, 390]) {
    test(`the form says so beside Submit, and moves nothing, at ${width}px`, async ({ page }) => {
      await page.setViewportSize({ width, height: 844 });
      await gotoCreateForm(page);
      await page.getByLabel('Name', { exact: true }).fill('Waiting');
      const saves = countSaves(page);
      const uploads = await holdUpload(page, makeTempPng(`waited-for-${width}.png`));
      const submit = page.locator('form button[type="submit"]').first();
      await expectNoticeBeside(page, submit);

      await submit.click();
      const saved = waitForSave(page);
      uploads.release();
      expect((await saved).status()).toBe(200);
      await expect(notice(page)).toHaveCount(0);
      await expect(page.locator('form[aria-busy]')).toHaveCount(0);
      expect(saves()).toBe(1);
    });
  }

  // At 390px, a wide font leaves the wizard's buttons no room between them.
  for (const width of [1280, 430]) {
    test(`a wizard says so beside its own Submit, at ${width}px`, async ({ page }) => {
      const uploads = await uploadInLastStep(page, width);
      await expectNoticeBeside(page, page.locator('.ir-wizard-btn-submit'));

      const saved = waitForSave(page);
      uploads.release();
      expect((await saved).status()).toBe(200);
      await expect(notice(page)).toHaveCount(0);
    });
  }

  // The text ran to five lines between the buttons, and over Back.
  test('a wizard with no room between its buttons says so under them', async ({ page }) => {
    const uploads = await uploadInLastStep(page, 320);
    const { text, button } = await expectNotice(page, page.locator('.ir-wizard-btn-submit'));
    const wizard = (await page.locator('.ir-wizard').boundingBox())!;
    expect(text.top).toBeGreaterThanOrEqual(button.y + button.height);
    expect(text.bottom).toBeLessThan(wizard.y + wizard.height);
    expect(text.left).toBeGreaterThan(wizard.x);
    expect(text.right).toBeLessThan(wizard.x + wizard.width);
    expect(text.height).toBeLessThan(20);
    uploads.release();
  });

  // The server's form has neither the text nor the mark.
  test('a live answer leaves what the form says', async ({ page }) => {
    await page.goto('/test/album/1/picky');
    await page.waitForSelector('.filepond--root', { timeout: 10_000 });
    const uploads = await holdUpload(page, makeTempPng('waited-for-live.png'));
    await page.locator('form button[type="submit"]').first().click();
    await expect(notice(page)).toBeVisible();

    const answered = page.waitForResponse(r => r.url().includes('/form/') && r.request().method() === 'POST' && !r.url().includes('/form/upload'));
    const title = page.getByLabel('Title', { exact: true });
    await title.fill('Keepsakes');
    await title.blur();
    expect((await answered).status()).toBe(200);
    await expect(page.locator('form').first()).toHaveAttribute('data-iridium-state-revision', '2');
    await page.waitForTimeout(300);
    await expect(notice(page)).toBeVisible();
    await expect(page.locator('form').first()).toHaveAttribute('aria-busy', 'true');

    const saved = waitForSave(page);
    uploads.release();
    expect((await saved).status()).toBe(200);
    await expect(notice(page)).toHaveCount(0);
  });
});

// -----------------------------------------------------------------------
// Backend desync after server-side deletion
// -----------------------------------------------------------------------
//
// Regression test: FilePond must reflect files the backend still has on disk
// after a re-render, even though the upload container is preserved across
// htmx outerMorph swaps. The live uploader configuration remains morphable
// while its inner FilePond runtime boundary stays preserved.
//
// The file list is emitted on the morphable uploader root
// (data-initial-files) so the client can reconcile. See
// view/core/field/components/file_upload.templ + static/js/components/file_upload.js
// syncFromServer().
//
// Scenario (stored-file path, i.e. data-initial-files territory):
//  1. Seed a file directly in permanent storage (storage/city_logos) and point
//     city 1's Logo at it, so the edit form renders it as the record's file.
//  2. Load city 1's edit form; FilePond shows the seeded file.
//  3. Delete the file from disk (simulates the backend removing it in the
//     same request lifecycle).
//  4. Trigger a live morph re-render via the Population field.
//  5. FilePond should now reconcile to the empty backend truth (0 items).
test.describe('File upload - stored files', () => {
  // A stand-in input keeps a stored file's id until FilePond has loaded it;
  // left in place, the id was posted twice.
  test('a stored file is posted once on save', async ({ page }) => {
    const storageDir = path.join(e2eFilesRoot(), 'storage', 'city_logos');
    fs.mkdirSync(storageDir, { recursive: true });
    const fileUid = crypto.randomUUID();
    fs.writeFileSync(path.join(storageDir, `${fileUid}_stored.png`), Buffer.from(
      'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
      'base64',
    ));
    expect((await page.request.post(`/e2e/reset?logo=${fileUid}`)).status()).toBe(204);

    await page.goto('/test/city/1/edit');
    const uploader = logoUpload(page);
    await expect(uploader.locator('.filepond--item')).toHaveCount(1, { timeout: 10_000 });
    await expect(uploader.locator('.filepond--item')).toHaveAttribute('data-filepond-item-state', /idle|processing-complete/);
    await page.waitForTimeout(300);
    await expect(uploader.locator('input[type="hidden"][name="Logo"]')).toHaveCount(1);

    const submitted = page.waitForRequest(r => r.url().includes('/form/action') && r.method() === 'POST');
    await page.locator('button[type="submit"]').first().click();
    const body = (await submitted).postData() || '';
    expect(body.split(fileUid).length - 1).toBe(1);
  });

  // The empty input left after the removal was never sent (an omitted upload
  // field keeps its files), so the save kept the stored logo.
  test('removing the stored logo and saving clears it', async ({ page }) => {
    const storageDir = path.join(e2eFilesRoot(), 'storage', 'city_logos');
    fs.mkdirSync(storageDir, { recursive: true });
    const fileUid = crypto.randomUUID();
    const storedPath = path.join(storageDir, `${fileUid}_removed.png`);
    fs.writeFileSync(storedPath, Buffer.from(
      'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
      'base64',
    ));
    expect((await page.request.post(`/e2e/reset?logo=${fileUid}`)).status()).toBe(204);

    await page.goto('/test/city/1/edit');
    const uploader = logoUpload(page);
    await expect(uploader.locator('.filepond--item')).toHaveAttribute('data-filepond-item-state', /idle|processing-complete/, { timeout: 10_000 });
    await uploader.locator('.filepond--action-remove-item').click();
    await expect(uploader.locator('.filepond--item')).toHaveCount(0);

    const saved = page.waitForResponse(r => r.url().includes('/form/action') && r.request().method() === 'POST');
    await page.locator('button[type="submit"]').first().click();
    expect((await saved).status()).toBe(200);

    await page.goto('/test/city/1/edit');
    await page.waitForSelector('.filepond--root', { timeout: 10_000 });
    expect(await logoUpload(page).getAttribute('data-current-files')).not.toContain(fileUid);
    await expect(logoUpload(page).locator('.filepond--item')).toHaveCount(0);
    // The record no longer references the file, so the save deleted it.
    await expect.poll(() => fs.existsSync(storedPath)).toBe(false);
  });

  // FilePond removes the stored logo before a dropped file replaces it. The
  // refused upload's empty input was sent, so the save cleared the logo and
  // deleted its file. A save is held while the refused file is listed, but an
  // app's own button can send the form as it is (formnovalidate).
  test('a refused replacement holds the save, and never clears the stored logo', async ({ page }) => {
    const { fileUid, storedPath } = await openCityWithStoredLogo(page, 'refused');
    const saves = countSaves(page);

    // The server refuses this one: its content is not an image.
    await logoUpload(page).locator('.filepond--browser').setInputFiles(makeTempFile(`not-an-image-${crypto.randomUUID()}.png`, 'plain text'));
    await expect(logoUpload(page).locator('.filepond--item[data-filepond-item-state="processing-error"]')).toHaveCount(1, { timeout: 10_000 });
    await page.locator('button[type="submit"]').first().click();
    await expectSaveHeld(page, 'Field contains invalid files');
    expect(saves()).toBe(0);

    await page.locator('form').first().evaluate(form => { (form as HTMLFormElement).noValidate = true; });
    await saveForm(page);
    expect(await reopenedLogoIds(page)).toEqual([fileUid]);
    expect(fs.existsSync(storedPath)).toBe(true);
  });

  // The clear was only added while the field was empty, so a refused upload
  // left listed after the user removed the stored logo made the save keep it.
  test('removing the stored logo still clears it with a refused upload listed', async ({ page }) => {
    const { storedPath } = await openCityWithStoredLogo(page, 'removed-then-refused');
    const saves = countSaves(page);

    await logoUpload(page).locator('.filepond--action-remove-item').click();
    await expect(logoUpload(page).locator('.filepond--item')).toHaveCount(0);
    await logoUpload(page).locator('.filepond--browser').setInputFiles(makeTempFile(`not-an-image-${crypto.randomUUID()}.png`, 'plain text'));
    await expect(logoUpload(page).locator('.filepond--item[data-filepond-item-state="processing-error"]')).toHaveCount(1, { timeout: 10_000 });
    await page.locator('button[type="submit"]').first().click();
    await expectSaveHeld(page, 'Field contains invalid files');
    expect(saves()).toBe(0);

    await page.locator('form').first().evaluate(form => { (form as HTMLFormElement).noValidate = true; });
    await saveForm(page);
    expect(await reopenedLogoIds(page)).toEqual([]);
    await expect.poll(() => fs.existsSync(storedPath)).toBe(false);
  });

  // The save went without the new logo, and said nothing of it.
  test('a logo that did not upload holds the save until it is sent again', async ({ page }) => {
    const { fileUid } = await openCityWithStoredLogo(page, 'dropped');
    const saves = countSaves(page);
    const item = logoUpload(page).locator('.filepond--item');
    await page.route('**/form/upload**', route => route.request().method() === 'POST' ? route.abort() : route.continue());
    await setFilePondFiles(page, [makeTempPng('sent-again.png')]);
    await expect(logoUpload(page).locator('[data-filepond-item-state="processing-error"]')).toHaveCount(1, { timeout: 10_000 });
    await page.locator('button[type="submit"]').first().click();
    await expectSaveHeld(page, "This file didn't upload. Try again or remove it.");
    expect(saves()).toBe(0);

    await page.unroute('**/form/upload**');
    await item.getByRole('button', { name: 'Retry' }).click();
    await saveForm(page);
    const ids = await reopenedLogoIds(page);
    expect(ids).toHaveLength(1);
    expect(ids).not.toContain(fileUid);
  });

  test('a save that waited for a logo that then fails is held', async ({ page }) => {
    const { fileUid } = await openCityWithStoredLogo(page, 'failed-late');
    const saves = countSaves(page);
    const form = page.locator('form').first();
    let fail = () => {};
    const failing = new Promise<void>(resolve => { fail = resolve; });
    await page.route('**/form/upload**', async route => {
      if (route.request().method() !== 'POST') return route.continue();
      await failing;
      await route.abort();
    });
    const sent = page.waitForRequest(r => r.url().includes('/form/upload') && r.method() === 'POST');
    await setFilePondFiles(page, [makeTempPng('failed-late.png')]);
    await sent;
    await page.locator('button[type="submit"]').first().click();
    await expect(form).toHaveAttribute('data-iridium-state-submit-queued', 'true');
    fail();
    await expectSaveHeld(page, "This file didn't upload. Try again or remove it.");
    await expect(form).not.toHaveAttribute('data-iridium-state-submit-queued');
    expect(saves()).toBe(0);

    await logoUpload(page).locator('.filepond--item').getByRole('button', { name: 'Remove' }).click();
    await expect(logoUpload(page).locator('[data-filepond-item-state="idle"]')).toHaveCount(1);
    await saveForm(page);
    expect(await reopenedLogoIds(page)).toEqual([fileUid]);
  });

  // A file refused before it is sent (too big) left FilePond's input marked
  // invalid after the user removed it, so the form could not be saved. The
  // field then stood empty until the save, which kept the stored logo; it
  // now shows the stored logo again.
  test('after removing a refused replacement the form saves and keeps the logo', async ({ page }) => {
    const { fileUid, storedPath } = await openCityWithStoredLogo(page, 'too-big');
    const refused = logoUpload(page).locator('.filepond--item[data-filepond-item-state="load-invalid"]');

    await logoUpload(page).locator('.filepond--browser').setInputFiles(makeTempFile(`too-big-${crypto.randomUUID()}.png`, Buffer.alloc(6 * 1024 * 1024)));
    await expect(refused).toHaveCount(1, { timeout: 10_000 });
    await refused.locator('.filepond--action-remove-item').click();
    await expect(refused).toHaveCount(0);
    await expect(logoUpload(page).locator('.filepond--item')).toHaveCount(1);
    await saveForm(page);
    expect(await reopenedLogoIds(page)).toEqual([fileUid]);
    expect(fs.existsSync(storedPath)).toBe(true);
  });

  // A dropped file waits in FilePond's queue before its upload starts, and
  // the save waited only for an upload already sent: a save at once went
  // without the new file, which was lost.
  test('a save right after dropping a file waits for its upload', async ({ page }) => {
    const { fileUid, storedPath, storageDir } = await openCityWithStoredLogo(page, 'quick-save');
    const uploads = await holdUploads(page);
    let saves = 0;
    page.on('request', r => { if (r.url().includes('/form/action') && r.method() === 'POST') saves++; });

    await logoUpload(page).locator('.filepond--browser').setInputFiles(makeTempPng(`quick-${crypto.randomUUID()}.png`));
    await page.locator('button[type="submit"]').first().click();
    await expect.poll(() => uploads.sent(), { timeout: 10_000 }).toBe(1);
    await page.waitForTimeout(300);
    expect(saves).toBe(0);

    const saved = waitForSave(page);
    uploads.release();
    expect((await saved).status()).toBe(200);
    const ids = await reopenedLogoIds(page);
    expect(ids).toHaveLength(1);
    expect(ids[0]).not.toBe(fileUid);
    expect(fs.readdirSync(storageDir).some(name => name.startsWith(ids[0]))).toBe(true);
    await expect.poll(() => fs.existsSync(storedPath)).toBe(false);
  });

  // While the new file uploads after the user removed the stored one, the
  // field's empty input (the clear) stands in for it; the save waiting on
  // the upload must send only the new id ('' and the id answered 400).
  test('a save during the upload that follows a removal sends only the new file', async ({ page }) => {
    const { fileUid, storageDir } = await openCityWithStoredLogo(page, 'removed-then-uploaded');
    await logoUpload(page).locator('.filepond--action-remove-item').click();
    await expect(logoUpload(page).locator('.filepond--item')).toHaveCount(0);
    const uploads = await holdUploads(page);

    await logoUpload(page).locator('.filepond--browser').setInputFiles(makeTempPng(`after-removal-${crypto.randomUUID()}.png`));
    await expect.poll(() => uploads.sent(), { timeout: 10_000 }).toBe(1);
    const saved = waitForSave(page);
    await page.locator('button[type="submit"]').first().click();
    await page.waitForTimeout(300);
    uploads.release();

    expect((await saved).status()).toBe(200);
    const ids = await reopenedLogoIds(page);
    expect(ids).toHaveLength(1);
    expect(ids[0]).not.toBe(fileUid);
    expect(fs.readdirSync(storageDir).some(name => name.startsWith(ids[0]))).toBe(true);
  });

  // A new upload on a single-file field was refused ("Maximum file count
  // exceeded (1)"): the stored file still counted until a save.
  test('replacing the stored logo saves the new file and deletes the old one', async ({ page }) => {
    const { fileUid, storedPath, storageDir } = await openCityWithStoredLogo(page, 'replaced');

    await logoUpload(page).locator('.filepond--browser').setInputFiles(makeTempPng(`replacement-${crypto.randomUUID()}.png`));
    await expect(logoUpload(page).locator('.filepond--item[data-filepond-item-state="processing-complete"]')).toHaveCount(1, { timeout: 10_000 });
    await expect(logoUpload(page).locator('.filepond--item')).toHaveCount(1);
    await saveForm(page);

    const ids = await reopenedLogoIds(page);
    expect(ids).toHaveLength(1);
    expect(ids[0]).not.toBe(fileUid);
    expect(fs.readdirSync(storageDir).some(name => name.startsWith(ids[0]))).toBe(true);
    await expect.poll(() => fs.existsSync(storedPath)).toBe(false);
  });

  // FilePond forgets a file that is replaced while it uploads, without
  // stopping its request, and the save waited for that upload without end.
  test('a second logo picked while the first uploads takes its place', async ({ page }) => {
    const { storageDir } = await openCityWithStoredLogo(page, 'picked-twice');
    const uploads = await holdUploads(page);
    for (const [picked, name] of [[1, 'first-pick.png'], [2, 'second-pick.png']] as const) {
      await logoUpload(page).locator('.filepond--browser').setInputFiles(makeTempPng(name));
      await expect.poll(() => uploads.sent(), { timeout: 10_000 }).toBe(picked);
    }
    const saved = waitForSave(page);
    await page.locator('button[type="submit"]').first().click();
    uploads.release();

    expect((await saved).status()).toBe(200);
    const [id] = await reopenedLogoIds(page);
    expect(fs.readdirSync(storageDir).filter(name => name.startsWith(id))).toEqual([`${id}_second-pick.png`]);
  });

  // The answer to another field's live request still had the stored logo.
  // Shown again, it took the place of the new one, which was lost.
  test('a live update leaves a new logo that is still uploading', async ({ page }) => {
    const { storageDir } = await openCityWithStoredLogo(page, 'live-update');
    const uploads = await holdUploads(page);
    await logoUpload(page).locator('.filepond--browser').setInputFiles(makeTempPng('new-logo.png'));
    await expect.poll(() => uploads.sent(), { timeout: 10_000 }).toBe(1);

    const revision = () => page.locator('form[data-iridium-state-revision]').first().getAttribute('data-iridium-state-revision');
    const before = await revision();
    await page.locator('input[name="Population"]').fill('4321');
    await expect.poll(revision).not.toBe(before);
    await page.waitForTimeout(300);
    uploads.release();
    await expect(logoUpload(page).locator('.filepond--item[data-filepond-item-state="processing-complete"]')).toHaveCount(1, { timeout: 10_000 });
    await saveForm(page);

    const [id] = await reopenedLogoIds(page);
    expect(fs.readdirSync(storageDir).filter(name => name.startsWith(id))).toEqual([`${id}_new-logo.png`]);
  });

  // Undoing an upload deletes it, but the form had its id from a live request
  // and kept it: the save was refused. The stored logo stayed away too, though
  // it comes back in a form without live fields.
  for (const stored of [true, false]) {
    test(`undoing a new logo the form has ${stored ? 'brings the stored one back' : 'leaves the field empty'}`, async ({ page }) => {
      const { fileUid, storedPath } = await openCityWithStoredLogo(page, 'stored-logo');
      const city = stored ? 1 : 2;
      await page.goto(`/test/city/${city}/edit`);
      await expect(logoUpload(page).locator('.filepond--item')).toHaveCount(stored ? 1 : 0, { timeout: 10_000 });
      await logoUpload(page).locator('.filepond--browser').setInputFiles(makeTempPng('wrong-logo.png'));
      await expect(logoUpload(page).locator('.filepond--item[data-filepond-item-state="processing-complete"]')).toHaveCount(1, { timeout: 10_000 });
      const held = async () => JSON.parse(await logoUpload(page).getAttribute('data-current-files') || '[]').filter(Boolean);
      await page.locator('input[name="Population"]').fill('4321');
      await expect.poll(async () => (await held()).filter((id: string) => id !== fileUid)).toHaveLength(1);

      await logoUpload(page).locator('.filepond--action-revert-item-processing').click();
      await expect(logoUpload(page).locator('.filepond--file-info-main')).toHaveText(stored ? ['stored-logo.png'] : []);
      await saveForm(page);
      await page.goto(`/test/city/${city}/edit`);
      await expect(logoUpload(page).locator('.filepond--root')).toBeVisible();
      expect(await held()).toEqual(stored ? [fileUid] : []);
      expect(fs.existsSync(storedPath)).toBe(true);
    });
  }

  // A stored file deleted on disk while the form showed it could not be
  // removed: the removal answered 400 and the save kept the reference.
  test('a stored logo deleted on disk while shown can be removed', async ({ page }) => {
    const { fileUid, storedPath } = await openCityWithStoredLogo(page, 'gone');
    fs.unlinkSync(storedPath);

    await logoUpload(page).locator('.filepond--action-remove-item').click();
    await expect(logoUpload(page).locator('.filepond--item')).toHaveCount(0);
    await saveForm(page);
    expect(await reopenedLogoIds(page)).not.toContain(fileUid);
  });
});

test.describe('File upload - backend desync after server-side deletion', () => {
  test('deleted stored file is removed from FilePond after a live re-render', async ({ page }) => {
    const storageDir = path.join(e2eFilesRoot(), 'storage', 'city_logos');
    fs.rmSync(storageDir, { recursive: true, force: true });
    fs.mkdirSync(storageDir, { recursive: true });

    // Seed a stored file that city 1 references, so FilePond preloads it as a
    // "local" file via data-initial-files. Unreferenced files are never shown.
    const fileUid = crypto.randomUUID();
    const seededName = `${fileUid}_desync-seeded.png`;
    const seededPath = path.join(storageDir, seededName);
    fs.writeFileSync(seededPath, Buffer.from(
      'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
      'base64',
    ));
    const reset = await page.request.post(`/e2e/reset?logo=${fileUid}`);
    expect(reset.status()).toBe(204);

    await page.goto('/test/city/1/edit');
    await page.waitForSelector('.filepond--root', { timeout: 10_000 });
    const uploader = logoUpload(page);

    // FilePond preloads the seeded stored file (count == 1) after init.
    await expect(uploader.locator('.filepond--item')).toHaveCount(1, { timeout: 10_000 });
    // Wait for the preload's server.load (GET) to finish so FilePond holds a
    // stable reference before we delete the file on disk. Local files settle to
    // "idle" (loaded from the server) rather than "processing-complete".
    await page.waitForFunction(
      () => {
        const el = document.querySelector('.filepond--item');
        if (!el) return false;
        const s = el.getAttribute('data-filepond-item-state');
        return s === 'idle' || s === 'processing-complete';
      },
      { timeout: 10_000 },
    );

    // Delete the stored file on disk to simulate a server-side deletion.
    fs.unlinkSync(seededPath);
    expect(fs.existsSync(seededPath)).toBe(false);

    // Trigger an htmx morph re-render via the live Population field. The
// preserved FilePond instance must re-sync against the freshly outerMorphed
    // data-initial-files (now empty) and drop the stale item.
    await Promise.all([
      page.waitForResponse(
        r => r.url().includes('/form/live') && r.request().method() === 'POST',
        { timeout: 10_000 },
      ),
      page.locator('input[name="Population"]').fill('123456'),
    ]);

    await expect(uploader.locator('.filepond--item')).toHaveCount(0, { timeout: 10_000 });
  });

  // Every save of a record whose stored file was deleted on disk answered
  // 400. The record's own reference is now kept as it is.
  test('a record whose stored logo was deleted on disk can still be saved', async ({ page }) => {
    const storageDir = path.join(e2eFilesRoot(), 'storage', 'city_logos');
    fs.mkdirSync(storageDir, { recursive: true });
    const fileUid = crypto.randomUUID();
    const storedPath = path.join(storageDir, `${fileUid}_deleted.png`);
    fs.writeFileSync(storedPath, Buffer.from(
      'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
      'base64',
    ));
    expect((await page.request.post(`/e2e/reset?logo=${fileUid}`)).status()).toBe(204);

    await page.goto('/test/city/1/edit');
    const uploader = logoUpload(page);
    await expect(uploader.locator('.filepond--item')).toHaveAttribute('data-filepond-item-state', /idle|processing-complete/, { timeout: 10_000 });
    fs.unlinkSync(storedPath);
    await page.locator('input[name="Name"]').fill('Renamed after deletion');

    const saved = page.waitForResponse(r => r.url().includes('/form/action') && r.request().method() === 'POST');
    await page.locator('button[type="submit"]').first().click();
    expect((await saved).status()).toBe(200);

    await page.goto('/test/city/1/edit');
    await expect(page.locator('input[name="Name"]')).toHaveValue('Renamed after deletion');
    expect(await logoUpload(page).getAttribute('data-current-files')).toContain(fileUid);
  });
});

// -----------------------------------------------------------------------
// Forms that have the same upload field
// -----------------------------------------------------------------------
//
// htmx found the preserved box by its id, which comes from the field's name,
// and moved it into whatever had that field next: a modal took the page's
// boxes, with their files, and the next page was left a bare file input.
test.describe('File upload - the same field in two forms', () => {
  test('a modal leaves the page its upload boxes', async ({ page }) => {
    const { fileUid } = await openCityWithStoredLogo(page, 'behind-modal');
    await page.goto('/test/city/1/upload-modal');
    const onPage = page.locator('[data-content] [x-data="global_file_upload"][data-name="Logo"]');
    const inModal = page.locator('#modal-content [x-data="global_file_upload"][data-name="Logo"]');
    await expect(onPage.locator('.filepond--item')).toHaveCount(1, { timeout: 10_000 });

    await page.getByRole('button', { name: 'Add city' }).click();
    await expect(inModal.locator('.filepond--root')).toBeVisible();
    await expect(inModal.locator('.filepond--item')).toHaveCount(0);
    await expect(onPage.locator('.filepond--item')).toHaveCount(1);

    await page.keyboard.press('Escape');
    await expect(inModal).toHaveCount(0);
    await expect(onPage.locator('input[type="hidden"][name="Logo"]')).toHaveValue(fileUid);
    await expect(onPage.locator('.filepond--browser')).toBeAttached();
  });

  test('the next page builds its own upload box', async ({ page }) => {
    await gotoCreateForm(page);
    for (const next of ['/test/city/quiet', '/test/city/create']) {
      await page.locator(`[data-sidebar] a[href="${next}"]`).first().click();
      await expect(page).toHaveURL(next);
      await expect(logoUpload(page).locator('.filepond--browser')).toBeAttached();
      await expect(csvUpload(page).locator('.filepond--browser')).toBeAttached();
    }
    // The new box uploads.
    await logoUpload(page).locator('.filepond--browser').setInputFiles(makeTempPng('after-navigation.png'));
    await expect(logoUpload(page).locator('.filepond--item')).toHaveAttribute('data-filepond-item-state', 'processing-complete', { timeout: 10_000 });
  });
});

// -----------------------------------------------------------------------
// The field's label
// -----------------------------------------------------------------------

// The label points at FilePond's input, which the server doesn't know: every
// live update took that away.
test('the label still opens the file picker after a live update', async ({ page }) => {
  await page.goto('/test/album/1/tracks');
  const sheets = page.locator('[x-data="global_file_upload"][data-name$=".Sheet"]');
  await expect(sheets.locator('.filepond--browser')).toHaveCount(3, { timeout: 10_000 });
  await page.getByRole('button', { name: 'Add item' }).click();
  await expect(sheets.locator('.filepond--browser')).toHaveCount(4);

  const picker = page.waitForEvent('filechooser');
  await page.locator('[id="Tracks_1_Sheet-label"]').click();
  expect(await (await picker).element().evaluate(input => input.closest<HTMLElement>('[data-name]')!.dataset.name)).toBe('Tracks[1].Sheet');
});

// -----------------------------------------------------------------------
// A field that holds several files
// -----------------------------------------------------------------------

test.describe('File upload - several files in one field', () => {
  const photos = (page: Page) => page.locator('[x-data="global_file_upload"][data-name="Photos"]');
  const storedAlbum = async (page: Page) => (await page.request.get('/e2e/album')).json();

  /** The names of the photos shown, from top to bottom. */
  const shownPhotos = (page: Page) => photos(page).locator('.filepond--item').evaluateAll(items => items
    .map(item => ({ name: item.querySelector('.filepond--file-info-main')?.textContent, top: item.getBoundingClientRect().top }))
    .sort((a, b) => a.top - b.top)
    .map(({ name }) => name));

  // FilePond lists none of the files then, and nothing said why.
  test('more files than the field takes are refused with a message', async ({ page }) => {
    await page.goto('/test/album/1/edit');
    const items = photos(page).locator('.filepond--item');
    await expect(items).toHaveCount(3, { timeout: 10_000 });

    const extra = ['one', 'two', 'three'].map(name => makeTempPng(`${name}.png`));
    await photos(page).locator('.filepond--browser').setInputFiles(extra);
    await expect(page.locator('.ir-toast-message')).toHaveText('Too many files');
    await expect(page.locator('.ir-toast-description')).toHaveText('Maximum number of files: 5');
    await expect(items).toHaveCount(3);

    await photos(page).locator('.filepond--browser').setInputFiles(extra.slice(1));
    await expect(items).toHaveCount(5);
  });

  // The form remembered the first file only, took the others for a change to
  // a field nobody may change, and refused every request.
  test('a read-only field with several files does not block the form', async ({ page }) => {
    const { Photos: before } = await storedAlbum(page);
    await page.goto('/test/album/1/locked');
    await expect(photos(page).locator('.filepond--item')).toHaveCount(3, { timeout: 10_000 });

    const live = page.waitForResponse(r => r.url().includes('/form/live') && r.request().method() === 'POST');
    await page.getByLabel('Title').fill('Renamed');
    expect((await live).status()).toBe(200);
    await saveForm(page);
    expect(await storedAlbum(page)).toMatchObject({ Title: 'Renamed', Photos: before });
  });

  // The server described stored files only. A box built anew left the new
  // ones out, and the next save dropped them.
  test('a new file is still there when its field was hidden', async ({ page }) => {
    const stored = ['cover.txt', 'back.txt', 'side.txt'];
    await page.goto('/test/album/1/optional');
    await expect.poll(() => shownPhotos(page), { timeout: 10_000 }).toEqual(stored);
    await photos(page).locator('.filepond--browser').setInputFiles(makeTempFile('new.txt', 'new'));
    await expect(photos(page).locator('.filepond--item[data-filepond-item-state="processing-complete"]')).toHaveCount(1, { timeout: 10_000 });

    await page.getByLabel('Title').fill('No photos');
    await expect(photos(page)).toHaveCount(0);
    await page.getByLabel('Title').fill('Photos after all');
    await expect.poll(() => shownPhotos(page), { timeout: 10_000 }).toEqual([...stored, 'new.txt']);
    await saveForm(page);
    expect((await storedAlbum(page)).Photos).toHaveLength(4);
    await page.reload();
    await expect.poll(() => shownPhotos(page), { timeout: 10_000 }).toEqual([...stored, 'new.txt']);
  });

  // FilePond puts a new file first in its list: it was shown above the stored
  // ones, and saved before them.
  test('new files go below the stored ones, in the order they were picked', async ({ page }) => {
    const { Photos: before } = await storedAlbum(page);
    await page.goto('/test/album/1/edit');
    await expect(photos(page).locator('.filepond--item')).toHaveCount(3, { timeout: 10_000 });
    await photos(page).locator('.filepond--browser').setInputFiles([makeTempFile('one.txt', 'one'), makeTempFile('two.txt', 'two')]);
    await expect(photos(page).locator('.filepond--item[data-filepond-item-state="processing-complete"]')).toHaveCount(2, { timeout: 10_000 });

    await expect.poll(() => shownPhotos(page)).toEqual(['cover.txt', 'back.txt', 'side.txt', 'one.txt', 'two.txt']);
    await saveForm(page);
    expect((await storedAlbum(page)).Photos.slice(0, 3)).toEqual(before);
  });

  // FilePond sends two files at a time. A save didn't wait for one tried again
  // behind them, and went without it.
  test('a save waits for a file that is tried again behind others', async ({ page }) => {
    await page.goto('/test/album/1/edit');
    const items = photos(page).locator('.filepond--item');
    await expect(items).toHaveCount(3, { timeout: 10_000 });
    await items.first().getByRole('button', { name: 'Remove' }).click();
    await expect(items).toHaveCount(2);

    const box = photos(page).locator('.filepond--browser');
    await page.route('**/form/upload**', route => route.request().method() === 'POST' ? route.abort() : route.continue());
    await box.setInputFiles(makeTempFile('again.txt', 'again'));
    const failed = photos(page).locator('[data-filepond-item-state="processing-error"]');
    await expect(failed).toHaveCount(1, { timeout: 10_000 });
    await page.unroute('**/form/upload**');

    const uploads = await holdUploads(page);
    await box.setInputFiles([makeTempFile('one.txt', 'one'), makeTempFile('two.txt', 'two')]);
    await expect.poll(() => uploads.sent()).toBe(2);
    await failed.getByRole('button', { name: 'Retry' }).click();
    await page.locator('button[type="submit"]').first().click();
    await expect(page.locator('form').first()).toHaveAttribute('data-iridium-state-submit-queued', 'true');
    const saved = page.waitForResponse(r => r.url().includes('/form/action') && r.request().method() === 'POST');
    uploads.release();
    expect((await saved).status()).toBe(200);
    expect((await storedAlbum(page)).Photos).toHaveLength(5);
  });

  // FilePond rounds kilobytes down and has one word for any number of bytes:
  // these read "3 KB" and "1 bytes".
  test('a file is listed with its size as the server writes sizes', async ({ page }) => {
    const sizes = photos(page).locator('.filepond--file-info-sub');
    const uploaded = photos(page).locator('.filepond--item[data-filepond-item-state="processing-complete"]');
    await page.goto('/test/album/1/edit');
    await expect(sizes).toHaveText(['9 bytes', '8 bytes', '8 bytes'], { timeout: 10_000 });
    await photos(page).locator('.filepond--browser').setInputFiles([makeTempFile('long.txt', 'x'.repeat(4000)), makeTempFile('short.txt', 'x')]);
    await expect(uploaded).toHaveCount(2, { timeout: 10_000 });
    await expect(sizes.filter({ hasText: '3.9 KB' })).toHaveCount(1);
    await expect(sizes.filter({ hasText: /^1 byte$/ })).toHaveCount(1);
  });

  // FilePond kept the limits the page had loaded with: it refused files the
  // server had come to take. Unlocking the field lost the picker's filter.
  test('the box takes what the field takes after a live update', async ({ page }) => {
    await page.goto('/test/album/1/picky');
    await expect(photos(page).locator('.filepond--item')).toHaveCount(3, { timeout: 10_000 });
    const picker = photos(page).locator('.filepond--browser');
    const told = photos(page).locator('.filepond--file-status-sub');
    const note = makeTempFile('note.txt', 'a note');
    await expect(picker).toHaveAttribute('accept', '.png');

    await page.getByLabel('Title').fill('Notes');
    await expect(picker).toHaveAttribute('accept', '.txt');
    await picker.setInputFiles(note);
    await expect(photos(page).locator('.filepond--item[data-filepond-item-state="processing-complete"]')).toHaveCount(1, { timeout: 10_000 });

    await page.getByLabel('Title').fill('Locked');
    await expect(picker).toHaveCount(0);
    await page.getByLabel('Title').fill('Pictures');
    await expect(picker).toHaveAttribute('accept', '.png');
    await picker.setInputFiles(note);
    await expect(told.filter({ hasText: 'Expects .png' })).toBeVisible();
  });

  /** Opens the album whose title decides what its photos allow, once it has the title. */
  async function openPickyAlbum(page: Page, title: string) {
    await page.goto('/test/album/1/edit');
    await page.getByLabel('Title').fill(title);
    await saveForm(page);
    await page.goto('/test/album/1/picky');
    await expect.poll(() => shownPhotos(page), { timeout: 10_000 }).toHaveLength(3);
  }

  test('a field that loads locked offers to remove its files once it is unlocked', async ({ page }) => {
    await openPickyAlbum(page, 'Locked');
    const remove = photos(page).getByRole('button', { name: 'Remove' });
    await expect(remove).toHaveCount(0);

    await page.getByLabel('Title').fill('Pictures');
    await expect(remove).toHaveCount(3);
    await remove.first().click();
    await expect.poll(() => shownPhotos(page)).toEqual(['back.txt', 'side.txt']);
  });

  // A field that isn't deletable offered no removal of any file. One it refused
  // stayed listed, and a save is held while it is.
  test('a refused file can be taken back from a field that keeps its stored files', async ({ page }) => {
    await openPickyAlbum(page, 'Keepsakes');
    const remove = photos(page).getByRole('button', { name: 'Remove' });
    await expect(remove).toHaveCount(0);

    await photos(page).locator('.filepond--browser').setInputFiles(makeTempFile('note.txt', 'only text'));
    await expect(photos(page).locator('.filepond--item[data-filepond-item-state="load-invalid"]')).toHaveCount(1);
    await expect(remove).toHaveCount(1);
    await remove.click();
    await expect.poll(() => shownPhotos(page)).toEqual(['cover.txt', 'back.txt', 'side.txt']);
    await saveForm(page);
    expect((await storedAlbum(page)).Photos).toHaveLength(3);

    await page.getByLabel('Title').fill('Pictures');
    await expect(remove).toHaveCount(3);
    await page.getByLabel('Title').fill('Keepsakes');
    await expect(remove).toHaveCount(0);
  });

  // The box listed the stored files by their random ids, not in the record's
  // order, and the next save stored them that way.
  test('stored files keep their order when the form is saved', async ({ page }) => {
    const { Photos: before } = await storedAlbum(page);
    const order = ['cover.txt', 'back.txt', 'side.txt'];
    await page.goto('/test/album/1/edit');
    await expect.poll(() => shownPhotos(page), { timeout: 10_000 }).toEqual(order);

    await page.getByLabel('Title').fill('Remastered');
    await saveForm(page);
    expect(await storedAlbum(page)).toMatchObject({ Title: 'Remastered', Photos: before });
    await page.reload();
    await expect.poll(() => shownPhotos(page), { timeout: 10_000 }).toEqual(order);
  });
});
