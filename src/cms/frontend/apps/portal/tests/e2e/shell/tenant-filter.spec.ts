// @F051 T044 — tenant filter of the System Admin on the REAL stack (OQ F051-9):
//   AC-22 `sa.admin` sees the topbar "Lọc tenant" (default "Tất cả tenant", searchable, several tenants), kept for the
//         browser session while moving between screens;
//   AC-23 with `th-demo-a` + `pgd-demo` picked, the question list is read with `tenant_ids` repeated twice and no
//         X-Tenant-Id, and shows the "Tenant" column (name + type);
//   AC-24 a screen that accepts only X-Tenant-Id (Cài đặt đơn vị, trường) asks for exactly one tenant before loading
//         and, once one tenant is picked, sends X-Tenant-Id of that tenant;
//   AC-25 a create form of the System Admin (new question) has a mandatory target ("Chọn một tenant đích." when empty,
//         nothing is posted) and no "all tenants" choice;
//   AC-26 `cm.noidung` and `ad.truong.a` have no tenant filter and no Tenant column, and never send `tenant_ids`.
// The filter lives in the session storage of the suite's own context (never shared). Nothing is saved. Needs
// EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Page, type Request } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { openOptions, openSelect, selectedItem, spaGoto } from '../support/nav';
import { recordNetwork } from '../support/network';
import { openSession } from '../support/session';

const FILTER = 'Lọc tenant';
const QUESTIONS_LIST = /\/api\/v1\/cms\/learning\/questions(\?|$)/;

async function pickTenants(page: Page, names: RegExp[]): Promise<void> {
  for (const n of names) {
    await openSelect(page, FILTER);
    await page.getByRole('combobox', { name: FILTER, exact: true }).fill(n.source.replace(/\\/g, '').slice(0, 7));
    await openOptions(page).filter({ hasText: n }).first().click();
  }
  await page.keyboard.press('Escape');
}

const tenantIds = (r: Request) => new URL(r.url()).searchParams.getAll('tenant_ids');
/** Tags of the picked tenants (multiple mode: the overflow keeps a measuring "+n" item that is not a pick). */
const picked = (page: Page) => selectedItem(page, FILTER).and(page.locator('.ant-select-selection-overflow-item:not(.ant-select-selection-overflow-item-rest) .ant-select-selection-item'));

test.describe('@F051 tenant filter of the System Admin (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  test('AC-22..25: sa.admin filters two tenants, single-tenant screen, mandatory write target', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    const s = await openSession(browser, 'sa.admin');
    try {
      const { page } = s;
      await spaGoto(page, '/content-studio/question-bank');
      await expect(page.getByRole('combobox', { name: FILTER, exact: true })).toBeVisible({ timeout: 60_000 });
      await expect(page.getByRole('banner').getByText('Tất cả tenant')).toBeVisible();
      await expect(page.getByRole('columnheader', { name: 'Tenant' })).toBeVisible({ timeout: 60_000 });

      // AC-22: searchable — typing narrows the options to the matching tenants
      await openSelect(page, FILTER);
      await page.getByRole('combobox', { name: FILTER, exact: true }).fill('PGD');
      await expect(openOptions(page).filter({ hasText: /PGD Demo/ }).first()).toBeVisible({ timeout: 30_000 });
      await expect(openOptions(page).filter({ hasText: /TH Demo A/ })).toHaveCount(0);
      await page.keyboard.press('Escape');

      // AC-23: two tenants → tenant_ids twice, no X-Tenant-Id, Tenant column
      const listed = page.waitForRequest((r) => QUESTIONS_LIST.test(r.url()) && tenantIds(r).length === 2, { timeout: 60_000 });
      await pickTenants(page, [/TH Demo A/, /PGD Demo/]);
      const req = await listed;
      expect(tenantIds(req)).toHaveLength(2);
      expect(new Set(tenantIds(req)).size, 'two different tenants').toBe(2);
      expect(req.headers()['x-tenant-id'], 'no X-Tenant-Id with tenant_ids').toBeUndefined();
      const res = await req.response();
      expect(res?.status()).toBe(200);
      await expect(page.getByRole('columnheader', { name: 'Tenant' })).toBeVisible();
      await expect(picked(page)).toHaveCount(2);
      const tenantCells = page.locator('main table tbody tr td').filter({ hasText: /TH Demo A|PGD Demo/ });
      const rows = await page.locator('main table tbody tr').count();
      if (rows > 0 && (await tenantCells.count()) > 0) await expect(tenantCells.first()).toContainText(/(Trường|Đơn vị|Chung|school|unit|common)/i);
      test.info().annotations.push({ type: 'rows', description: `${rows} rows, ${await tenantCells.count()} with a tenant name` });

      // AC-22: kept for the browser session while moving between screens
      await spaGoto(page, '/content-studio/lessons');
      await spaGoto(page, '/content-studio/question-bank');
      await expect(picked(page)).toHaveCount(2);

      // AC-24: a screen that only takes X-Tenant-Id asks for exactly one tenant first
      await spaGoto(page, '/school-lms/settings');
      await expect(page.getByText('Chọn đúng một tenant để làm việc')).toBeVisible({ timeout: 30_000 });
      // clear the filter, then pick one tenant: the screen loads with X-Tenant-Id of that tenant
      // a picked option clicked again is removed (the tag close icons sit under the quick-search button of the topbar)
      await pickTenants(page, [/TH Demo A/, /PGD Demo/]);
      await expect(picked(page)).toHaveCount(0);
      const net = recordNetwork(s.context);
      await pickTenants(page, [/TH Demo A/]);
      await expect(page.getByText('Chọn đúng một tenant để làm việc')).toHaveCount(0, { timeout: 30_000 });
      await expect.poll(() => net.api().filter((r) => !/\/(me|auth|admin\/tenants)\b/.test(r.path)).length, { timeout: 30_000 }).toBeGreaterThan(0);
      // platform reads of the internal gateway (e.g. moderation switches shown on the settings) are tenant-less by contract
      const scoped = net.api().filter((r) => !/\/(me|auth)\//.test(r.path) && !/\/admin\/tenants/.test(r.path) && !r.path.startsWith('/__internal/'));
      expect(scoped.filter((r) => !r.tenantHeader).map((r) => `${r.method} ${r.path}`), 'single-tenant screen sends X-Tenant-Id').toEqual([]);
      expect(new Set(scoped.map((r) => r.tenantHeader)).size, 'one tenant').toBe(1);
      expect(scoped.filter((r) => r.queryNames.includes('tenant_ids')), 'no tenant_ids on a single-tenant screen').toEqual([]);

      // AC-25: a write needs one target tenant (or Platform), no "all tenants"
      await spaGoto(page, '/content-studio/question-bank/new');
      const posted = recordNetwork(s.context);
      await page.getByRole('button', { name: 'Lưu', exact: true }).click();
      await expect(page.getByText('Chọn một tenant đích.').first()).toBeVisible({ timeout: 10_000 });
      expect(posted.api().filter((r) => r.method === 'POST').map((r) => r.path), 'nothing posted').toEqual([]);
      const target = page.getByRole('combobox', { name: /Tenant|Phạm vi/ }).first();
      await target.click({ force: true });
      const labels = (await openOptions(page).allTextContents()).map((x) => x.trim());
      expect(labels.length).toBeGreaterThan(0);
      expect(labels.filter((l) => /Tất cả/.test(l)), 'no "all tenants" choice for a write').toEqual([]);
      await page.keyboard.press('Escape');
    } finally {
      await s.close();
    }
  });

  for (const c of [
    { user: 'cm.noidung', path: '/content-studio/question-bank' },
    { user: 'ad.truong.a', path: '/school-lms/schools' },
  ]) {
    test(`AC-26: ${c.user} has no tenant filter, no Tenant column, never sends tenant_ids`, async ({ browser }) => {
      test.setTimeout(3 * 60_000);
      let net: ReturnType<typeof recordNetwork> | undefined;
      const s = await openSession(browser, c.user, (ctx) => {
        net = recordNetwork(ctx);
      });
      try {
        const { page } = s;
        await expect(page.getByRole('navigation', { name: 'Menu điều hướng' }).first()).toBeVisible({ timeout: 60_000 });
        await spaGoto(page, c.path);
        await expect(page.locator('main table').first()).toBeVisible({ timeout: 60_000 });
        await page.waitForLoadState('networkidle', { timeout: 15_000 }).catch(() => undefined);
        await expect(page.getByRole('combobox', { name: FILTER, exact: true })).toHaveCount(0);
        await expect(page.getByRole('columnheader', { name: 'Tenant', exact: true })).toHaveCount(0);
        expect(net!.api().filter((r) => r.queryNames.includes('tenant_ids')).map((r) => r.path), 'tenant_ids sent').toEqual([]);
      } finally {
        await s.close();
      }
    });
  }
});
