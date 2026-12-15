import { test, expect, Page } from '../fixtures';

/**
 * How htmx's morph treats what Alpine's x-for and x-if templates rendered.
 * The server's markup holds only the templates, so the morph must keep
 * Alpine's elements, take any change the server made to a template, and
 * leave the templates working afterwards. Alpine 3.16 stopped rendering the
 * templates while it clones a node for a morph, and htmx removed what they
 * had rendered: a select lost its chosen labels to every live request.
 * These checks run on a small component, so a change in either library shows
 * here first. Runs in WebKit as well.
 */

const component = (version: string) => `
  <div x-data="{ items: ['one', 'two'], shown: true }" data-probe>
    <ul>
      <template x-for="item in items" :key="item">
        <li data-version="${version}" x-text="item"></li>
      </template>
    </ul>
    <div>
      <template x-if="shown">
        <p data-version="${version}">shown</p>
      </template>
    </div>
  </div>`;

async function mountProbe(page: Page) {
  await page.goto('/test/city');
  await page.waitForFunction(() => (window as any).Alpine && (window as any).htmx);
  await page.evaluate(markup => {
    const probe = document.createElement('div');
    probe.id = 'morph-probe';
    probe.innerHTML = markup;
    document.querySelector('[data-content]')!.prepend(probe);
    (window as any).Alpine.initTree(probe);
  }, component('1'));
  await expect(page.locator('#morph-probe li')).toHaveText(['one', 'two']);
}

async function morphProbe(page: Page, markup: string) {
  await page.route('**/__morph-probe', route => route.fulfill({ contentType: 'text/html', body: markup }));
  await page.evaluate(() => (window as any).htmx.ajax('GET', '/__morph-probe', { target: '#morph-probe', swap: 'innerMorph' }));
  await expect(page.locator('#morph-probe p')).toHaveAttribute('data-version', '2');
}

test.describe('Alpine templates under htmx morph', () => {
  test('a morph keeps what x-for and x-if rendered, as the same elements', async ({ page }) => {
    await mountProbe(page);
    await page.evaluate(() => {
      document.querySelectorAll('#morph-probe li, #morph-probe p').forEach(el => { (el as any).__kept = true; });
    });

    await morphProbe(page, component('2'));

    await expect(page.locator('#morph-probe li')).toHaveText(['one', 'two']);
    expect(await page.locator('#morph-probe li, #morph-probe p')
      .evaluateAll(elements => elements.map(el => (el as any).__kept === true)))
      .toEqual([true, true, true]);
  });

  test('a morph applies the server\'s template changes to the rendered elements', async ({ page }) => {
    await mountProbe(page);
    await morphProbe(page, component('2'));

    await expect(page.locator('#morph-probe li')).toHaveCount(2);
    for (const item of await page.locator('#morph-probe li').all()) {
      await expect(item).toHaveAttribute('data-version', '2');
    }
  });

  test('the templates keep rendering after a morph', async ({ page }) => {
    await mountProbe(page);
    await morphProbe(page, component('2'));

    await page.evaluate(() => {
      const data = (window as any).Alpine.$data(document.querySelector('[data-probe]'));
      data.items.push('three');
      data.shown = false;
    });
    await expect(page.locator('#morph-probe li')).toHaveText(['one', 'two', 'three']);
    await expect(page.locator('#morph-probe p')).toHaveCount(0);
  });

  // A menu or a select's options live in a teleported copy in <body>.
  // alpine-compat morphs that copy against the one Alpine's clone of the
  // server's template makes, so it relies on the clone still making one.
  test('a morph updates a teleported copy and keeps what its x-for rendered', async ({ page }) => {
    await mountProbe(page);
    await page.evaluate(markup => {
      const probe = document.querySelector('#morph-probe')!;
      probe.innerHTML = markup;
      (window as any).Alpine.initTree(probe);
    }, teleported('1'));
    const list = page.locator('body > ul[data-teleported]');
    await expect(list.locator('li')).toHaveText(['one', 'two']);
    await list.evaluate(el => { (el as any).__kept = true; });

    await page.route('**/__morph-probe', route => route.fulfill({ contentType: 'text/html', body: teleported('2') }));
    await page.evaluate(() => (window as any).htmx.ajax('GET', '/__morph-probe', { target: '#morph-probe', swap: 'innerMorph' }));

    await expect(list).toHaveAttribute('data-version', '2');
    await expect(list).toHaveCount(1);
    expect(await list.evaluate(el => (el as any).__kept === true)).toBe(true);
    await expect(list.locator('li')).toHaveText(['one', 'two']);
    for (const item of await list.locator('li').all()) {
      await expect(item).toHaveAttribute('data-version', '2');
    }

    await page.evaluate(() => {
      (window as any).Alpine.$data(document.querySelector('[data-teleport-probe]')).items.push('three');
    });
    await expect(list.locator('li')).toHaveText(['one', 'two', 'three']);
  });
});

const teleported = (version: string) => `
  <div x-data="{ items: ['one', 'two'] }" data-teleport-probe>
    <template x-teleport="body">
      <ul data-teleported data-version="${version}">
        <template x-for="item in items" :key="item">
          <li data-version="${version}" x-text="item"></li>
        </template>
      </ul>
    </template>
  </div>`;
