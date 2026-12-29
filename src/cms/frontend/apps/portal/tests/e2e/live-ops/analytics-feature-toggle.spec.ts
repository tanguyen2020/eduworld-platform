// @F080 T062 — F080-AC-33 (TC-CMS-MENU-02) on the REAL stack (OQ F051-9): `sa.admin` turns the platform default of
// `action.live_ops.game_analytics.export` off (Feature flag screen, F059); the portal of `lo.vanhanh`, still holding the
// permissions read before, clicks "Xuất CSV" → `403 FEATURE_DISABLED` (feature_key = the action) → notice "Tính năng đang tắt",
// getMyPermissions reloaded → the button disappears, the panels stay. The flag is always put back and the restore is checked on
// the server. No export job is created: the change is awaited with an invalid request (422 while the action is on).
// Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, problemCode } from '../support/directApi';
import { holdPermissions, readFlag, setFlag, type FlagState, type FlagTarget, type PermissionHold } from '../support/featureFlags';
import { spaGoto } from '../support/nav';
import { waitReady } from '../support/platformAdmin';
import { openSession } from '../support/session';

const FLAG: FlagTarget = { key: 'action.live_ops.game_analytics.export', kind: 'Thao tác' };
const EXPORTS = /\/admin\/analytics\/game\/exports$/;
const REASON = 'Kiểm thử E2E F080 T062 tắt xuất CSV';

test.describe('@F080 Game Analytics: export action turned off (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  test('AC-33: export off → 403 FEATURE_DISABLED, notice, permissions reloaded, button hidden', async ({ browser }) => {
    test.setTimeout(10 * 60_000);
    let hold!: PermissionHold;
    const user = await openSession(browser, 'lo.vanhanh', async (c) => {
      hold = await holdPermissions(c, EXPORTS);
    });
    const admin = await openSession(browser, 'sa.admin');
    const api = directApi(user.page);
    /** Problem code of an export request without `report`: VALIDATION_FAILED while the action is on. */
    const probe = async () => problemCode(await api.call('POST', '/admin/analytics/game/exports', { internal: true, tenant: null, idempotent: true, body: {} }));
    let original: FlagState | undefined;
    try {
      await spaGoto(user.page, '/live-ops/game-analytics');
      await waitReady(api);
      const button = user.page.getByTestId('analytics-export').getByRole('button', { name: 'Xuất CSV' });
      await expect(button).toBeVisible({ timeout: 60_000 });
      expect(await probe(), 'action on').toBe('VALIDATION_FAILED');

      original = await readFlag(admin.page, FLAG);
      expect(original, 'the action is on before the test').toBe('on');
      await setFlag(admin.page, FLAG, 'off', REASON);
      await expect.poll(probe, { timeout: 4 * 60_000, intervals: [10_000], message: 'the server applies the flag' }).toBe('FEATURE_DISABLED');

      await button.click();
      await expect.poll(() => hold.disabledSeen(), { timeout: 30_000 }).toBe(true);
      expect(hold.featureKey(), 'feature_key of the Problem').toBe(FLAG.key);
      await expect(user.page.getByText('Tính năng đang tắt').first()).toBeVisible({ timeout: 30_000 });
      await expect.poll(() => hold.reloadsAfterRelease(), { timeout: 60_000, message: 'getMyPermissions reloaded after the 403' }).toBeGreaterThan(0);
      await expect(user.page.getByTestId('analytics-export')).toHaveCount(0, { timeout: 60_000 });
      await expect(user.page.getByTestId('analytics-panels')).toBeVisible();
    } finally {
      try {
        if (original) {
          await setFlag(admin.page, FLAG, original, `${REASON} — khôi phục sau kiểm thử`);
          expect(await readFlag(admin.page, FLAG), 'flag restored').toBe(original);
          await expect.poll(probe, { timeout: 4 * 60_000, intervals: [10_000], message: 'the action works again' }).toBe('VALIDATION_FAILED');
        }
      } finally {
        await user.close();
        await admin.close();
      }
    }
  });
});
