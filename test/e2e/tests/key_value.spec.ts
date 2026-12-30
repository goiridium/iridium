import { test, expect, Page } from '../fixtures';

/**
 * Key-value field E2E tests. Its rows are repeater rows: add, remove and
 * reorder travel as structural commands in `_iridium_meta` through the live
 * route, and the server re-renders the rows in their new order.
 *
 * The fixture form (`/test/city/key-value`) is a create form seeded with
 * three pairs (attr-a colour=red, attr-b size=L, attr-c fit=slim).
 */

const KEY_VALUE_URL = '/test/city/key-value';
const LIVE_ROUTE_SUFFIX = '/form/live';
const ROOT = '[data-field-key-value][data-repeater-name="Attributes"]';

async function gotoKeyValue(page: Page) {
    await page.goto(KEY_VALUE_URL);
    await page.waitForFunction(
        selector => document.querySelectorAll(`${selector} [data-repeater-card]`).length === 3,
        ROOT,
        { timeout: 10_000 },
    );
    // Let the form's first self-sync settle, then wait for Alpine to bind the
    // rows' handlers, so a click never lands on a node about to be replaced.
    await page.evaluate(() => new Promise<void>(resolve => {
        document.body.addEventListener('htmx:after:settle', () => setTimeout(resolve, 50), { once: true });
        setTimeout(resolve, 3000);
    }));
    await page.waitForFunction(
        selector => {
            const el = document.querySelector(selector);
            return Boolean(el && (window as any).Alpine?.$data(el)?.removeItem);
        },
        ROOT,
        { timeout: 10_000 },
    );
}

function rowIDs(page: Page) {
    return page.locator(`${ROOT} [data-repeater-card]`).evaluateAll(rows =>
        rows.map(row => row.getAttribute('data-repeater-item-id') || ''),
    );
}

function keys(page: Page) {
    return page.locator(`${ROOT} input[name$=".Key"]`).evaluateAll(inputs =>
        inputs.map(input => (input as HTMLInputElement).value),
    );
}

function submittedMeta(response: { request(): { postData(): string | null } }): Record<string, unknown> {
    const body = response.request().postData() || '';
    const match = body.match(/name="_iridium_meta"\r\n\r\n([\s\S]*?)\r\n--/);
    return JSON.parse(match ? match[1] : '{}');
}

function liveResponse(page: Page) {
    return page.waitForResponse(response =>
        response.url().includes(LIVE_ROUTE_SUFFIX) && response.request().method() === 'POST',
    );
}

test('shows each pair as a row of a key and a value under the column headings', async ({ page }) => {
    await gotoKeyValue(page);

    const root = page.locator(ROOT);
    await expect(root.locator('.ir-key-value-heading')).toHaveText(['Key', 'Value']);
    expect(await keys(page)).toEqual(['colour', 'size', 'fit']);
    await expect(root.locator('input[name="Attributes[1].Value"]')).toHaveValue('L');
    // Each input keeps a label for assistive technology.
    await expect(root.getByLabel('Key').first()).toHaveValue('colour');
});

test('adding a row appends an empty pair through the live route', async ({ page }) => {
    await gotoKeyValue(page);

    const response = liveResponse(page);
    await page.locator(`${ROOT} [data-key-value-add]`).click();
    expect((await response).status()).toBe(200);
    expect(submittedMeta(await response).commands).toEqual([{ type: 'add', path: 'Attributes' }]);

    await expect.poll(() => keys(page)).toEqual(['colour', 'size', 'fit', '']);
    await expect(page.getByText(/can no longer be continued/i)).toHaveCount(0);
});

test('removing a row drops its pair through the live route', async ({ page }) => {
    await gotoKeyValue(page);

    const response = liveResponse(page);
    await page.locator(`${ROOT} [data-repeater-card]`).nth(0).locator('[data-repeater-remove]').click();
    expect((await response).status()).toBe(200);
    expect(submittedMeta(await response).commands).toEqual([{ type: 'remove', path: 'Attributes', item_id: 'attr-a' }]);

    await expect.poll(() => rowIDs(page)).toEqual(['attr-b', 'attr-c']);
    expect(await keys(page)).toEqual(['size', 'fit']);
});

test('dragging a row reorders the pairs through the live route', async ({ page }) => {
    await gotoKeyValue(page);

    const root = page.locator(ROOT);
    const handle = root.locator('[data-repeater-card]').nth(0).locator('[data-repeater-handle]');
    const rows = root.locator('.ir-key-value-rows');
    await rows.scrollIntoViewIfNeeded();
    const handleBox = await handle.boundingBox();
    const rowsBox = await rows.boundingBox();
    if (!handleBox || !rowsBox) throw new Error('key-value rows are not laid out');

    const response = liveResponse(page);
    // Drag the first row's handle to just above the list's bottom edge, so it
    // lands after the last row.
    await page.mouse.move(handleBox.x + handleBox.width / 2, handleBox.y + handleBox.height / 2);
    await page.mouse.down();
    await page.mouse.move(handleBox.x + handleBox.width / 2, rowsBox.y + rowsBox.height - 4, { steps: 25 });
    // The rows follow the pointer 20 times a second. WebKit reports the whole
    // move at once, so let go once the row is there, as a person does.
    await expect.poll(() => rowIDs(page)).toEqual(['attr-b', 'attr-c', 'attr-a']);
    await page.mouse.up();

    expect((await response).status()).toBe(200);
    expect(submittedMeta(await response).commands).toEqual([
        { type: 'reorder', path: 'Attributes', order: ['attr-b', 'attr-c', 'attr-a'] },
    ]);
    await expect.poll(() => keys(page)).toEqual(['size', 'fit', 'colour']);
});

test('the arrow keys on a row\'s drag handle move the pair', async ({ page }) => {
    await gotoKeyValue(page);

    const root = page.locator(ROOT);
    const handle = root.locator('[data-repeater-item-id="attr-c"]').getByRole('button', { name: 'use the up and down arrows' });
    const response = liveResponse(page);
    await handle.press('ArrowUp');

    expect(submittedMeta(await response).commands).toEqual([
        { type: 'reorder', path: 'Attributes', order: ['attr-a', 'attr-c', 'attr-b'] },
    ]);
    await expect.poll(() => keys(page)).toEqual(['colour', 'fit', 'size']);
    await expect(root.getByRole('status')).toHaveText('Moved to position 2 of 3');
    await expect(handle).toBeFocused();
});

test('a key an earlier row uses is refused on submit', async ({ page }) => {
    await gotoKeyValue(page);

    const root = page.locator(ROOT);
    await root.locator('input[name="Attributes[2].Key"]').fill('colour');
    await Promise.all([
        page.waitForResponse(response => response.url().includes('/form/action') && response.request().method() === 'POST'),
        page.locator('form.ir-form button[type="submit"]').click(),
    ]);

    const rowsWithMessages = root.locator('[data-repeater-card]').filter({ hasText: 'This key is already used' });
    await expect(rowsWithMessages).toHaveCount(1);
    await expect(rowsWithMessages).toHaveAttribute('data-repeater-item-id', 'attr-c');
});

// A locked key-value field has no add button, so its last row ends the table.
// The row's background covered the table's rounded corners, which left gaps in
// its border.
test('the last row of a locked key-value keeps the table\'s corners round', async ({ page }) => {
  await page.goto('/test/city');
  const radius = async (footer: string) => {
    const row = '<div class="ir-key-value-row"><div class="ir-key-value-cell">k</div><div class="ir-key-value-cell">v</div></div>';
    await page.setContent(`<!doctype html><html><head>
      <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
      <link rel="stylesheet" href="/static/assets/css/iridium.css">
      </head><body><div class="ir-key-value-table"><div class="ir-key-value-header"><div class="ir-key-value-heading">Key</div></div>
      <div class="ir-key-value-rows">${row}${row}</div>${footer}</div></body></html>`);
    return page.evaluate(() => [...document.querySelectorAll('.ir-key-value-table, .ir-key-value-row')].map(element => {
      const style = getComputedStyle(element);
      return [style.borderBottomLeftRadius, style.borderBottomRightRadius];
    }));
  };

  const [table, first, last] = await radius('');
  expect(last, 'the last row is as round as the table').toEqual(table);
  expect(first).toEqual(['0px', '0px']);

  const [, , above] = await radius('<button type="button" class="ir-key-value-add">Add</button>');
  expect(above, 'a row above the add button is square').toEqual(['0px', '0px']);
});

// A field in one of several columns on a phone is about 60 px wide, and the
// words of some languages are wider than that.
test('a key-value field\'s words stay in their boxes in a narrow column', async ({ page }) => {
  await page.goto('/test/city');
  for (const [lang, key, value, add] of [
    ['de', 'Schlüssel', 'Wert', 'Zeile hinzufügen'],
    ['pt', 'Chave', 'Valor', 'Adicionar linha'],
  ]) {
    for (const width of [60, 90, 300]) {
      await page.setContent(`<!doctype html><html lang="${lang}"><head>
        <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
        <link rel="stylesheet" href="/static/assets/css/iridium.css">
        </head><body><div class="ir-key-value-table" style="width: ${width}px">
        <div class="ir-key-value-header"><div class="ir-key-value-heading">${key}</div><div class="ir-key-value-heading">${value}</div></div>
        <button type="button" class="ir-key-value-add"><svg width="16" height="16"></svg><span>${add}</span></button>
        </div></body></html>`);
      const escaped = await page.evaluate(() => [...document.querySelectorAll('.ir-key-value-heading, .ir-key-value-add')].filter(box => {
        if (getComputedStyle(box).overflowX !== 'visible') return false;
        const text = document.createRange();
        text.selectNodeContents(box);
        const inner = text.getBoundingClientRect();
        const outer = box.getBoundingClientRect();
        return inner.left < outer.left || inner.right > outer.right || inner.bottom > outer.bottom;
      }).map(box => box.textContent));
      expect(escaped, `${lang} at ${width}px`).toEqual([]);
    }
  }
});
