// @F051 T016 — end of session and sign-out on the REAL stack (OQ F051-9):
//   AC-07 the access token can no longer be refreshed: the HttpOnly refresh cookie of the context is dropped (as when
//         the backend no longer holds the session) and the clock of the page is moved to the proactive refresh of the
//         access token (`refreshLeadMs` before its 300 s expiry — Playwright clock, no wait); the backend answers
//         the real `token:refresh` with 401/403 → dialog "Phiên làm việc đã hết", token and cache cleared, "Đăng nhập
//         lại" → /login → after signing in again the portal is back on the URL it was on;
//   AC-08 "Đăng xuất" calls portalLogout with X-EW-CSRF, the backend clears the refresh cookie, the tab's tenant is
//         removed from sessionStorage, the portal is on /login; Back and a reload do not reopen the signed-in screen.
// Accounts: AC-07 uses `ad.truong.a` from its saved state (the only password sign-in is the one after the dialog; set
// EW_E2E_LOGIN_GAP_MIN to keep a quarter of an hour since its last one), AC-08 `ad.donvi` (signed out for good: no
// other suite uses it). Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No token, cookie value or
// password is printed or written (AGENTS R4).
import { expect, test } from '@playwright/test';
import { e2eReady, statePath, submitLogin } from '../support/auth';
import { spaGoto } from '../support/nav';
import { openSession } from '../support/session';

const NAV = 'Menu điều hướng';
const REFRESH_API = /\/api\/v1\/auth\/portal\/token:refresh$/;
const LOGOUT_API = /\/api\/v1\/auth\/portal\/logout$/;
const USER_MENU = /^Tài khoản/;

test.describe('@F051 session end and sign-out (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  test('AC-07: refresh refused by the backend → "Phiên làm việc đã hết" → sign in again → same URL', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    const s = await openSession(browser, 'ad.truong.a', async (c) => {
      await c.clock.install();
    });
    const { page, context } = s;
    try {
      await expect(page.getByRole('navigation', { name: NAV }).first()).toBeVisible({ timeout: 60_000 });
      const target = '/school-lms/schools';
      await spaGoto(page, target);
      await expect(page.locator('main table').first()).toBeVisible({ timeout: 60_000 });
      await page.mouse.click(5, 5); // an interaction: the idle guard counts the user as active

      // the backend no longer holds the session: the refresh cookie is gone (the CSRF cookie stays)
      await context.clearCookies({ name: /ew_portal_rt/ });
      const refused = page.waitForResponse((r) => REFRESH_API.test(r.url()), { timeout: 60_000 });
      await page.clock.fastForward('04:50'); // past the proactive refresh of the 300 s access token
      const res = await refused;
      expect([401, 403], 'token:refresh refused by the backend').toContain(res.status());
      const code = ((await res.json().catch(() => ({}))) as { code?: string }).code;
      expect(['REFRESH_TOKEN_INVALID', 'CSRF_TOKEN_INVALID']).toContain(code);

      const dialog = page.getByRole('dialog').filter({ hasText: 'Phiên làm việc đã hết' });
      await expect(dialog).toBeVisible({ timeout: 30_000 });
      await expect(dialog).toContainText('Phiên làm việc đã hết, vui lòng đăng nhập lại.');
      // the cache is gone with the token: the school list is no longer on screen behind the dialog
      await expect(page.locator('main table')).toHaveCount(0);
      await dialog.getByRole('button', { name: 'Đăng nhập lại' }).click();
      await page.waitForURL((u) => u.pathname.startsWith('/login'), { timeout: 30_000 });
      expect(new URL(page.url()).searchParams.get('returnUrl') ?? '', 'returnUrl kept').toContain(target);

      await submitLogin(page, 'ad.truong.a');
      await page.waitForURL((u) => u.pathname === target, { timeout: 60_000 });
      await expect(page.getByRole('navigation', { name: NAV }).first()).toBeVisible({ timeout: 60_000 });
    } finally {
      await s.close();
    }
  });

  test('AC-08: sign-out calls portalLogout with X-EW-CSRF, clears the browser state, Back/reload stay signed out', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    const s = await openSession(browser, 'ad.donvi');
    const { page, context } = s;
    try {
      await expect(page.getByRole('navigation', { name: NAV }).first()).toBeVisible({ timeout: 60_000 });
      await spaGoto(page, '/school-lms/schools');
      await expect(page.locator('main table').first()).toBeVisible({ timeout: 60_000 });
      expect(await page.evaluate(() => window.sessionStorage.getItem('ew.portal.sessionTenantId')), 'tenant of the tab').toBeTruthy();

      const logout = page.waitForRequest((r) => LOGOUT_API.test(r.url()) && r.method() === 'POST', { timeout: 30_000 });
      await page.getByRole('button', { name: USER_MENU }).click();
      await page.locator('.ant-popover:not(.ant-popover-hidden)').getByRole('button', { name: 'Đăng xuất' }).or(page.getByRole('menuitem', { name: 'Đăng xuất' })).first().click();
      const req = await logout;
      expect(req.headers()['x-ew-csrf'], 'X-EW-CSRF sent').toBeTruthy();
      expect(req.headers()['authorization'], 'portalLogout carries no bearer (cookie session)').toBeUndefined();
      const res = await req.response();
      expect(res!.status(), 'portalLogout').toBeLessThan(300);

      await page.waitForURL((u) => u.pathname.startsWith('/login'), { timeout: 30_000 });
      await expect(page.getByRole('navigation', { name: NAV })).toHaveCount(0);
      expect((await context.cookies()).filter((c) => /ew_portal_rt/.test(c.name)).length, 'refresh cookie cleared by the backend').toBe(0);
      const left = await page.evaluate(() => ({
        tenant: window.sessionStorage.getItem('ew.portal.sessionTenantId'),
        filter: window.sessionStorage.getItem('ew.portal.tenantFilter'),
      }));
      expect(left, 'tab state cleared').toEqual({ tenant: null, filter: null });

      // Back does not reopen the signed-in screen, nor does a reload
      await page.goBack().catch(() => undefined);
      await page.waitForURL((u) => u.pathname.startsWith('/login'), { timeout: 30_000 });
      await expect(page.locator('main table')).toHaveCount(0);
      await page.reload();
      await page.waitForURL((u) => u.pathname.startsWith('/login'), { timeout: 30_000 });
      await expect(page.getByLabel('Username or email', { exact: true })).toBeVisible({ timeout: 30_000 });
      await expect(page.getByRole('navigation', { name: NAV })).toHaveCount(0);
    } finally {
      // the state of a signed-out account is of no use to a later suite
      await context.close();
      await import('node:fs').then((fs) => fs.rmSync(statePath('ad.donvi'), { force: true }));
    }
  });
});
