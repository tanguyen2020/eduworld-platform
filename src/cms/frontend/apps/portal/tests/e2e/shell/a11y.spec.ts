// @F051 T029 — axe (WCAG 2.0/2.1 A + AA, serious/critical fail — support/a11y.ts) on the full portal shell of the
// REAL stack (OQ F051-9) at the 3 breakpoints (F051-AC-18, TC-UI-006), light and dark, plus the drawer open below
// 1280 px; keyboard: the skip link is the first tab stop and moves the focus to the main region, the landmarks of the
// shell are named. The account is `qlcm.truong.a` on the workspace home (tenant switcher in the shell). Needs
// EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test } from '@playwright/test';
import { axeViolations, describeFindings } from '../support/a11y';
import { applyAppearance } from '../support/appearance';
import { e2eReady } from '../support/auth';
import { enterTenant, openSession, type Session } from '../support/session';

const NAV = 'Menu điều hướng';
const BREAKPOINTS = [
  { name: 'desktop', width: 1440, height: 900 },
  { name: 'tablet', width: 1024, height: 768 },
  { name: 'phone', width: 390, height: 844 },
] as const;

test.describe('@F051 shell accessibility at 3 breakpoints (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let s: Session;
  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, 'qlcm.truong.a');
    await enterTenant(s.page, /TH Demo A/);
    await expect(s.page.getByRole('navigation', { name: NAV }).first()).toBeVisible({ timeout: 60_000 });
    await s.page.getByRole('status', { name: 'Đang tải' }).first().waitFor({ state: 'detached', timeout: 30_000 }).catch(() => undefined);
  });
  test.afterAll(async () => {
    if (!s) return;
    await s.page.setViewportSize({ width: 1440, height: 900 }).catch(() => undefined);
    await applyAppearance(s.page, 'light').catch(() => undefined);
    await s.close();
  });

  test('keyboard: skip link first, focus to main; named landmarks', async () => {
    const { page } = s;
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.reload(); // a fresh document: the sequential focus starts at the top of the page
    await expect(page.getByRole('navigation', { name: NAV }).first()).toBeVisible({ timeout: 60_000 });
    await page.keyboard.press('Tab');
    const skip = page.getByRole('link', { name: 'Bỏ qua đến nội dung chính' });
    await expect(skip).toBeFocused();
    await page.keyboard.press('Enter');
    await expect.poll(() => page.evaluate(() => document.activeElement?.id)).toBe('ew-main');
    await expect(page.getByRole('banner')).toHaveCount(1);
    await expect(page.getByRole('main')).toHaveCount(1);
    await expect(page.getByRole('navigation', { name: NAV })).toHaveCount(1);
    await expect(page.getByRole('navigation', { name: 'Đường dẫn trang' })).toHaveCount(1);
  });

  for (const bp of BREAKPOINTS) {
    for (const theme of ['light', 'dark'] as const) {
      test(`axe ${bp.name} ${theme}: 0 serious/critical`, async () => {
        const { page } = s;
        await page.setViewportSize({ width: bp.width, height: bp.height });
        await applyAppearance(page, theme);
        const found = await axeViolations(page);
        expect(found, describeFindings(found)).toEqual([]);
        if (bp.name !== 'desktop') {
          await page.getByRole('button', { name: 'Mở menu' }).click();
          const drawer = page.locator('.ant-drawer-open');
          await expect(drawer.getByRole('navigation', { name: NAV })).toBeVisible();
          const inDrawer = await axeViolations(page);
          expect(inDrawer, `drawer open: ${describeFindings(inDrawer)}`).toEqual([]);
          await page.keyboard.press('Escape');
          await expect(drawer).toHaveCount(0);
        }
      });
    }
  }
});
