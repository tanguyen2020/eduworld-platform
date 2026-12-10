// @F051 T039 — switching the working tenant on the REAL stack (OQ F051-9), as `qlcm.truong.a` (academic_manager of
// `th-demo-a` and `pgd-demo`):
//   AC-20 with an unsaved draft (new question typed in, not saved) the topbar switch asks first ("Có thay đổi chưa
//         lưu"); after confirming: no new token (no portalLogin/refresh), every later request carries X-Tenant-Id of
//         `pgd-demo` (none with the old one), getMyPermissions is read again for `pgd-demo`, the portal is back on the
//         workspace overview and no data of `th-demo-a` stays on the screen;
//   AC-21 a request the server refuses with 403 TENANT_MISMATCH (X-Tenant-Id of a tenant the account does not belong
//         to, set on one request in flight — the backend answers for real) → queries cancelled, notice "Đơn vị làm
//         việc đã thay đổi quyền truy cập", back on the tenant picker.
// The old header of `th-demo-a` is still a valid membership of this account (the backend would answer it), so the
// guarantee of AC-20 is that the portal never sends it after the switch; AC-21 uses a tenant outside the account.
// Nothing is saved. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise (AGENTS R4: no token is printed).
import { randomUUID } from 'node:crypto';
import { expect, test } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { spaGoto } from '../support/nav';
import { recordNetwork } from '../support/network';
import { enterTenant, openSession, TENANT_PICKER } from '../support/session';

const NAV = 'Menu điều hướng';
const TENANTS_API = /\/api\/v1\/me\/tenants(\?|$)/;

test.describe('@F051 tenant switch and tenant access changed (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  test('AC-20/21: th-demo-a → pgd-demo with an unsaved draft; TENANT_MISMATCH → tenant picker', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    let net: ReturnType<typeof recordNetwork> | undefined;
    let tenants: { tenant_id: string; code: string; name: string }[] = [];
    const s = await openSession(browser, 'qlcm.truong.a', (c) => {
      net = recordNetwork(c);
      c.on('response', async (r) => {
        if (TENANTS_API.test(r.url()) && r.status() === 200) tenants = ((await r.json().catch(() => ({ items: [] }))) as { items: typeof tenants }).items;
      });
    });
    try {
      const { page } = s;
      await enterTenant(page, /TH Demo A/);
      await expect.poll(() => tenants.length, { timeout: 30_000 }).toBeGreaterThan(1);
      const a = tenants.find((t) => t.code === 'th-demo-a')!;
      const b = tenants.find((t) => t.code === 'pgd-demo')!;
      expect(a && b, 'the account belongs to th-demo-a and pgd-demo').toBeTruthy();

      // a screen with data of th-demo-a: the school list shows its school
      const schools = page.waitForResponse((r) => /\/api\/v1\/.*schools/.test(r.url()) && r.request().method() === 'GET', { timeout: 60_000 });
      await spaGoto(page, '/school-lms/schools');
      expect((await schools).request().headers()['x-tenant-id']).toBe(a.tenant_id);
      await expect(page.locator('main').getByText(/DEMOA1|TH Demo A/).first()).toBeVisible({ timeout: 30_000 });
      const aSchool = ((await page.locator('main tr.ant-table-row').filter({ hasText: 'DEMOA1' }).first().locator('td').first().textContent().catch(() => '')) ?? '').trim();

      // an unsaved draft: a new question with typed text
      await spaGoto(page, '/content-studio/question-bank/new');
      const stem = page.getByRole('group', { name: 'Đề bài' }).getByRole('textbox', { name: 'Đoạn văn (Tiếng Việt)' });
      await stem.fill('e2e-f053 bản nháp chưa lưu');

      const mark = net!.all().length;
      await page.getByRole('combobox', { name: 'Đơn vị làm việc', exact: true }).click({ force: true });
      await page.locator('.ant-select-dropdown:not(.ant-select-dropdown-hidden)').last().getByText(/PGD Demo/).first().click();
      const confirm = page.getByRole('dialog').filter({ hasText: 'Có thay đổi chưa lưu' });
      await expect(confirm).toBeVisible({ timeout: 10_000 });
      await expect(confirm).toContainText('Đổi đơn vị sẽ bỏ các thay đổi chưa lưu. Tiếp tục?');
      const perms = page.waitForResponse((r) => /\/api\/v1\/me\/permissions(\?|$)/.test(r.url()), { timeout: 30_000 });
      await confirm.getByRole('button', { name: 'Đổi đơn vị' }).click();
      expect((await perms).request().headers()['x-tenant-id'], 'getMyPermissions of the new tenant').toBe(b.tenant_id);
      // back on the overview of the workspace
      await page.waitForURL((u) => u.pathname === '/content-studio', { timeout: 30_000 });
      await expect(page.getByRole('navigation', { name: NAV }).first()).toBeVisible();
      await expect(page.getByRole('combobox', { name: 'Đơn vị làm việc', exact: true }).locator('xpath=ancestor::div[contains(@class,"ant-select")][1]')).toContainText('PGD Demo');
      // the school list of the new tenant: none of th-demo-a's rows stay
      const schoolsB = page.waitForResponse((r) => /\/api\/v1\/.*schools/.test(r.url()) && r.request().method() === 'GET', { timeout: 60_000 });
      await spaGoto(page, '/school-lms/schools');
      expect((await schoolsB).request().headers()['x-tenant-id']).toBe(b.tenant_id);
      await page.waitForLoadState('networkidle', { timeout: 15_000 }).catch(() => undefined);
      await expect(page.locator('main').getByText('DEMOA1')).toHaveCount(0);
      if (aSchool) await expect(page.locator('main tr.ant-table-row').filter({ hasText: aSchool })).toHaveCount(0);

      const since = net!.all().slice(mark).filter((r) => /\/api\/v1\//.test(r.path));
      expect(since.filter((r) => /\/auth\/portal\/(login|token:refresh)$/.test(r.path)).map((r) => r.path), 'no new token (AC-05/20)').toEqual([]);
      expect(
        since.filter((r) => r.tenantHeader === a.tenant_id).map((r) => `${r.method} ${r.path}`),
        'no request with the old X-Tenant-Id after the switch',
      ).toEqual([]);

      // AC-21: the backend refuses a tenant the account does not belong to → TENANT_MISMATCH → tenant picker
      const foreign = randomUUID();
      let tampered = false;
      await page.route(/\/api\/v1\/.*schools/, async (route) => {
        if (tampered || route.request().method() !== 'GET') return route.continue();
        tampered = true;
        return route.continue({ headers: { ...route.request().headers(), 'x-tenant-id': foreign } });
      });
      const refused = page.waitForResponse((r) => r.request().headers()['x-tenant-id'] === foreign, { timeout: 30_000 });
      await spaGoto(page, '/school-lms');
      await spaGoto(page, '/school-lms/schools');
      const res = await refused;
      expect(res.status()).toBe(403);
      expect(((await res.json()) as { code?: string }).code).toBe('TENANT_MISMATCH');
      await expect(page.getByText('Đơn vị làm việc đã thay đổi quyền truy cập.').first()).toBeVisible({ timeout: 30_000 });
      await expect(page.getByRole('heading', { name: TENANT_PICKER })).toBeVisible({ timeout: 30_000 });
      await page.unroute(/\/api\/v1\/.*schools/);
    } finally {
      await s.close();
    }
  });
});
