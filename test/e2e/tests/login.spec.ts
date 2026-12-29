import { test, expect } from '../fixtures';

/**
 * The example login page (core/page/example), which apps serve or copy. The
 * E2E server refuses every password.
 */
test.describe('The login page', () => {
  // Its view left out the standalone shell, so the reload after a refusal
  // found no #content to replace: a console warning at every wrong password,
  // and the password stayed in its box. With the shell alone, the reload
  // brought back an empty form, the email gone too.
  test('a refused sign-in keeps the email, clears the password and puts the cursor in it', async ({ page }) => {
    const problems: string[] = [];
    page.on('console', message => {
      if (['warning', 'error'].includes(message.type())) problems.push(message.text());
    });
    await page.goto('/test/login');
    const email = page.locator('input[name="Email"]');
    const password = page.locator('input[name="Password"]');
    const refusals = page.locator('.ir-toast-item', { hasText: 'Login failed' });

    await email.fill('ada@example.com');
    await password.fill('wrong');
    await password.press('Enter');
    await expect(refusals).toHaveCount(1);
    await expect(password).toHaveValue('');
    await expect(password).toBeFocused();
    await expect(email).toHaveValue('ada@example.com');

    // The button takes the focus when it is clicked.
    await password.fill('wrong again');
    await page.getByRole('button', { name: 'Log in' }).click();
    await expect(refusals).toHaveCount(2);
    await expect(password).toHaveValue('');
    await expect(password).toBeFocused();
    await expect(email).toHaveValue('ada@example.com');
    expect(problems).toEqual([]);
  });

  // #content has a padding of its own, which put a border around the page's
  // background and made it taller than its window.
  test('the login page fills the width of its window', async ({ page }) => {
    await page.goto('/test/login');
    const container = (await page.locator('[data-login-container]').boundingBox())!;
    expect(container.x).toBe(0);
    expect(container.width).toBe(await page.evaluate(() => document.documentElement.clientWidth));
  });
});

test.describe('The login page without scripts', () => {
  test.use({ javaScriptEnabled: false });

  // Its button did nothing, and nothing said why.
  test('says that it needs them', async ({ page }) => {
    await page.goto('/test/login');
    const line = page.locator('noscript [data-login-subtitle]');
    await expect(line).toBeVisible();
    await expect(line).toHaveText('This page needs JavaScript. Turn it on in your browser to log in.');
  });
});
