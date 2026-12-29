import { test, expect, type Page, type Request } from '../fixtures';

/**
 * Sessions, on the /members panel, whose users have accounts
 * (test/e2e/server/members.go). Every other panel is signed in as one user.
 */

const PASSWORD = 'test-only-password';
const WRITE_URL = '/members/note/write';

async function signIn(page: Page, who: 'ada' | 'bob') {
  await page.goto('/members/login');
  await page.locator('input[name="Email"]').fill(`${who}@example.com`);
  await page.locator('input[name="Password"]').fill(PASSWORD);
  await page.getByRole('button', { name: 'Log in' }).click();
  await expect(page).toHaveURL(/\/members\/note$/);
}

test.describe('Sessions', () => {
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
