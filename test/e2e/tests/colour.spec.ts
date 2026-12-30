import { test, expect, Page } from '../fixtures';

/**
 * The colour field (test/e2e/server/resources/city_colour.go).
 */
async function gotoColour(page: Page) {
  await page.goto('/test/city/colour');
  await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
}

// The field's colour input (an empty field's input has no name, so it is
// found by its id), the field around it and its hex label. A `has` locator
// is matched inside the field's own element, so it names the input alone:
// `.ir-color input#...` would look for a second .ir-color within it.
function swatch(page: Page, name: string) {
  return page.locator(`.ir-color input#${name}`);
}

function colourField(page: Page, name: string) {
  return page.locator('.ir-color', { has: page.locator(`input#${name}`) });
}

function label(page: Page, name: string) {
  return colourField(page, name).locator('.ir-color-value');
}

test.describe('Colour', () => {
  // The field showed its stored text (#FF8800) while the browser keeps and
  // submits #ff8800, and a read-only colour holding #FF8800 refused every
  // request of its form as a changed value ("This form can no longer be
  // continued").
  test('an upper-case colour shows and submits as the browser keeps it', async ({ page }) => {
    await gotoColour(page);
    const live = page.waitForResponse(response => response.url().includes('/form/live'));
    await page.locator('input[name="Name"]').fill('Halifax');
    expect((await live).status()).toBe(200);
    await expect(label(page, 'Description')).toHaveText('#ff8800');
  });

  // The hex label kept the colour from before a live update's morph: when
  // the server set the colour (Name "ocean" picks #0077be), the swatch
  // changed and the label didn't.
  test('the label follows a colour a live update sets', async ({ page }) => {
    await gotoColour(page);
    const live = page.waitForResponse(response => response.url().includes('/form/live'));
    await page.locator('input[name="Name"]').fill('ocean');
    expect((await live).status()).toBe(200);
    await expect(page.locator('input[name="Notes"]')).toHaveValue('#0077be');
    await expect(label(page, 'Notes')).toHaveText('#0077be');
  });

  // Browsers ignore readonly on a colour input, so a read-only colour opened
  // its picker; the click that opens it is cancelled on a read-only colour.
  test('a read-only colour does not open its picker', async ({ page }) => {
    await gotoColour(page);
    const cancelled = (name: string) => swatch(page, name).evaluate(input => {
      const click = new MouseEvent('click', { bubbles: true, cancelable: true });
      input.dispatchEvent(click);
      return click.defaultPrevented;
    });
    expect(await cancelled('Description')).toBe(true);
    expect(await cancelled('Notes')).toBe(false);
  });

  // A colour input always holds a colour, so an empty field showed and saved
  // black. An empty field posts nothing and shows no colour; a picked colour
  // can be cleared again, which a live field sends at once.
  test('an empty colour stays empty, and a picked one can be cleared', async ({ page }) => {
    // The browser complained in its console of a value that is no colour.
    const complaints: string[] = [];
    page.on('console', message => {
      if (message.text().includes('#rrggbb')) complaints.push(message.text());
    });
    await gotoColour(page);
    const notes = swatch(page, 'Notes');
    const field = colourField(page, 'Notes');
    await expect(notes).not.toHaveAttribute('name');
    await expect(field).toHaveAttribute('data-empty', '');
    await expect(label(page, 'Notes')).toHaveText('');
    expect(complaints).toEqual([]);

    const picked = page.waitForResponse(response => response.url().includes('/form/live'));
    await notes.evaluate((input: HTMLInputElement) => {
      input.value = '#123456';
      input.dispatchEvent(new Event('input', { bubbles: true }));
      input.dispatchEvent(new Event('change', { bubbles: true }));
    });
    expect((await picked).status()).toBe(200);
    await expect(page.locator('input[name="Notes"]')).toHaveValue('#123456');
    await expect(label(page, 'Notes')).toHaveText('#123456');
    await expect(field).not.toHaveAttribute('data-empty');

    const cleared = page.waitForResponse(response => response.url().includes('/form/live'));
    await field.locator('.ir-color-clear').click();
    expect((await cleared).status()).toBe(200);
    await expect(notes).not.toHaveAttribute('name');
    await expect(field).toHaveAttribute('data-empty', '');
    await expect(label(page, 'Notes')).toHaveText('');
  });
});
