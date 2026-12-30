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
// A form with an upload, above a table.
const DESK_URL = '/members/note/desk';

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

/** The message on a page that stays when its user has to sign in again. */
const signInMessage = (page: Page) => page.locator('.ir-toast-item', { hasText: 'You are no longer logged in' });

/** Follows the message's link and signs in, on the tab it opens. */
async function signInFromTheMessage(page: Page, landing: RegExp, who: 'ada' | 'bob' = 'ada') {
  await expect(signInMessage(page)).toContainText('Log in again in a new tab, then save here.');
  // It slides in, and a click on its link while it does can land beside it.
  await signInMessage(page).evaluate(toast => Promise.all(toast.getAnimations({ subtree: true }).map(slide => slide.finished)));
  const opened = page.context().waitForEvent('page');
  await signInMessage(page).getByRole('link', { name: 'Log in' }).click();
  const tab = await opened;
  await tab.waitForURL(/\/members\/login\?return=/);
  await signIn(tab, who, landing);
  return tab;
}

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

  // Each of these took the page to sign in, and what was typed was gone.
  test('a save after signing out in the next window waits for its user', async ({ page, context }) => {
    await signIn(page, 'ada');
    await page.goto(WRITE_URL);
    await waitForCoordinator(page, '#content form');
    const form = page.locator('#content form');
    await form.locator('input[name="Title"]').fill('Late');
    const other = await context.newPage();
    await other.goto('/members/note');
    await signOut(other);

    await save(page, form);
    await expect(signInMessage(page)).toBeVisible();
    await signIn(other, 'ada');
    expect(await save(page, form)).toBe(200);
    await expect(signInMessage(page)).toHaveCount(0);
    await expect(noteTitled(other, 'Late')).toHaveCount(1);
  });

  test('a live field and a save after the session has ended wait for its user', async ({ page, context }) => {
    await signIn(page, 'ada');
    await page.goto(WRITE_URL);
    await waitForCoordinator(page, '#content form');
    const form = page.locator('#content form');
    await form.locator('input[name="Title"]').fill('Plans');
    await endSession(context);
    await form.locator('input[name="Topic"]').fill('Budget');
    await expect(signInMessage(page)).toBeVisible();
    await signInMessage(page).getByRole('button').click();
    await expect(signInMessage(page)).toHaveCount(0);
    await save(page, form);

    const tab = await signInFromTheMessage(page, /\/members\/note\/write$/);
    await expect(form.locator('input[name="Topic"]')).toHaveValue('Budget');
    expect(await save(page, form)).toBe(200);
    await tab.goto('/members/note');
    await expect(noteTitled(tab, 'Plans')).toContainText('Budget');
  });

  // The table took its page to sign in by itself, a second after the session
  // ended.
  test('a modal over a polled table waits for its user to sign in again', async ({ page, context }) => {
    await signIn(page, 'ada');
    await page.getByRole('button', { name: 'Quick note' }).click();
    const modal = page.locator('#global-modal form');
    await modal.locator('input[name="Title"]').fill('Groceries');
    await waitForCoordinator(page, '#global-modal form');
    await endSession(context);

    await signInFromTheMessage(page, /\/members\/note$/);
    await expect(signInMessage(page)).toHaveCount(0);
    await expect(modal.locator('input[name="Title"]')).toHaveValue('Groceries');
    expect(await save(page, modal)).toBe(200);
    await expect(noteTitled(page, 'Groceries')).toHaveCount(1);
  });

  // The answer that asks to sign in is no error to htmx, so the table took it
  // for what it had asked for: it said it was sorted, kept a value nothing had
  // stored, and dropped the selection of a bulk action that never ran.
  test('a table whose user has to sign in again goes back to what it shows', async ({ page, context }) => {
    await signIn(page, 'ada');
    await page.goto(DESK_URL);
    await waitForCoordinator(page, '#content form');
    await page.locator('#content form input[name="Title"]').fill('Half a note');
    const table = page.locator('[data-table-root]');
    const topic = table.locator('tbody .ir-select-trigger');
    const sort = table.getByRole('columnheader', { name: 'Title' }).getByRole('button', { name: 'Title' });
    const sorted = table.getByText('Sorted by Title');
    const selected = table.locator('[data-table-selection-bar]').getByRole('status');
    const answered = async (route: string, act: () => Promise<void>) => {
      const answer = page.waitForResponse(response => response.url().includes(route));
      await act();
      return (await answer).headers()['x-iridium-sign-in'];
    };
    const chooseEvents = async () => {
      await topic.click();
      await page.locator('[role="option"]', { hasText: 'Events' }).filter({ visible: true }).click();
    };
    const archive = () => table.getByRole('button', { name: 'Archive' }).click();
    const noTopic = await topic.innerText();
    await table.locator('tbody [data-table-select-row]').check();
    await expect(selected).toHaveText('1 selected');
    await endSession(context);

    expect(await answered('/bulk-actions/archive', archive)).toBe('true');
    await expect(signInMessage(page)).toBeVisible();
    expect(await answered('/table/data', () => sort.click())).toBe('true');
    expect(await answered('/inline/Topic/', chooseEvents)).toBe('true');
    await expect(topic).toHaveText(noTopic);
    await expect(sorted).toHaveCount(0);
    await expect(page).toHaveURL(DESK_URL);
    await expect(selected).toHaveText('1 selected');

    // The same clicks work once the user has signed in again.
    await signInFromTheMessage(page, /\/members\/note\/desk$/);
    expect(await answered('/inline/Topic/', chooseEvents)).toBeUndefined();
    await expect(topic).toHaveText(/Events/);
    expect(await answered('/table/data', () => sort.click())).toBeUndefined();
    await expect(sorted).toBeVisible();
    expect(await answered('/bulk-actions/archive', archive)).toBeUndefined();
    await expect(selected).toBeEmpty();
  });

  // The page took a guest's token from the refusal, so the save its message
  // asks for was refused as out of date.
  test('a form saves after a file was taken back without a session', async ({ page, context }) => {
    await signIn(page, 'ada');
    await page.goto(DESK_URL);
    await waitForCoordinator(page, '#content form');
    const form = page.locator('#content form');
    const file = form.locator('.filepond--item');
    await form.locator('input[name="Title"]').fill('Without its plan');
    await form.locator('input[type="file"]').setInputFiles({ name: 'plan.txt', mimeType: 'text/plain', buffer: Buffer.from('a plan') });
    await expect(file).toHaveAttribute('data-filepond-item-state', 'processing-complete', { timeout: 10_000 });
    await endSession(context);

    const refused = page.waitForResponse(response => response.url().includes('_method=DELETE'));
    await file.locator('.filepond--action-revert-item-processing').click();
    expect((await refused).status()).toBe(401);
    await expect(file).toHaveCount(0);
    await save(page, form);

    const tab = await signInFromTheMessage(page, /\/members\/note\/desk$/);
    expect(await save(page, form)).toBe(200);
    await tab.goto('/members/note');
    // Its row says no more than its title: no file.
    await expect(noteTitled(tab, 'Without its plan')).toHaveText('Without its plan');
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

  // It waits for its own user, not for whoever its message signs in.
  test('a page that waits for its user is refused once another has signed in', async ({ page, context }) => {
    await signIn(page, 'ada');
    await page.goto(WRITE_URL);
    await waitForCoordinator(page, '#content form');
    const form = page.locator('#content form');
    await form.locator('input[name="Title"]').fill('Private');
    await endSession(context);
    await save(page, form);

    const tab = await signInFromTheMessage(page, /\/members\/note\/write$/, 'bob');
    expect(await save(page, form)).toBe(403);
    expect(await save(page, form)).not.toBe(200);
    await tab.goto('/members/note');
    await expect(noteTitled(tab, 'Welcome')).toHaveCount(1);
    await expect(noteTitled(tab, 'Private')).toHaveCount(0);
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

    // With nothing typed on it, the page goes to sign in, and back.
    await signIn(page, 'ada');
    await endSession(context);
    await expect(page).toHaveURL(/\/members\/login\?return=/);
    await expect(ended).toBeVisible();
    await signIn(page, 'ada');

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
