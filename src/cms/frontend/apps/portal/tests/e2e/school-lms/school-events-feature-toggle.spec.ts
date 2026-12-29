// @F081 T034 — F081-AC-20 (TC-CMS-MENU-02) on the REAL stack (OQ F051-9): `sa.admin` turns `menu.school_lms.school_events` off
// for th-demo-a (tenant override); the portal of `ad.truong.a`, still holding the permissions read before, calls
// listSchoolEvents → `403 FEATURE_DISABLED` → notice "Tính năng đang tắt", getMyPermissions reloaded → the link disappears and
// the URL shows the disabled page. The override found first is always put back (support/featureFlags.ts).
// Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { test } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { runMenuToggle } from '../support/featureFlags';
import { openSession } from '../support/session';

test.describe('@F081 Sự kiện trường: menu turned off for a tenant (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  test('AC-20: menu.school_lms.school_events off for th-demo-a → 403 FEATURE_DISABLED, permissions reloaded, menu hidden', async ({ browser }) => {
    test.setTimeout(10 * 60_000);
    await runMenuToggle((user, onContext) => openSession(browser, user, onContext), {
      menuKey: 'menu.school_lms.school_events',
      path: '/school-lms/school-events',
      api: /\/api\/v1\/lms\/school-events(\?|$)/,
      user: 'ad.truong.a',
      tenant: /TH Demo A/,
      reason: 'Kiểm thử E2E F081 T034 tắt menu sự kiện trường',
    });
  });
});
