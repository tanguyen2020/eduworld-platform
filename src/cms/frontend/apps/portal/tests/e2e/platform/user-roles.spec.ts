// @F059 T026 — a role granted to a platform account shows up in its open portal and leaves it again after the revoke, on
// the REAL stack (OQ F051-9). `sa.admin` grants, `cm.duyet` (content_reviewer: Content Studio and the review of game
// content, no "Game Dashboard") keeps its portal open:
//   F059-AC-07 platform staff get platform roles only: grantPlatformUserRole with scope_type platform and no X-Tenant-Id; for
//              staff of a tenant the dialog offers no platform role (checked without sending — TC-TEN-011c);
//   F059-AC-08 Idempotency-Key + mandatory reason;
//   F059-AC-09 the menus of the role appear within principal_cache_ttl (60 s) without a reload, and disappear within 60 s after
//              "Thu hồi" with a reason (TC-CMS-RBAC-03);
//   F059-AC-05 a role still granted is not deleted: 409 with the hint to revoke first;
//   F059-AC-06 the UserRole list filtered by the account shows role, scope, validity and source.
// The role is one of this run (`e2e_f059_<stamp>_ur`, the read permissions game.liveops.read and game.analytics.read → menu "Game Dashboard").
// Cleanup (also after a failure): the grant is revoked, the role deleted, and the UserRoles of `cm.duyet` compared with the
// ones found before the run. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise (AGENTS R4).
import { expect, test, type Page } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, type DirectApi } from '../support/directApi';
import { openOptions, spaGoto } from '../support/nav';
import { deleteRole, listAll, listUserRoles, waitReady } from '../support/platformAdmin';
import { openSession, type Session } from '../support/session';

const USER_ROLES = /\/api\/v1\/admin\/user-roles(\/[^/?]+)?(\?|$)/;
/** principal_cache_ttl (CONFIG_DEFAULTS): "người được gán thấy menu ≤ 60 s". */
const PRINCIPAL_CACHE_TTL_MS = 60_000;
const GRANTEE = 'cm.duyet';

/** Field named by a required label: antd puts "* " in front of the label. */
const labelled = (label: string) => new RegExp(`^(\\* ?)?${label}$`);

/** The menu the role adds to the open Game Ops portal of the grantee (game.liveops.read → "Game Dashboard"). */
const dashboardMenu = (page: Page) => page.getByRole('navigation', { name: 'Menu điều hướng' }).first().locator('a[href="/game-ops/dashboard"]');

test.describe('@F059 UserRole: grant, menu of the grantee, revoke (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  const stamp = Date.now().toString(36);
  const code = `e2e_f059_${stamp}_ur`;
  let admin: Session;
  let grantee: Session;
  let api: DirectApi;
  let userId: string | undefined;
  let roleId: string | undefined;
  let before: string[] = [];

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    admin = await openSession(browser, 'sa.admin');
    api = directApi(admin.page);
    await spaGoto(admin.page, '/platform-admin/access-control?tab=user-roles');
    await waitReady(api);
    userId = (await listAll<{ user_id: string; username: string }>(api, `/admin/users?q=${GRANTEE}`)).find((u) => u.username === GRANTEE)?.user_id;
    expect(userId, `${GRANTEE} exists`).toBeTruthy();
    before = (await listUserRoles(api, userId!)).map((r) => r.user_role_id).sort();
    const role = await api.call('POST', '/admin/roles', {
      internal: true,
      tenant: null,
      idempotent: true,
      body: { code, name: { vi: `e2e-f059-${stamp} xem vận hành` }, role_scope_kind: 'platform', permission_codes: ['game.analytics.read', 'game.liveops.read'] },
    });
    expect(role.status(), 'createPlatformRole').toBe(201);
    roleId = ((await role.json()) as { role_id: string }).role_id;
    grantee = await openSession(browser, GRANTEE);
    await spaGoto(grantee.page, '/game-ops');
    await expect(grantee.page.getByRole('navigation', { name: 'Menu điều hướng' }).first().locator('a[href^="/game-ops"]').first()).toBeAttached({ timeout: 60_000 });
  });

  test.afterAll(async () => {
    test.setTimeout(2 * 60_000);
    try {
      if (roleId && userId) {
        for (const r of (await listUserRoles(api, userId)).filter((x) => x.role_id === roleId)) {
          const d = await api.call('DELETE', `/admin/user-roles/${r.user_role_id}?reason=${encodeURIComponent('e2e-f059 cleanup')}`, { internal: true, tenant: null });
          expect(d.status(), 'cleanup: revoke').toBe(204);
        }
        expect([204, 404], 'cleanup: delete the role').toContain(await deleteRole(api, roleId, 'e2e-f059 cleanup'));
        expect((await listUserRoles(api, userId)).map((r) => r.user_role_id).sort(), `UserRoles of ${GRANTEE} as before the run`).toEqual(before);
      }
    } finally {
      await grantee?.close();
      await admin?.close();
    }
  });

  test('AC-07: staff of a tenant are offered tenant roles only (nothing sent)', async () => {
    const { page } = admin;
    await page.getByRole('button', { name: 'Gán role', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: 'Gán role cho người dùng' });
    await dialog.getByRole('radio', { name: /^Nhân sự trường/ }).check();
    await dialog.getByRole('combobox', { name: labelled('Tenant') }).fill('th-demo-a');
    await openOptions(page).filter({ hasText: 'th-demo-a' }).first().click();
    const role = dialog.getByRole('combobox', { name: labelled('Role') });
    await expect(role).toBeEnabled();
    await role.fill('school_admin');
    await expect(openOptions(page).filter({ hasText: /^school_admin — / })).toHaveCount(1, { timeout: 30_000 });
    for (const platformRole of [code, 'system_admin']) {
      await role.fill(platformRole);
      await expect(openOptions(page).filter({ hasText: platformRole }), `${platformRole} not offered for tenant staff`).toHaveCount(0);
    }
    await page.keyboard.press('Escape');
    await dialog.getByRole('button', { name: 'Hủy' }).click();
    await expect(dialog).toBeHidden();
  });

  test('AC-07/08/09: grant → the menu appears in the open portal of the grantee within 60 s', async () => {
    test.setTimeout(4 * 60_000);
    const { page } = admin;
    await expect(dashboardMenu(grantee.page), 'no "Game Dashboard" before the grant').toHaveCount(0);
    await page.getByRole('button', { name: 'Gán role', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: 'Gán role cho người dùng' });
    await expect(dialog.getByRole('radio', { name: /^Nhân sự platform/ })).toBeChecked();
    await dialog.getByLabel('Mã người dùng (UUID)').fill(userId!);
    await dialog.getByRole('combobox', { name: labelled('Role') }).fill(code);
    await openOptions(page).filter({ hasText: code }).first().click();
    const posts: string[] = [];
    page.on('request', (r) => {
      if (USER_ROLES.test(r.url()) && r.method() === 'POST') posts.push(r.url());
    });
    await dialog.getByRole('button', { name: 'Gán role' }).click();
    await expect(dialog.getByText('Trường này bắt buộc.')).toBeVisible();
    expect(posts, 'nothing sent without a reason').toEqual([]);
    await dialog.getByLabel('Lý do').fill(`e2e-f059-${stamp} gán`);
    const granted = page.waitForResponse((r) => USER_ROLES.test(r.url()) && r.request().method() === 'POST');
    await dialog.getByRole('button', { name: 'Gán role' }).click();
    const res = await granted;
    const at = Date.now();
    expect(res.status(), `grantPlatformUserRole ${res.status() === 201 ? '' : await res.text()}`).toBe(201);
    expect(res.request().headers()['x-tenant-id'], 'platform role: no X-Tenant-Id').toBeUndefined();
    expect(res.request().headers()['idempotency-key']).toBeTruthy();
    expect(res.request().postDataJSON()).toMatchObject({ user_id: userId, role_id: roleId, scope_type: 'platform' });
    await expect(page.getByText('Đã gán. Quyền mới có hiệu lực trong ≤ 60 giây.').first()).toBeVisible();

    await expect(dashboardMenu(grantee.page), '"Game Dashboard" in the open portal of the grantee').toHaveCount(1, { timeout: PRINCIPAL_CACHE_TTL_MS });
    test.info().annotations.push({ type: 'menu after grant', description: `${Math.round((Date.now() - at) / 1000)} s` });
    await spaGoto(grantee.page, '/game-ops/dashboard');
    await expect(grantee.page.getByTestId('dashboard-total-draft'), 'the server serves the screen to the new role').toBeVisible({ timeout: 30_000 });
  });

  test('AC-05/06/09: the granted role is not deletable; "Thu hồi" → the menu leaves within 60 s', async () => {
    test.setTimeout(4 * 60_000);
    const { page } = admin;
    expect(await deleteRole(api, roleId!, 'e2e-f059 đang dùng'), 'a role in use').toBe(409);

    await page.getByLabel('Mã người dùng (UUID)').fill(userId!);
    const listed = page.waitForResponse((r) => USER_ROLES.test(r.url()) && r.url().includes(userId!));
    await page.getByRole('button', { name: 'Tìm', exact: true }).click();
    expect((await listed).status()).toBe(200);
    const row = page.locator('tr.ant-table-row').filter({ has: page.getByText(code, { exact: true }) });
    await expect(row).toHaveCount(1, { timeout: 30_000 });
    for (const text of ['Platform', 'Thủ công', 'không thời hạn']) await expect(row).toContainText(text);
    await row.getByRole('button', { name: 'Thu hồi' }).click();
    const dialog = page.getByRole('dialog', { name: `Thu hồi role ${code}` });
    await dialog.getByLabel('Lý do').fill(`e2e-f059-${stamp} thu hồi`);
    const revoked = page.waitForResponse((r) => USER_ROLES.test(r.url()) && r.request().method() === 'DELETE');
    await dialog.getByRole('button', { name: 'Xác nhận' }).click();
    const res = await revoked;
    const at = Date.now();
    expect(res.status(), 'revokePlatformUserRole').toBe(204);
    await expect(row).toHaveCount(0, { timeout: 30_000 });

    // the screen it has open is closed by the portal once the permissions are read again
    await expect(grantee.page.getByText('Không có quyền truy cập', { exact: true }), 'open Game Ops screen of the grantee').toBeVisible({ timeout: PRINCIPAL_CACHE_TTL_MS });
    await expect(dashboardMenu(grantee.page), 'no "Game Dashboard" after the revoke').toHaveCount(0);
    test.info().annotations.push({ type: 'menu gone after revoke', description: `${Math.round((Date.now() - at) / 1000)} s` });
    expect((await listUserRoles(api, userId!)).map((r) => r.user_role_id).sort(), 'UserRoles as before').toEqual(before);
  });
});
