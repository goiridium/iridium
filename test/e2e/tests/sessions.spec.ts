import { test, expect, type BrowserContext, type Locator, type Page, type Request } from '../fixtures';
import { waitForCoordinator } from '../support/live_form';
import { emulateVisibility, setHidden, streamConnected } from '../support/tabs';

/**
 * Signing in and out while the browser has other tabs open. The /members
 * panel's users have accounts (test/e2e/server/members.go); every other
 * panel is signed in as one user.
 */

const PASSWORD = 'test-only-password';
const WRITE_URL = '/members/note/write';

async function signIn(page: Page, who: 'ada' | 'bob', landing = /\/members\/note$/) {
  if (!page.url().includes('/members/login')) await page.goto('/members/login');
  await page.locator('input[name="Email"]').fill(`${who}@example.com`);
  await page.locator('input[name="Password"]').fill(PASSWORD);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page).toHaveURL(landing);
}

async function signOut(page: Page) {
  await page.locator('.ir-menu-button').first().click();
  await page.getByRole('menuitem', { name: 'Log out' }).click();
  await expect(page).toHaveURL(/\/members\/login$/);
}

/** Ends the browser's session as its age does: the cookie goes. */
async function endSession(context: BrowserContext) {
  const session = (await context.cookies()).filter(cookie => cookie.name.endsWith('session'));
  expect(session).toHaveLength(1);
  await context.clearCookies({ name: session[0].name });
}

/** Opens the page a note is written on, in a tab that then goes behind another. */
async function writeInTheBackground(page: Page, title: string) {
  await emulateVisibility(page);
  await page.goto(WRITE_URL);
  await waitForCoordinator(page, '#content form');
  await streamConnected(page);
  const form = page.locator('#content form');
  await form.locator('input[name="Title"]').fill(title);
  await setHidden(page, true);
  return form;
}

/** Saves the form and returns the status of the answer. */
async function save(page: Page, form: Locator) {
  const saved = page.waitForResponse(r => r.url().includes('/form/action') && r.request().method() === 'POST');
  await form.locator('button[type="submit"]').click();
  return (await saved).status();
}

const noteTitled = (page: Page, title: string) => page.locator('tbody tr', { hasText: title });

test.describe('Sessions', () => {
  // The browser's CSRF token and the forms' drafts were replaced at every
  // sign-in, so each form left open was refused as out of date, and what was
  // typed in it was gone.
  test('forms left open in other tabs save once their user has signed in again', async ({ page, context }) => {
    await signIn(page, 'ada');
    const form = await writeInTheBackground(page, 'Minutes');

    const second = await context.newPage();
    await emulateVisibility(second);
    await second.goto(WRITE_URL);
    await streamConnected(second);
    await second.getByRole('button', { name: 'Quick note' }).click();
    const modal = second.locator('#global-modal form');
    await modal.locator('input[name="Title"]').fill('Groceries');
    await setHidden(second, true);

    const third = await context.newPage();
    await third.goto('/members/note');
    await signOut(third);
    await signIn(third, 'ada');

    await setHidden(page, false);
    await expect(form.locator('input[name="Title"]')).toHaveValue('Minutes');
    expect(await save(page, form)).toBe(200);
    await setHidden(second, false);
    await expect(modal.locator('input[name="Title"]')).toHaveValue('Groceries');
    expect(await save(second, modal)).toBe(200);
    await expect(noteTitled(third, 'Minutes')).toHaveCount(1);
    await expect(noteTitled(third, 'Groceries')).toHaveCount(1);
  });

  // Side by side with the window they signed out in, a form asked for a refresh
  // by itself, was refused, and told them to reload the page. It also took the
  // guest's token, so the first save after signing in again was refused.
  test('a form in the next window waits for its user to sign in again', async ({ page, context }) => {
    await signIn(page, 'ada');
    await page.goto(WRITE_URL);
    await waitForCoordinator(page, '#content form');
    await streamConnected(page);
    const form = page.locator('#content form');
    await form.locator('input[name="Title"]').fill('Minutes');

    const other = await context.newPage();
    await other.goto('/members/note');
    const refresh = page.waitForResponse(response => response.url().includes('/form?feid='));
    await signOut(other);
    expect((await refresh).status()).toBe(403);
    await signIn(other, 'ada');

    await expect(form.locator('input[name="Title"]')).toHaveValue('Minutes');
    await expect(page.locator('.ir-toast-item')).toHaveCount(0);
    expect(await save(page, form)).toBe(200);
    await expect(noteTitled(other, 'Minutes')).toHaveCount(1);
  });

  test('a save after signing out in the next window asks to sign in', async ({ page, context }) => {
    await signIn(page, 'ada');
    await page.goto(WRITE_URL);
    await waitForCoordinator(page, '#content form');
    await page.locator('#content input[name="Title"]').fill('Late');
    const other = await context.newPage();
    await other.goto('/members/note');
    await signOut(other);

    await page.locator('#content form button[type="submit"]').click();
    await expect(page).toHaveURL(/\/members\/login\?return=/);
  });

  // A page made for one user must never act for the next.
  test('a form left open by one user is refused once another has signed in', async ({ page, context }) => {
    await signIn(page, 'ada');
    const form = await writeInTheBackground(page, 'Private');

    const other = await context.newPage();
    await other.goto('/members/note');
    await signOut(other);
    await signIn(other, 'bob');

    expect(await save(page, form)).toBe(403);
    // The refusal told the page the token in use now; the form is still ada's.
    expect(await save(page, form)).not.toBe(200);
    await other.reload();
    await expect(noteTitled(other, 'Welcome')).toHaveCount(1);
    await expect(noteTitled(other, 'Private')).toHaveCount(0);
  });

  // The stream of a tab left open went on under the browser's old ID, and
  // brought the toasts sent to whoever had signed out.
  test('signing out in one tab ends the notifications in the others', async ({ page, context }) => {
    const send = (title: string) => context.request.post(`/e2e/notify?user=ada&title=${title}`);
    const toast = (title: string) => page.locator('.ir-toast-item', { hasText: title });
    await signIn(page, 'ada');
    await page.goto(WRITE_URL);
    await streamConnected(page);
    await send('Payslip');
    await expect(toast('Payslip')).toBeVisible();

    const other = await context.newPage();
    await other.goto('/members/note');
    const reopened = page.waitForRequest(request => request.url().endsWith('/ir/sse'));
    await signOut(other);
    await reopened;
    await send('Dismissal');
    // Another toast, sent after it to whoever has this browser now, arrives.
    await expect.poll(async () => {
      await context.request.post('/e2e/notify?title=Anyone');
      return toast('Anyone').count();
    }).toBeGreaterThan(0);
    await expect(toast('Dismissal')).toHaveCount(0);
  });

  test('the login page says that a session ended, and not after signing out', async ({ page, context }) => {
    const ended = page.getByText('Your session ended. Log in to carry on.');
    await page.goto('/members/login');
    await expect(page.getByRole('button', { name: 'Log in' })).toBeVisible();
    await expect(ended).toHaveCount(0);

    await signIn(page, 'ada');
    await page.goto(WRITE_URL);
    await page.locator('#content input[name="Title"]').fill('Late');
    await endSession(context);
    await page.locator('#content form button[type="submit"]').click();
    await expect(page).toHaveURL(/\/members\/login\?return=/);
    await expect(ended).toBeVisible();
    // Back to the page the save was made from.
    await signIn(page, 'ada', /\/members\/note\/write$/);

    await signOut(page);
    await expect(ended).toHaveCount(0);
  });

  // Every poll of a table renewed the session, so a page nobody was at stayed
  // signed in.
  test('a page says which requests it makes by itself', async ({ page }) => {
    const byItself = (request: Request) => request.headers()['x-iridium-background'];
    await signIn(page, 'ada');
    const poll = await page.waitForRequest(request => byItself(request) === 'true', { timeout: 15_000 });
    expect(new URL(poll.url()).pathname).toMatch(/^\/members\/note/);

    await page.goto(WRITE_URL);
    await page.locator('#content input[name="Title"]').fill('Mine');
    const saving = page.waitForRequest(request => request.url().includes('/form/action'));
    await page.locator('#content form button[type="submit"]').click();
    expect(byItself(await saving)).toBeUndefined();
  });
});
