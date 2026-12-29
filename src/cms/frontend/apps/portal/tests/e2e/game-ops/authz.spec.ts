// @F079 T035 — F079-AC-18 (TC-CMS-AUTHZ-05, TC-CMS-WS-01) on the REAL stack (OQ F051-9): accounts without any `game.*`
// permission (`ad.truong.a`, `qlcm.truong.a`, `sm.antoan`) type a Game Operations URL → the portal 403 page, no menu, the
// game-ops chunk is never downloaded, no `/game-admin/*` call; the server refuses the same reads with 403 PERMISSION_DENIED.
// Read only. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { test } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { expectGated, workspaceChunk } from '../support/gate';

const ACCOUNTS = [
  { username: 'ad.truong.a' },
  { username: 'qlcm.truong.a', tenant: /TH Demo A/ },
  { username: 'sm.antoan' },
];

test.describe('@F079 workspace A gate (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  for (const a of ACCOUNTS) {
    test(`AC-18: ${a.username} opens /game-ops URLs → 403, no chunk, no API call`, async ({ browser }) => {
      test.setTimeout(3 * 60_000);
      await expectGated(browser, {
        ...a,
        paths: ['/game-ops/quests', '/game-ops/events/events/new', '/game-ops/progression'],
        chunk: workspaceChunk('game-ops'),
        api: /\/game-admin\//,
        menu: '/game-ops/',
        direct: [
          { path: '/game-admin/quests', internal: true },
          { path: '/game-admin/events', internal: true },
        ],
      });
    });
  }
});
