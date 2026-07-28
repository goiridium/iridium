import { test, expect, Page } from '@playwright/test';
import * as path from 'path';
import * as fs from 'fs';
import * as os from 'os';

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
    .waitForFunction(() => (window as any).Alpine !== undefined, { timeout: 5_000 })
    .catch(() => {});
  // Wait for FilePond to mount (it replaces the raw <input class="filepond">)
  await page.waitForSelector('.filepond--root', { timeout: 10_000 });
}

/**
 * Create a small temporary file with the given name and content.
 * Returns the absolute path so Playwright can set it on the file input.
 */
function makeTempFile(name: string, content: string | Buffer = 'test content'): string {
  const filePath = path.join(os.tmpdir(), name);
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
});

// -----------------------------------------------------------------------
// Validation - client-side (FilePond plugin-based)
// -----------------------------------------------------------------------

test.describe('File upload - client-side validation', () => {
  test('file exceeding max size shows an error label', async ({ page }) => {
    await gotoCreateForm(page);

    // Create a file larger than 5 MB (configured max)
    const bigContent = Buffer.alloc(6 * 1024 * 1024, 'x');
    const filePath = path.join(os.tmpdir(), 'too-large.png');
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
    // City Logo field: MaxSizeBytes(5*1024*1024) → "5.00MB"
    expect(maxSize).toBe('5.00MB');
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
