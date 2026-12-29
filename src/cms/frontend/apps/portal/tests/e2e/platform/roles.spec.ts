// @F059 T017 — custom roles of the platform, on the REAL stack (OQ F051-9), as `sa.admin`:
//   F059-AC-02 "Role" lists the shared roles without X-Tenant-Id; a system role is tagged "Hệ thống" and offers only
//              "Nhân bản thành role tùy biến" (TC-CMS-RBAC-01);
//   F059-AC-03 create → createPlatformRole (Idempotency-Key, no X-Tenant-Id); the picker of a `tenant` role offers no
//              `platform.*` / `game.*` / `competition.config.*` permission (TC-AUTH-076); edit → updatePlatformRole with
//              If-Match and a mandatory reason;
//   F059-AC-04 a `tenant` role holding a game permission sent straight to the API → 422 PERMISSION_NOT_ALLOWED_FOR_SCOPE; a
//              system role cannot be edited (403);
//   F059-AC-05 delete → confirmation + reason, deletePlatformRole with If-Match; the saved change says when it applies;
//   TC-CMS-RBAC-04 the audit log holds the created / updated / deleted entries of the role with the reasons typed here.
// Roles are named `e2e_f059_<stamp>…` and deleted at the end, also after a failure. Needs EW_E2E_PORTAL_URL,
// EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Locator, type Page } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, type DirectApi } from '../support/directApi';
import { spaGoto } from '../support/nav';
import { deleteRole, listAll, listRoles, waitReady } from '../support/platformAdmin';
import { openSession, type Session } from '../support/session';

const ROLES = /\/api\/v1\/admin\/roles(\/[^/?]+)?(\?|$)/;
const APPLIES = /Đã lưu\. Thay đổi áp dụng trong ≤ 60 giây cho \d+ người đang có role\./;

/** Row of a role by its code; loads the next pages of the list until it is there. */
async function roleRow(page: Page, code: string): Promise<Locator> {
  const row = page.locator('tr.ant-table-row').filter({ has: page.getByText(code, { exact: true }) });
  const more = page.getByRole('button', { name: 'Tải thêm' });
  await expect(row.or(more).first()).toBeVisible({ timeout: 30_000 });
  while (!(await row.isVisible()) && (await more.isVisible())) {
    const next = page.waitForResponse((r) => ROLES.test(r.url()) && r.request().method() === 'GET');
    await more.click();
    await next;
    await expect(row.or(more).first()).toBeVisible({ timeout: 30_000 });
  }
  return row;
}

const permission = (dialog: Locator, code: string) => dialog.getByRole('treeitem', { name: new RegExp(`${code.replace(/\./g, '\\.')} — `) }).locator('.ant-tree-checkbox');

test.describe('@F059 platform roles: create, edit, clone, delete (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  const stamp = Date.now().toString(36);
  const code = `e2e_f059_${stamp}`;
  const cloned = `${code}_clone`;
  const startedAt = new Date(Date.now() - 60_000).toISOString();
  let s: Session;
  let api: DirectApi;
  let roleId: string;
  let audited: { action: string; reason?: string }[] = [];

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, 'sa.admin');
    api = directApi(s.page);
    await spaGoto(s.page, '/platform-admin/access-control?tab=roles');
    await waitReady(api);
  });
  test.afterAll(async () => {
    test.setTimeout(2 * 60_000);
    try {
      if (api?.ready()) {
        for (const r of (await listRoles(api)).filter((x) => x.code.startsWith(code))) expect([204, 404], `cleanup: delete ${r.code}`).toContain(await deleteRole(api, r.role_id, 'e2e-f059 cleanup'));
        expect((await listRoles(api)).filter((x) => x.code.startsWith(code)), 'no role of this run left').toEqual([]);
      }
    } finally {
      await s?.close();
    }
  });

  test('AC-02/03: list, create a platform role; a tenant role is offered tenant permissions only', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = s;
    const listed = page.waitForResponse((r) => ROLES.test(r.url()) && r.request().method() === 'GET');
    await spaGoto(page, '/platform-admin/access-control?tab=permissions');
    await spaGoto(page, '/platform-admin/access-control?tab=roles');
    const first = await listed;
    expect(first.status(), 'listPlatformRoles').toBe(200);
    expect(first.request().headers()['x-tenant-id'], 'platform scope').toBeUndefined();
    const system = await roleRow(page, 'content_reviewer');
    await expect(system).toContainText('Hệ thống');
    await expect(system).toContainText('Dùng chung');
    await expect(system.getByRole('button', { name: 'Nhân bản thành role tùy biến' })).toBeVisible();
    for (const name of ['Sửa', 'Xóa']) await expect(system.getByRole('button', { name, exact: true }), `system role: no "${name}"`).toHaveCount(0);

    await page.getByRole('button', { name: 'Tạo role' }).click();
    const dialog = page.getByRole('dialog', { name: 'Tạo role platform / dùng chung' });
    const tree = dialog.getByRole('group', { name: 'Permission' });
    await expect(tree.getByText(/^game\./).first()).toBeAttached({ timeout: 30_000 });
    await dialog.getByRole('radio', { name: 'Tenant' }).check();
    await expect(tree.getByText(/^tenant\./).first()).toBeAttached();
    await expect(tree.getByText(/^(platform|game|competition\.config)\./), 'tenant role: no platform permission').toHaveCount(0);
    await dialog.getByRole('radio', { name: 'Platform' }).check();

    await dialog.getByLabel('Mã role').fill(code);
    await dialog.getByLabel('Tên (tiếng Việt)').fill(`e2e-f059-${stamp} vận hành`);
    for (const p of ['game.event.write', 'game.quest.write']) await permission(dialog, p).click();
    const created = page.waitForResponse((r) => ROLES.test(r.url()) && r.request().method() === 'POST');
    await dialog.getByRole('button', { name: 'Lưu' }).click();
    const res = await created;
    expect(res.status(), `createPlatformRole ${res.status() === 201 ? '' : await res.text()}`).toBe(201);
    expect(res.request().headers()['idempotency-key']).toBeTruthy();
    expect(res.request().headers()['x-tenant-id']).toBeUndefined();
    const body = (await res.json()) as { role_id: string; permission_codes: string[]; role_scope_kind: string };
    expect(body.role_scope_kind).toBe('platform');
    expect([...body.permission_codes].sort()).toEqual(['game.event.write', 'game.quest.write']);
    roleId = body.role_id;
    await expect(page.getByText(APPLIES).first()).toBeVisible();
    await expect(dialog).toBeHidden();
    await expect(await roleRow(page, code)).toContainText('Tùy biến');
  });

  test('AC-03/04: edit needs a reason and sends If-Match; the server refuses scope and system-role violations', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = s;
    await (await roleRow(page, code)).getByRole('button', { name: 'Sửa', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: 'Sửa role' });
    await expect(dialog.getByLabel('Mã role')).toHaveValue(code, { timeout: 30_000 });
    await dialog.getByLabel('Mô tả').fill('Vai trò thử của bộ E2E');
    await permission(dialog, 'game.event.write').click();
    const patches: string[] = [];
    page.on('request', (r) => {
      if (ROLES.test(r.url()) && r.method() === 'PATCH') patches.push(r.url());
    });
    await dialog.getByRole('button', { name: 'Lưu' }).click();
    await expect(dialog.getByText('Trường này bắt buộc.')).toBeVisible();
    expect(patches, 'nothing sent without a reason').toEqual([]);
    await dialog.getByLabel('Lý do').fill(`e2e-f059-${stamp} sửa`);
    const saved = page.waitForResponse((r) => ROLES.test(r.url()) && r.request().method() === 'PATCH');
    await dialog.getByRole('button', { name: 'Lưu' }).click();
    const res = await saved;
    expect(res.status(), 'updatePlatformRole').toBe(200);
    expect(res.request().headers()['if-match']).toBeTruthy();
    expect(((await res.json()) as { permission_codes: string[] }).permission_codes).toEqual(['game.quest.write']);
    await expect(page.getByText(APPLIES).first()).toBeVisible();

    const wrongScope = await api.call('POST', '/admin/roles', {
      internal: true,
      tenant: null,
      idempotent: true,
      body: { code: `${code}_bad`, name: { vi: 'e2e sai phạm vi' }, role_scope_kind: 'tenant', permission_codes: ['game.quest.write'] },
    });
    expect(wrongScope.status(), 'tenant role with a game permission').toBe(422);
    expect(JSON.stringify(await wrongScope.json())).toContain('PERMISSION_NOT_ALLOWED_FOR_SCOPE');

    const system = (await listRoles(api)).find((r) => r.code === 'content_reviewer')!;
    const detail = await api.call('GET', `/admin/roles/${system.role_id}`, { internal: true, tenant: null });
    const del = await api.call('DELETE', `/admin/roles/${system.role_id}?reason=e2e-f059`, { internal: true, tenant: null, headers: { 'if-match': detail.headers()['etag'] ?? '' } });
    expect(del.status(), 'a system role is never deleted').toBe(403);
  });

  test('AC-04/05: clone a system role, delete both roles with a reason; the audit log holds every step', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = s;
    const source = (await listRoles(api)).find((r) => r.code === 'content_reviewer')!;
    await (await roleRow(page, 'content_reviewer')).getByRole('button', { name: 'Nhân bản thành role tùy biến' }).click();
    const dialog = page.getByRole('dialog', { name: 'Nhân bản role hệ thống thành role tùy biến' });
    await expect(dialog.getByLabel('Mã role')).toHaveValue('content_reviewer_custom');
    await dialog.getByLabel('Mã role').fill(cloned);
    const created = page.waitForResponse((r) => ROLES.test(r.url()) && r.request().method() === 'POST');
    await dialog.getByRole('button', { name: 'Lưu' }).click();
    const res = await created;
    expect(res.status(), `clone ${res.status() === 201 ? '' : await res.text()}`).toBe(201);
    const clone = (await res.json()) as { role_id: string; is_system: boolean; permission_codes: string[] };
    expect(clone.is_system).toBe(false);
    expect([...clone.permission_codes].sort(), 'same permissions as the source').toEqual([...source.permission_codes].sort());

    for (const c of [cloned, code]) {
      await (await roleRow(page, c)).getByRole('button', { name: 'Xóa', exact: true }).click();
      const confirm = page.getByRole('dialog', { name: `Xóa role ${c}` });
      await expect(confirm).toContainText('Role đang được gán cho 0 người.');
      await confirm.getByLabel('Lý do').fill(`e2e-f059-${stamp} xóa`);
      const deleted = page.waitForResponse((r) => ROLES.test(r.url()) && r.request().method() === 'DELETE');
      await confirm.getByRole('button', { name: 'Xác nhận' }).click();
      const d = await deleted;
      expect(d.status(), 'deletePlatformRole').toBe(204);
      expect(d.request().headers()['if-match']).toBeTruthy();
      expect(new URL(d.url()).searchParams.get('reason')).toBe(`e2e-f059-${stamp} xóa`);
      await expect(confirm).toBeHidden();
      await expect(page.locator('tr.ant-table-row').filter({ has: page.getByText(c, { exact: true }) })).toHaveCount(0, { timeout: 30_000 });
    }

    const to = new Date(Date.now() + 60_000).toISOString();
    const audit = await listAll<{ action: string; target_id: string; reason?: string }>(api, `/admin/audit-logs?action_prefix=role&from=${encodeURIComponent(startedAt)}&to=${encodeURIComponent(to)}`);
    const mine = audit.filter((a) => a.target_id === roleId);
    expect(mine.map((a) => a.action).sort(), 'audit of the role').toEqual(['role.created', 'role.deleted', 'role.updated']);
    audited = mine;
  });

  test('AC-16: the audit of the role shows the reason of each change', () => {
    expect(audited.find((a) => a.action === 'role.updated')?.reason).toBe(`e2e-f059-${stamp} sửa`);
    expect(audited.find((a) => a.action === 'role.deleted')?.reason).toBe(`e2e-f059-${stamp} xóa`);
  });
});
