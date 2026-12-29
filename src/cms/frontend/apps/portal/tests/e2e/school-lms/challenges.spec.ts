// @F108 T023 — menu "Thử thách khối, giải trường" of workspace C on the REAL stack (OQ F051-9), F108-AC-13
// (TC-CMS-AUTHZ-06): only `lms.challenge.write` (school_admin) opens it.
//   `qlcm.truong.a` (academic_manager) and `ad.donvi` (tenant_admin): no menu; `/school-lms/challenges` typed in → the portal
//     403 page and no challenge API call; the server refuses the list with 403 PERMISSION_DENIED;
//   `ad.truong.a` (school_admin): menu + list (listChallenges 200);
//   TC-CMS-AUTHZ-06: getMyPermissions of the three accounts holds no `game.*`, `competition.config.*`, `platform.*`,
//     `moderation.case.*`, `chat.tenant_terms.write` (AGENTS R20).
// Read only. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, problemCode } from '../support/directApi';
import { spaGoto } from '../support/nav';
import { apiPath, recordNetwork, type NetworkLog } from '../support/network';
import { waitReady } from '../support/platformAdmin';
import { enterTenant, openSession } from '../support/session';

const NAV = 'Menu điều hướng';
const PATH = '/school-lms/challenges';
const LINK = `a[href="${PATH}"]`;
const FORBIDDEN = /^(game\.|competition\.config\.|platform\.|moderation\.case\.|chat\.tenant_terms\.write$)/;
const CHALLENGE_API = /^\/lms\/(challenges|catalog\/challenge-templates)/;

const ACCOUNTS = [
  { username: 'qlcm.truong.a', role: 'academic_manager', tenant: /TH Demo A/, allowed: false },
  { username: 'ad.donvi', role: 'tenant_admin', tenant: /PGD Demo/, allowed: false },
  { username: 'ad.truong.a', role: 'school_admin', tenant: /TH Demo A/, allowed: true },
];

test.describe('@F108 Thử thách khối, giải trường: menu by permission (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  for (const a of ACCOUNTS) {
    test(`AC-13: ${a.username} (${a.role}) ${a.allowed ? 'sees the menu and the list' : 'has no menu, the URL answers 403'}`, async ({ browser }) => {
      test.setTimeout(3 * 60_000);
      let net!: NetworkLog;
      let permissions: string[] | undefined;
      const s = await openSession(browser, a.username, (c) => {
        net = recordNetwork(c);
        c.on('response', async (r) => {
          if (/\/api\/v1\/me\/permissions(\?|$)/.test(r.url()) && r.status() === 200) permissions = ((await r.json().catch(() => ({}))) as { permissions?: string[] }).permissions;
        });
      });
      try {
        const { page } = s;
        const api = directApi(page);
        await enterTenant(page, a.tenant);
        const nav = page.getByRole('navigation', { name: NAV }).first();
        await expect(nav).toBeVisible({ timeout: 60_000 });
        await spaGoto(page, '/school-lms');
        await expect(nav.locator('a[href^="/school-lms/"]').first()).toBeAttached({ timeout: 30_000 });
        await waitReady(api);
        await expect.poll(() => permissions?.length ?? 0, { timeout: 30_000 }).toBeGreaterThan(0);
        expect(permissions!.filter((p) => FORBIDDEN.test(p)), 'platform permissions of a tenant account').toEqual([]);
        expect(permissions!.includes('lms.challenge.write')).toBe(a.allowed);

        if (a.allowed) {
          await expect(nav.locator(LINK)).toHaveText('Thử thách khối, giải trường');
          const listed = page.waitForResponse((r) => /\/api\/v1\/lms\/challenges(\?|$)/.test(r.url()), { timeout: 60_000 });
          await spaGoto(page, PATH);
          expect((await listed).status(), 'listChallenges').toBe(200);
          await expect(page.getByTestId('challenge-table')).toBeVisible();
          await expect(page.getByRole('button', { name: 'Tạo thử thách' }).first()).toBeEnabled();
          return;
        }
        await expect(nav.locator(LINK)).toHaveCount(0);
        await page.goto(PATH); // typed in the address bar
        await enterTenant(page, a.tenant);
        await expect(page.getByText('Không có quyền truy cập', { exact: true })).toBeVisible({ timeout: 60_000 });
        await page.waitForLoadState('networkidle', { timeout: 10_000 }).catch(() => undefined);
        expect(net.api().map(apiPath).filter((p) => CHALLENGE_API.test(p)), 'challenge API called').toEqual([]);
        const direct = await api.call('GET', '/lms/challenges');
        expect(direct.status(), 'the server refuses the list').toBe(403);
        expect(await problemCode(direct)).toBe('PERMISSION_DENIED');
      } finally {
        await s.close();
      }
    });
  }
});
