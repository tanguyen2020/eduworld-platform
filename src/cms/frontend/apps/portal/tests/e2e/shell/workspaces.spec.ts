// @F051 T027 — workspaces and menus by permission on the REAL stack (OQ F051-9):
//   AC-09/AC-10 `qlcm.truong.a` (academic_manager): the workspace switcher and sidebar come from getMyPermissions and
//               only the `school-lms` and `content-studio` workspace modules are ever loaded (dev server: the entry
//               `src/workspaces/<ws>/index.tsx`; a build: `assets/workspace-<ws>-<hash>.js`);
//   AC-11       `/game-ops` opened directly → the portal 403 page, no game-ops module loaded and no API call of the
//               screen;
//   AC-09       `ad.truong.a` (school_admin): no `game.*`/`platform.*` permission in getMyPermissions and no Game Ops,
//               Live Ops or Platform entry in the menu or the workspace switcher (AGENTS R20).
// Each account signs in once (storage state, support/session.ts). Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped
// otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Page } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { openOptions, spaGoto } from '../support/nav';
import { recordNetwork } from '../support/network';
import { enterTenant, openSession } from '../support/session';

const NAV = 'Menu điều hướng';
/** Workspace entry module of the dev server or chunk of a build. */
const workspaceModule = (path: string) => /\/src\/workspaces\/([a-z-]+)\/index\.tsx$/.exec(path)?.[1] ?? /\/assets\/workspace-([a-z-]+)-[^/]*\.js$/.exec(path)?.[1];
const PLATFORM_PATHS = /^\/(game-ops|live-ops|platform-admin)(\/|$)/;

interface Permissions {
  workspaces: string[];
  permissions: string[];
}

async function switcherOptions(page: Page): Promise<string[]> {
  await page.getByRole('combobox', { name: 'Khu vực làm việc', exact: true }).click({ force: true });
  const options = openOptions(page);
  await expect(options.first()).toBeVisible();
  const labels = (await options.allTextContents()).map((s) => s.trim());
  await page.keyboard.press('Escape');
  return labels;
}

const sidebarPaths = async (page: Page) =>
  (await page.getByRole('navigation', { name: NAV }).first().locator('a[href]').evaluateAll((as) => as.map((a) => a.getAttribute('href') ?? ''))).filter(Boolean);

test.describe('@F051 workspaces and menus by permission (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  test('AC-09/10/11: qlcm.truong.a loads only school-lms and content-studio; /game-ops → 403 without API call', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    let net: ReturnType<typeof recordNetwork> | undefined;
    let perms: Permissions | undefined;
    const s = await openSession(browser, 'qlcm.truong.a', (c) => {
      net = recordNetwork(c);
      c.on('response', async (r) => {
        if (/\/api\/v1\/me\/permissions(\?|$)/.test(r.url()) && r.status() === 200) perms = (await r.json().catch(() => undefined)) as Permissions | undefined;
      });
    });
    try {
      const { page } = s;
      await enterTenant(page, /TH Demo A/);
      await expect.poll(() => perms?.workspaces, { timeout: 30_000 }).toBeTruthy();
      expect([...perms!.workspaces].sort(), 'workspaces[] of getMyPermissions').toEqual(['content_studio', 'school_lms']);
      expect((await switcherOptions(page)).length, 'workspace switcher = workspaces[]').toBe(2);
      // open both workspaces the account has
      await spaGoto(page, '/content-studio');
      await expect(page.getByRole('navigation', { name: NAV }).first().locator('a[href^="/content-studio/"]').first()).toBeAttached({ timeout: 30_000 });
      await spaGoto(page, '/school-lms');
      await expect(page.getByRole('navigation', { name: NAV }).first().locator('a[href^="/school-lms/"]').first()).toBeAttached({ timeout: 30_000 });
      expect((await sidebarPaths(page)).filter((p) => PLATFORM_PATHS.test(p)), 'no platform menu').toEqual([]);

      const before = net!.all().length;
      await spaGoto(page, '/game-ops');
      await expect(page.getByText('Không có quyền truy cập', { exact: true })).toBeVisible({ timeout: 30_000 });
      await expect(page.getByText('Tài khoản của bạn không có quyền mở trang này.')).toBeVisible();
      // give a wrongly mounted screen the time to fire its first request: wait for the network to settle
      await page.waitForLoadState('networkidle', { timeout: 10_000 }).catch(() => undefined);
      const after = net!.all().slice(before);
      expect(after.filter((r) => /\/game-admin\/|\/__internal\//.test(r.path)).map((r) => r.path), 'no API call of the game-ops screen').toEqual([]);

      const loaded = [...new Set(net!.all().map((r) => workspaceModule(r.path)).filter((x): x is string => !!x))].sort();
      expect(loaded, 'workspace modules loaded (AC-10)').toEqual(['content-studio', 'school-lms']);
    } finally {
      await s.close();
    }
  });

  test('AC-09: ad.truong.a has no game.* / platform.* permission and no platform workspace or menu', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    let net: ReturnType<typeof recordNetwork> | undefined;
    let perms: Permissions | undefined;
    const s = await openSession(browser, 'ad.truong.a', (c) => {
      net = recordNetwork(c);
      c.on('response', async (r) => {
        if (/\/api\/v1\/me\/permissions(\?|$)/.test(r.url()) && r.status() === 200) perms = (await r.json().catch(() => undefined)) as Permissions | undefined;
      });
    });
    try {
      const { page } = s;
      await expect(page.getByRole('navigation', { name: NAV }).first()).toBeVisible({ timeout: 60_000 });
      await expect.poll(() => perms?.permissions, { timeout: 30_000 }).toBeTruthy();
      expect(perms!.permissions.filter((p) => /^(game|platform)\./.test(p)), 'game.* / platform.* permissions').toEqual([]);
      expect(perms!.workspaces.filter((w) => /^(game_ops|live_ops|platform_admin)$/.test(w))).toEqual([]);
      const labels = await switcherOptions(page).catch(() => [] as string[]);
      expect(labels.filter((l) => /Game|Live|Platform|Vận hành game|Nền tảng/i.test(l)), 'workspace switcher').toEqual([]);
      for (const ws of ['/school-lms', '/content-studio']) {
        if (!perms!.workspaces.includes(ws.slice(1).replace('-', '_'))) continue;
        await spaGoto(page, ws);
        await page.waitForLoadState('networkidle', { timeout: 10_000 }).catch(() => undefined);
        expect((await sidebarPaths(page)).filter((p) => PLATFORM_PATHS.test(p)), `no platform menu in ${ws}`).toEqual([]);
      }
      const loaded = [...new Set(net!.all().map((r) => workspaceModule(r.path)).filter((x): x is string => !!x))];
      expect(loaded.filter((w) => /^(game-ops|live-ops|platform-admin)$/.test(w)), 'platform workspace modules loaded').toEqual([]);
    } finally {
      await s.close();
    }
  });
});
