import { test, expect, type Page } from '../fixtures';
import { pressInToast } from '../support/toasts';

/**
 * A page opened before a deploy keeps the old build's scripts and styles. A
 * link on it, or Back, loads the next page in full, once; anything else goes
 * on as it is, and the page says that there is a new version. Runs in WebKit
 * as well: the two differ in what a page load does to the history.
 */

type Build = 'old' | 'new';

const buildMeta = 'meta[name="iridium-build"]';

// Stands an older build in front of the server, as a deploy does: which one
// answers a page load and which one an htmx request can be changed at any
// time. Both are the old one at first. Returns the page loads so far as well.
async function beforeADeploy(page: Page) {
  const servers: { pages: Build; htmx: Build; loads: string[] } = { pages: 'old', htmx: 'old', loads: [] };
  await page.route(url => url.pathname.startsWith('/test/'), async route => {
    const request = route.request();
    const loads = request.isNavigationRequest();
    if (loads) servers.loads.push(new URL(request.url()).pathname);
    if (request.headers()['accept']?.includes('text/event-stream') || (loads ? servers.pages : servers.htmx) === 'new') {
      return route.fallback();
    }
    // The old build's server knows no other build, and names its own.
    const { 'x-iridium-build': _, ...asked } = request.headers();
    const response = await route.fetch({ headers: asked });
    const { 'content-encoding': __, 'content-length': ___, ...headers } = response.headers();
    if (headers['x-iridium-build']) headers['x-iridium-build'] = 'older-build';
    const body = (await response.text()).replace(/(<meta name="iridium-build" content=")[^"]*/, '$1older-build');
    await route.fulfill({ response, headers, body });
  });
  return Object.assign(servers, {
    deploy() { servers.pages = servers.htmx = 'new'; },
  });
}

const sidebarLink = (page: Page, path: string) => page.locator(`[data-sidebar] a[href="${path}"]`).first();
const sortByName = (page: Page) => page.locator('th', { hasText: 'Name' }).locator('.ir-table-header-sort-icon').click();
const notice = (page: Page) => page.locator('#iridium-new-build');

async function expectBuild(page: Page, build: Build) {
  await expect(page.locator(buildMeta)).toHaveAttribute('content', build === 'old' ? 'older-build' : /^[0-9a-f]{12}$/);
}

// Waits for the table's rows a click on the page asks for.
async function refreshTable(page: Page, click: () => Promise<void>) {
  await Promise.all([page.waitForResponse(response => response.url().includes('/test/city/table')), click()]);
}

test.describe('a page open across a deploy', () => {
  // WebKit reports the live stream that a page load cuts off.
  test.use({ allowedPageProblems: [/\/ir\/sse due to access control checks/] });

  test('loads the next page in full, and only that one', async ({ page }) => {
    const servers = await beforeADeploy(page);
    await page.goto('/test/city');
    await sidebarLink(page, '/test/city/modal').click();
    await expect(page).toHaveURL(/\/test\/city\/modal$/);
    await expectBuild(page, 'old');
    expect(servers.loads).toEqual(['/test/city']);

    servers.deploy();
    await sidebarLink(page, '/test/city/create').click();
    await expect(page).toHaveURL(/\/test\/city\/create$/);
    await expectBuild(page, 'new');
    await sidebarLink(page, '/test/city/modal').click();
    await expect(page).toHaveURL(/\/test\/city\/modal$/);
    await expect(page.locator('#content table tbody tr').first()).toBeVisible();
    expect(servers.loads).toEqual(['/test/city', '/test/city/create']);
  });

  test('loads the page Back goes to in full, and Forward still works', async ({ page }) => {
    const servers = await beforeADeploy(page);
    await page.goto('/test/city');
    await sidebarLink(page, '/test/city/modal').click();
    await expect(page).toHaveURL(/\/test\/city\/modal$/);
    await sidebarLink(page, '/test/city/create').click();
    await expect(page).toHaveURL(/\/test\/city\/create$/);

    servers.deploy();
    await page.goBack({ waitUntil: 'commit' });
    await expect(page).toHaveURL(/\/test\/city\/modal$/);
    await expectBuild(page, 'new');
    await expect(page.locator('#content table tbody tr').first()).toBeVisible();
    expect(servers.loads).toEqual(['/test/city', '/test/city/modal']);

    await page.goForward({ waitUntil: 'commit' });
    await expect(page).toHaveURL(/\/test\/city\/create$/);
    await expect(page.locator('#content input[name="Name"]')).toBeVisible();
    await page.goBack({ waitUntil: 'commit' });
    await page.goBack({ waitUntil: 'commit' });
    await expect(page).toHaveURL(/\/test\/city$/);
    await expect(page.locator('#content table tbody tr').first()).toBeVisible();
  });

  // Halfway through a deploy the servers of both builds answer in turn.
  test('that comes back old is not loaded in full again', async ({ page }) => {
    const servers = await beforeADeploy(page);
    await page.goto('/test/city');
    servers.htmx = 'new';
    await sidebarLink(page, '/test/city/create').click();
    await expect(page).toHaveURL(/\/test\/city\/create$/);
    await expect.poll(() => servers.loads).toEqual(['/test/city', '/test/city/create']);
    await expectBuild(page, 'old');

    await sidebarLink(page, '/test/city/modal').click();
    await expect(page).toHaveURL(/\/test\/city\/modal$/);
    await expect(page.locator('#content table tbody tr').first()).toBeVisible();
    await sidebarLink(page, '/test/city').click();
    await expect(page).toHaveURL(/\/test\/city$/);
    expect(servers.loads).toEqual(['/test/city', '/test/city/create']);
  });

  test('says once that there is a new version, and loads it when asked', async ({ page }) => {
    await page.clock.install();
    const servers = await beforeADeploy(page);
    await page.goto('/test/city');
    await refreshTable(page, () => sortByName(page));
    await page.clock.fastForward(6_000);
    await expect(notice(page)).toHaveCount(0);

    servers.deploy();
    await refreshTable(page, () => sortByName(page));
    await page.clock.fastForward(6_000);
    await expect(notice(page)).toContainText('A new version is available');
    await expect(notice(page)).toContainText('Reload to update.');

    await pressInToast(notice(page).getByRole('button', { name: 'Dismiss' }));
    await expect(notice(page)).toHaveCount(0);
    await refreshTable(page, () => sortByName(page));
    await page.clock.fastForward(6_000);
    await expect(notice(page)).toHaveCount(0);
    expect(servers.loads).toEqual(['/test/city']);
    await expectBuild(page, 'old');

    servers.pages = 'old';
    await page.reload();
    await expectBuild(page, 'old');
    await refreshTable(page, () => sortByName(page));
    await page.clock.fastForward(6_000);
    servers.deploy();
    await pressInToast(notice(page).getByRole('button', { name: 'Reload page' }));
    await expectBuild(page, 'new');
    await expect(notice(page)).toHaveCount(0);
  });

  test('does not say so over what someone is typing', async ({ page }) => {
    await page.clock.install();
    const servers = await beforeADeploy(page);
    await page.goto('/test/city');
    servers.deploy();
    const search = page.getByRole('textbox', { name: 'Search' });
    await refreshTable(page, () => search.pressSequentially('Ber'));
    await page.clock.fastForward(6_000);
    await page.clock.fastForward(6_000);
    await expect(notice(page)).toHaveCount(0);

    await search.blur();
    await page.clock.fastForward(6_000);
    await expect(notice(page)).toBeVisible();

    await search.pressSequentially('l');
    await expect(notice(page)).toHaveCount(0);
    await search.blur();
    await page.clock.fastForward(6_000);
    await expect(notice(page)).toBeVisible();
  });

  // A form's page is loaded again after a save, which would take the toast
  // with it.
  test('saves as before, and keeps the toast that says so', async ({ page }) => {
    await page.clock.install();
    const servers = await beforeADeploy(page);
    await page.goto('/test/contact');
    servers.deploy();
    await page.getByRole('textbox', { name: 'Your name' }).fill('Ada');
    await Promise.all([
      page.waitForResponse(response => response.request().method() === 'GET' && response.url().endsWith('/test/contact')),
      page.locator('form button[type="submit"]').click(),
    ]);
    await expect(page.locator('.ir-toast-item')).toHaveText(/Message received/);
    await expectBuild(page, 'old');
    await expect(notice(page)).toHaveCount(0);
    await page.clock.fastForward(6_000);
    await expect(notice(page)).toBeVisible();
    expect(servers.loads).toEqual(['/test/contact']);
  });

  // The browser asks about a page that loads in full, too.
  test('asks about unsaved changes once', async ({ page }) => {
    const servers = await beforeADeploy(page);
    await page.goto('/test/city/1/edit');
    servers.deploy();
    const form = page.locator('#content form');
    await form.locator('input[name="Name"]').click();
    await page.keyboard.type(' edited');
    await expect(form).toHaveAttribute('data-iridium-form-dirty', 'true');

    const askedByTheBrowser: string[] = [];
    page.on('dialog', dialog => {
      askedByTheBrowser.push(dialog.type());
      void dialog.accept();
    });
    await sidebarLink(page, '/test/city').click();
    const asked = page.locator('dialog[open]');
    await expect(asked).toContainText('unsaved changes');
    expect(servers.loads).toEqual(['/test/city/1/edit']);
    await asked.getByRole('button', { name: 'Continue', exact: true }).click();
    await expect(page).toHaveURL(/\/test\/city$/);
    await expectBuild(page, 'new');
    expect(askedByTheBrowser).toEqual([]);
  });
});
