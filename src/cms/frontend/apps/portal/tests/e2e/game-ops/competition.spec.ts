// @F108 T018 — menu "Thi đấu" of workspace A on the REAL stack (OQ F051-9), F108-AC-09 (TC-CMS-WS-01, TC-CMS-AUTHZ-05):
//   `ad.truong.a` (school_admin of th-demo-a) has no Game Ops workspace; `/game-ops/competition` opened directly → the portal
//     403 page, the game-ops chunk is never loaded and no `/game-admin/*` call leaves the browser; the server refuses the
//     same read with 403 PERMISSION_DENIED (the portal gate is not the security layer, AGENTS R20);
//   `sa.admin` sees "Thi đấu" and the 5 configuration groups, served through the internal gateway without X-Tenant-Id.
// Read only. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, problemCode } from '../support/directApi';
import { spaGoto } from '../support/nav';
import { recordNetwork, type NetworkLog } from '../support/network';
import { waitReady } from '../support/platformAdmin';
import { openSession } from '../support/session';

const NAV = 'Menu điều hướng';
/** Workspace entry on the Vite dev server, or its chunk in a build (check-chunks.mjs). */
const GAME_OPS_CHUNK = /\/src\/workspaces\/game-ops\/index\.tsx$|\/assets\/workspace-game-ops-[^/]*\.js$/;
const GROUPS = ['Matchmaking', 'Ranking', 'Mùa giải', 'Template', 'Bảng xếp hạng'];

test.describe('@F108 Thi đấu: menu and workspace gate (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  test('AC-09: ad.truong.a opens /game-ops/competition → 403 page, no game-ops chunk, no API call', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    let net!: NetworkLog;
    const s = await openSession(browser, 'ad.truong.a', (c) => void (net = recordNetwork(c)));
    try {
      const { page } = s;
      const api = directApi(page);
      const nav = page.getByRole('navigation', { name: NAV }).first();
      await expect(nav).toBeVisible({ timeout: 60_000 });
      await spaGoto(page, '/school-lms/schools');
      await waitReady(api);
      await expect(nav.locator('a[href^="/game-ops"]')).toHaveCount(0);
      // the URL typed in the address bar: a full load of the portal
      await page.goto('/game-ops/competition');
      await expect(page.getByText('Không có quyền truy cập', { exact: true })).toBeVisible({ timeout: 60_000 });
      await expect(page.getByText('Tài khoản của bạn không có quyền mở trang này.')).toBeVisible();
      await page.waitForLoadState('networkidle', { timeout: 10_000 }).catch(() => undefined);
      expect(net.all().filter((r) => GAME_OPS_CHUNK.test(r.path)).map((r) => r.path), 'game-ops chunk loaded').toEqual([]);
      expect(net.all().filter((r) => /\/game-admin\//.test(r.path)).map((r) => r.path), 'game-admin API called').toEqual([]);
      const direct = await api.call('GET', '/game-admin/ranking-rules', { internal: true });
      expect(direct.status(), 'the server refuses the same read').toBe(403);
      expect(await problemCode(direct)).toBe('PERMISSION_DENIED');
    } finally {
      await s.close();
    }
  });

  test('AC-09: sa.admin sees "Thi đấu" and its 5 groups, read through the internal gateway', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    let net!: NetworkLog;
    const s = await openSession(browser, 'sa.admin', (c) => void (net = recordNetwork(c)));
    try {
      const { page } = s;
      await spaGoto(page, '/game-ops/competition');
      await expect(page.getByRole('navigation', { name: NAV }).first().locator('a[href="/game-ops/competition"]')).toHaveText('Thi đấu', { timeout: 60_000 });
      const groups = page.getByTestId('competition-groups');
      for (const g of GROUPS) {
        await groups.getByText(g, { exact: true }).click();
        await expect(page.getByTestId('config-list').locator('.ant-table-wrapper')).toBeVisible({ timeout: 30_000 });
        await expect(page.getByTestId('config-list').locator('.ant-spin-spinning')).toHaveCount(0, { timeout: 30_000 });
        await expect(page.getByRole('alert')).toHaveCount(0);
      }
      const calls = net.api().filter((r) => /\/game-admin\//.test(r.path));
      const types = new Set(calls.map((r) => r.path.replace(/^.*\/game-admin\//, '').split('/')[0]));
      for (const t of ['matchmaking-configs', 'ranking-rules', 'seasons', 'leaderboard-definitions']) expect(types, `listed: ${[...types].join(', ')}`).toContain(t);
      expect(calls.filter((r) => r.tenantHeader).map((r) => r.path), 'platform data: no X-Tenant-Id').toEqual([]);
      expect(net.all().some((r) => GAME_OPS_CHUNK.test(r.path)), 'game-ops chunk loaded for the System Admin').toBe(true);
    } finally {
      await s.close();
    }
  });
});
