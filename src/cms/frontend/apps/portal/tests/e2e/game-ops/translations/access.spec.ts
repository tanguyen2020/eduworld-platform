// @F082 T032 — F082-AC-18 (TC-CMS-WS-01) on the REAL stack (OQ F051-9):
//   `ad.truong.a`, `sm.antoan` type the URL of "Tài nguyên chat" / "Dịch nội dung game" → 403 page, the game-ops chunk is not
//     downloaded, the server refuses the same reads with 403 PERMISSION_DENIED;
//   the internal gateway cannot be reached (its requests fail in the browser) → `gd.thietke` reads "Cần kết nối mạng quản trị
//     (VPN)", and the list is back once the network is.
// There is no step-up MFA any more (ADR-0094). Read only. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No
// secret is written anywhere (AGENTS R4).
import { expect, test } from '@playwright/test';
import { e2eReady } from '../../support/auth';
import { expectGated, workspaceChunk } from '../../support/gate';
import { spaGoto } from '../../support/nav';
import { openSession } from '../../support/session';

test.describe('@F082 chat assets and translations gate (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  for (const username of ['ad.truong.a', 'sm.antoan']) {
    test(`AC-18: ${username} → 403, no game-ops chunk, no API call`, async ({ browser }) => {
      test.setTimeout(3 * 60_000);
      await expectGated(browser, {
        username,
        paths: ['/game-ops/translations', '/game-ops/chat-assets/sticker-packs', '/game-ops/chat-assets/gifs'],
        chunk: workspaceChunk('game-ops'),
        api: /\/game-admin\//,
        menu: '/game-ops/',
        direct: [{ path: '/game-admin/sticker-packs', internal: true }],
      });
    });
  }

  test('AC-18: the internal gateway is unreachable → "Cần kết nối mạng quản trị (VPN)"', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    const s = await openSession(browser, 'gd.thietke');
    try {
      const { page } = s;
      await page.route(/\/game-admin\//, (r) => r.abort('connectionrefused'));
      await spaGoto(page, '/game-ops/chat-assets/sticker-packs');
      await expect(page.getByText(/Cần kết nối mạng quản trị \(VPN\)/).first()).toBeVisible({ timeout: 60_000 });
      await page.unroute(/\/game-admin\//);
      const listed = page.waitForResponse((r) => /\/game-admin\/sticker-packs(\?|$)/.test(r.url()), { timeout: 60_000 });
      await page.reload();
      expect((await listed).status(), 'the list once the network is back').toBe(200);
      await expect(page.getByText(/Cần kết nối mạng quản trị \(VPN\)/)).toHaveCount(0);
    } finally {
      await s.close();
    }
  });
});
