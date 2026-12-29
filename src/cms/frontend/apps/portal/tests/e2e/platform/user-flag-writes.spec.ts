// @F059 T056 — the write scenarios of the quickstart on the REAL stack (OQ F051-9), as `sa.admin`:
//   F059-AC-12 "Tạo nhân sự" with the email of an existing account → 409 EMAIL_TAKEN and the hint "gán role cho tài khoản sẵn có";
//              a school staff account of this run is created in TH Demo A (X-Tenant-Id, Idempotency-Key);
//   F059-AC-13 it is locked, unlocked and deactivated from the detail drawer, each with a reason (204) and its status shown;
//   F059-AC-15 the audit log of TH Demo A lists these writes with the reason and the trace id;
//   F059-AC-20 a tenant override of a flag is saved with a reason, its version grows;
//   F059-AC-21 a second tab editing the same flag gets 412 → "Đã có người sửa", the new version is loaded.
// The account (`e2e-f059-<stamp>`, address in the reserved domain example.invalid) ends deactivated: accounts are never deleted
// (AGENTS R21). The override equals the platform default (nothing changes for anyone) and is removed again, also after a failure.
// Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Locator, type Page } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, problemCode, type DirectApi } from '../support/directApi';
import { flagRow, readFlag, setFlag, type FlagState, type FlagTarget } from '../support/featureFlags';
import { openOptions, pickTenantFilter, spaGoto } from '../support/nav';
import { openSession, type Session } from '../support/session';

const USERS = '/platform-admin/access-control?tab=users';
const CREATE = /\/api\/v1\/tenant\/users$/;
/** The action is on by default: the override "Bật" for the tenant changes nothing for its users. */
const FLAG: FlagTarget = { key: 'action.live_ops.game_analytics.export', kind: 'Thao tác', tenant: /TH Demo A/ };

/** Field named by a required label: antd puts "* " in front of the label. */
const labelled = (label: string) => new RegExp(`^(\\* ?)?${label}$`);

/** Picks an option of a select inside a dialog, searched by text. */
async function pickIn(page: Page, box: Locator, search: string, option: RegExp): Promise<void> {
  await expect(async () => {
    if ((await box.getAttribute('aria-expanded')) !== 'true') await box.click({ force: true });
    await expect(box).toHaveAttribute('aria-expanded', 'true', { timeout: 2_000 });
  }).toPass({ timeout: 30_000 });
  await page.keyboard.type(search);
  await openOptions(page).filter({ hasText: option }).first().click({ timeout: 30_000 });
}

test.describe('@F059 staff account and feature flag writes (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  const username = `e2e-f059-${Date.now().toString(36)}`;
  let admin: Session;
  let api: DirectApi;
  let account: { id: string; tenant: string } | undefined;
  let status = 'none';

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    admin = await openSession(browser, 'sa.admin');
    api = directApi(admin.page);
  });
  test.afterAll(async () => {
    try {
      if (account && status !== 'deactivated') {
        const r = await api.call('POST', `/admin/users/${account.id}:deactivate`, { internal: true, tenant: account.tenant, idempotent: true, body: { reason: 'e2e-f059 cleanup' } });
        expect(r.status(), 'cleanup: deactivate the account').toBeLessThan(300);
      }
    } finally {
      await admin?.close();
    }
  });

  test('AC-12: an email in use is refused with a hint; a staff account is created in TH Demo A', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = admin;
    await spaGoto(page, USERS);
    await page.getByRole('button', { name: 'Tạo nhân sự' }).click();
    const dialog = page.getByRole('dialog', { name: 'Tạo tài khoản nhân sự' });
    await dialog.getByRole('radio', { name: /^Nhân sự trường/ }).check();
    await pickIn(page, dialog.getByRole('combobox', { name: labelled('Tenant') }), 'th-demo-a', /th-demo-a/);
    await dialog.getByLabel('Tên đăng nhập').fill(username);
    await dialog.getByLabel('Email').fill('ad.truong.a@example.invalid');
    await dialog.getByLabel('Họ tên').fill(`Nhân sự thử ${username}`);
    await pickIn(page, dialog.getByRole('combobox', { name: labelled('Role ban đầu') }), 'school_admin', /^school_admin/);
    const ok = dialog.getByRole('button', { name: 'Lưu' });
    const send = async () => {
      const answered = page.waitForResponse((r) => CREATE.test(r.url()) && r.request().method() === 'POST');
      await ok.click();
      return answered;
    };
    const taken = await send();
    expect(taken.status(), 'email in use').toBe(409);
    expect(await problemCode(taken)).toBe('EMAIL_TAKEN');
    await expect(dialog.getByText('Hãy gán role cho tài khoản sẵn có', { exact: false })).toBeVisible();

    await dialog.getByLabel('Email').fill(`${username}@example.invalid`);
    const created = await send();
    expect(created.status(), `createTenantUser ${created.status() < 300 ? '' : await problemCode(created)}`).toBe(201);
    const headers = created.request().headers();
    expect(headers['idempotency-key'], 'Idempotency-Key').toBeTruthy();
    expect(headers['x-tenant-id'], 'X-Tenant-Id of the target').toBeTruthy();
    account = { id: ((await created.json()) as { user_id: string }).user_id, tenant: headers['x-tenant-id']! };
    status = 'created';
    await expect(dialog).toBeHidden({ timeout: 30_000 });
  });

  test('AC-13: locked, unlocked and deactivated with a reason', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = admin;
    await pickTenantFilter(page, /TH Demo A/);
    await page.getByRole('searchbox', { name: 'Tìm theo tên đăng nhập, email, họ tên' }).fill(username);
    await page.keyboard.press('Enter');
    const row = page.locator('tr.ant-table-row').filter({ hasText: username });
    await expect(row).toHaveCount(1, { timeout: 30_000 });
    await expect(row).toContainText('TH Demo A');
    for (const [verb, button, shown] of [
      ['lock', 'Khóa', 'Đã khóa'],
      ['unlock', 'Mở khóa', 'Đang hoạt động'],
      ['deactivate', 'Vô hiệu hóa', 'Đã vô hiệu hóa'],
    ] as const) {
      await row.getByRole('button', { name: 'Chi tiết' }).click();
      const drawer = page.getByRole('dialog', { name: 'Chi tiết tài khoản' });
      await expect(drawer.getByText('school_admin', { exact: true })).toBeVisible({ timeout: 30_000 });
      await drawer.getByRole('button', { name: button, exact: true }).click();
      const dialog = page.getByRole('dialog', { name: `${button} tài khoản`, exact: true });
      await dialog.getByRole('textbox').fill(`Kiểm thử E2E ${username}: ${verb}`);
      const answered = page.waitForResponse((r) => r.url().includes(`/admin/users/${account!.id}:${verb}`));
      await dialog.locator('.ant-modal-footer .ant-btn-primary').click();
      const res = await answered;
      expect(res.status(), `${verb} ${res.status() < 300 ? '' : await problemCode(res)}`).toBe(204);
      expect(res.request().headers()['x-tenant-id'], 'X-Tenant-Id = home tenant').toBe(account!.tenant);
      status = verb === 'deactivate' ? 'deactivated' : verb;
      await expect(dialog).toBeHidden({ timeout: 30_000 });
      await drawer.getByRole('button', { name: 'Đóng' }).click();
      await expect(drawer).toBeHidden();
      await expect(row).toContainText(shown, { timeout: 30_000 });
    }
  });

  test('AC-15: the audit log of the tenant lists the three writes with reason and trace id', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = admin;
    // the audit entries arrive through the outbox: ask again until the last write is there
    const from = new Date(Date.now() - 60 * 60_000).toISOString();
    const to = new Date(Date.now() + 60 * 60_000).toISOString();
    const rows = page.locator('tr.ant-table-row').filter({ hasText: account!.id });
    await expect(async () => {
      await spaGoto(page, '/platform-admin/trash');
      await spaGoto(page, `/platform-admin/audit-logs?tab=system&resource_id=${account!.id}&from=${from}&to=${to}`);
      for (const verb of ['lock', 'unlock', 'deactivate']) await expect(rows.filter({ hasText: `${username}: ${verb}` })).toHaveCount(1, { timeout: 10_000 });
    }).toPass({ timeout: 90_000 });
    const locked = rows.filter({ hasText: `${username}: lock` });
    await expect(locked).toContainText('Thành công');
    await expect(locked).toContainText('TH Demo A');
    await locked.getByRole('button', { name: 'Xem' }).click();
    const drawer = page.getByRole('dialog', { name: 'Chi tiết bản ghi audit' });
    await expect(drawer.getByTestId('audit-changes')).toBeVisible();
    await expect(drawer.getByText('Mã truy vết')).toBeVisible();
    await page.keyboard.press('Escape');
  });

  test('AC-20/21: a tenant override is saved with a reason; the second tab gets "Đã có người sửa"', async () => {
    test.setTimeout(5 * 60_000);
    const { page } = admin;
    const original = await readFlag(page, FLAG);
    expect(original, 'no override before the test').toBe('inherit' satisfies FlagState);
    const version = async (p: Page) => Number(((await (await flagRow(p, FLAG)).locator('td').nth(7).textContent()) ?? '').trim());
    const before = await version(page);
    const other = await admin.context.newPage();
    try {
      await other.goto('/platform-admin/feature-toggles');
      const row = await flagRow(other, FLAG);
      await row.getByRole('button', { name: 'Sửa' }).click();
      const stale = other.getByRole('dialog');
      await expect(stale.getByText(`Phiên bản hiện tại: ${before}`)).toBeVisible();

      await setFlag(page, FLAG, 'on', 'Kiểm thử E2E F059 T056 ghi đè tenant');
      await expect.poll(() => version(page), { timeout: 30_000, message: 'the version grows' }).toBeGreaterThan(before);
      expect(await readFlag(page, FLAG)).toBe('on');

      await stale.getByRole('radio', { name: 'Tắt', exact: true }).check();
      await stale.getByLabel('Lý do').fill('Kiểm thử E2E F059 T056 tab thứ hai');
      const refused = other.waitForResponse((r) => /\/feature-flags\//.test(r.url()) && r.request().method() === 'PUT');
      await stale.getByRole('button', { name: 'Lưu' }).click();
      expect((await refused).status(), 'the stale tab').toBe(412);
      await expect(stale.getByText('Đã có người sửa.', { exact: false })).toBeVisible({ timeout: 30_000 });
      expect(await readFlag(page, FLAG), 'the stale tab changed nothing').toBe('on');
    } finally {
      await other.close();
      if ((await readFlag(page, FLAG)) !== original) await setFlag(page, FLAG, original, 'Kiểm thử E2E F059 T056 — khôi phục sau kiểm thử');
      expect(await readFlag(page, FLAG), 'override removed').toBe(original);
    }
  });
});
