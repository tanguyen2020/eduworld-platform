// @F080 T045 — F080-AC-24 (TC-CMS-WS-01) on the REAL stack (OQ F051-9): without `game.liveops.read` / `game.analytics.read`
//   `sm.antoan` (Safety Moderator: has workspace E, but only Kiểm duyệt) types the Live dashboard / Game Analytics URLs → 403
//     page, no menu of the two screens, their own chunks are not downloaded;
//   `ad.donvi` (tenant role) → 403 page and the chunk of workspace E is never downloaded.
// The server refuses the same reads with 403 PERMISSION_DENIED. Read only. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped
// otherwise. No secret is written anywhere (AGENTS R4).
import { test } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { expectGated, workspaceChunk } from '../support/gate';

const PATHS = ['/live-ops/live-dashboard', '/live-ops/game-analytics'];
const SCREENS = /\/src\/workspaces\/live-ops\/(dashboard\/LiveDashboardPage|analytics\/GameAnalyticsPage)\.tsx$|\/assets\/(LiveDashboardPage|GameAnalyticsPage)-[^/]*\.js$/;
const API = /\/admin\/(live-ops|liveops|analytics\/game)\//;
const DIRECT = [{ path: '/admin/analytics/game/metrics?metric_codes=dau&from=2026-12-01&to=2026-12-07', internal: true }];

test.describe('@F080 Live dashboard and Game Analytics gate (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  test('AC-24: sm.antoan (Safety Moderator) → 403, the two screens are not downloaded', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    for (const menu of PATHS) await expectGated(browser, { username: 'sm.antoan', paths: PATHS, chunk: SCREENS, api: API, menu, direct: DIRECT });
  });

  test('AC-24: ad.donvi (tenant role) → 403, no chunk of workspace E', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    await expectGated(browser, { username: 'ad.donvi', tenant: /PGD Demo/, paths: PATHS, chunk: workspaceChunk('live-ops'), api: API, menu: '/live-ops/', direct: DIRECT });
  });
});
