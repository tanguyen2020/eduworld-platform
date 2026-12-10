// @F051 T028 — language, theme, density and breakpoints of the portal shell on the REAL stack (OQ F051-9), as
// `qlcm.truong.a` (two tenants: the tenant switcher is part of the shell):
//   AC-16 the VI/EN button of the topbar switches every shell string (and <html lang>) without reloading the page;
//   AC-17 light/dark from the topbar and compact from the user menu apply without a reload, colours come from the
//         admin tokens (the page background changes with the theme);
//   AC-19 ≥ 1280 px fixed sidebar; < 1280 px the sidebar is a drawer behind ☰; < 768 px the tenant switcher moves into
//         the drawer, touch targets of the ☰ button and the drawer menu are ≥ 44 px;
//   @visual full-page shell at the 3 breakpoints, light and dark (6 baselines under __screenshots__/<platform>/
//         f051-shell-*), the content region masked (its data belongs to the workspace home, not to the shell).
// The "no reload" check is a marker set on window that a reload would drop. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD;
// skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Page } from '@playwright/test';
import { applyAppearance } from '../support/appearance';
import { e2eReady } from '../support/auth';
import { enterTenant, openSession, type Session } from '../support/session';

const NAV_VI = 'Menu điều hướng';
const BREAKPOINTS = [
  { name: 'desktop', width: 1440, height: 900 },
  { name: 'tablet', width: 1024, height: 768 },
  { name: 'phone', width: 390, height: 844 },
] as const;

const markPage = (page: Page) => page.evaluate(() => ((window as unknown as { __ewNoReload?: boolean }).__ewNoReload = true));
const notReloaded = (page: Page) => page.evaluate(() => (window as unknown as { __ewNoReload?: boolean }).__ewNoReload === true);
const background = (page: Page) => page.evaluate(() => getComputedStyle(document.querySelector('.ant-layout') ?? document.body).backgroundColor);
const content = (page: Page) => page.getByTestId('portal-content');

test.describe('@F051 shell language, theme, density and breakpoints (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let s: Session;
  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, 'qlcm.truong.a');
    await enterTenant(s.page, /TH Demo A/);
    await expect(s.page.getByRole('navigation', { name: NAV_VI }).first()).toBeVisible({ timeout: 60_000 });
  });
  test.afterAll(async () => {
    if (!s) return;
    await s.page.setViewportSize({ width: 1440, height: 900 }).catch(() => undefined);
    await applyAppearance(s.page, 'light').catch(() => undefined);
    await s.close();
  });

  test('AC-16/17: VI/EN, dark/light and compact apply without reloading the page', async () => {
    const { page } = s;
    await page.setViewportSize({ width: 1440, height: 900 });
    await markPage(page);
    expect(await page.evaluate(() => document.documentElement.lang)).toMatch(/^vi/);

    await page.getByRole('button', { name: /^Ngôn ngữ VI/ }).click();
    await expect(page.getByRole('navigation', { name: 'Navigation menu' }).first()).toBeVisible({ timeout: 10_000 });
    await expect(page.getByRole('button', { name: 'Switch to dark theme' })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.lang)).toMatch(/^en/);
    await page.getByRole('button', { name: /^Language EN/ }).click();
    await expect(page.getByRole('navigation', { name: NAV_VI }).first()).toBeVisible({ timeout: 10_000 });
    expect(await page.evaluate(() => document.documentElement.lang)).toMatch(/^vi/);

    const light = await background(page);
    const searchHeight = async () => (await page.getByRole('button', { name: /Tìm nhanh/ }).boundingBox())!.height;
    const normal = await searchHeight();
    await applyAppearance(page, 'dark');
    await expect.poll(() => background(page)).not.toBe(light);
    await applyAppearance(page, 'compact');
    await expect.poll(() => background(page)).toBe(light);
    await expect.poll(searchHeight, { message: 'compact density: smaller controls' }).toBeLessThan(normal);
    await applyAppearance(page, 'light');
    expect(await notReloaded(page), 'no reload while switching language, theme and density').toBe(true);
  });

  test('AC-19: fixed sidebar ≥ 1280 px, drawer below, tenant switcher in the drawer below 768 px, 44 px targets', async () => {
    const { page } = s;
    const openMenu = page.getByRole('button', { name: 'Mở menu' });
    const sider = page.getByRole('complementary');

    await page.setViewportSize({ width: 1440, height: 900 });
    await expect(sider).toBeVisible();
    await expect(openMenu).toHaveCount(0);

    await page.setViewportSize({ width: 1024, height: 768 });
    await expect(openMenu).toBeVisible();
    await expect(sider).toHaveCount(0);
    await expect(page.getByRole('banner').getByRole('combobox', { name: 'Đơn vị làm việc' })).toBeVisible();
    await openMenu.click();
    const drawer = page.locator('.ant-drawer-open');
    await expect(drawer.getByRole('navigation', { name: NAV_VI })).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(drawer).toHaveCount(0);

    await page.setViewportSize({ width: 390, height: 844 });
    await expect(page.getByRole('banner').getByRole('combobox', { name: 'Đơn vị làm việc' })).toHaveCount(0);
    const menuBox = await openMenu.boundingBox();
    expect(menuBox!.height, '☰ touch target').toBeGreaterThanOrEqual(44);
    expect(menuBox!.width, '☰ touch target').toBeGreaterThanOrEqual(44);
    await openMenu.click();
    await expect(drawer.getByRole('combobox', { name: 'Đơn vị làm việc' })).toBeVisible();
    const items = drawer.getByRole('navigation', { name: NAV_VI }).getByRole('menuitem');
    await expect(items.first()).toBeVisible();
    const heights = await items.evaluateAll((els) => els.filter((e) => (e as HTMLElement).offsetParent !== null).map((e) => e.getBoundingClientRect().height));
    expect(heights.length).toBeGreaterThan(0);
    expect(Math.min(...heights), 'drawer menu touch targets').toBeGreaterThanOrEqual(44);
    await page.keyboard.press('Escape');
    await expect(drawer).toHaveCount(0);
    await page.setViewportSize({ width: 1440, height: 900 });
  });

  for (const bp of BREAKPOINTS) {
    for (const theme of ['light', 'dark'] as const) {
      test(`@visual shell ${bp.name} ${theme}`, async () => {
        const { page } = s;
        await page.setViewportSize({ width: bp.width, height: bp.height });
        await applyAppearance(page, theme);
        await expect(content(page)).toBeVisible();
        await page.getByRole('status', { name: 'Đang tải' }).first().waitFor({ state: 'detached', timeout: 30_000 }).catch(() => undefined);
        await expect(page).toHaveScreenshot(`f051-shell-${bp.name}--${theme}.png`, { mask: [content(page)], fullPage: false });
      });
    }
  }
});
