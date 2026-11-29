// F135 T038 — F135-AC-13, AC-20 (TC-AUTH-104, TC-AUTH-105), F135-AC-25, AC-31, AC-32 (TC-AUTH-107) @F135, on the REAL
// stack (not the MOCK harness of the Vitest suites ParentPages.test.tsx / SelfRegistered.test.tsx / SystemSettings.test.tsx):
//   - public parent pages /phu-huynh/xac-nhan and /phu-huynh/dat-lai-mat-khau: a wrong or missing link → "Link đã hết hạn"
//     (one generic sentence), the token leaves the address bar at once, no sign-in, no workspace chunk, no Keycloak page;
//   - with a self-registered student of this stack whose parent email is in Mailpit: the confirmation link works once
//     (second open → expired), then "Gửi link cho phụ huynh" + the reset page set a new password and show a new recovery
//     code once;
//   - System Admin (sa.admin): the "Tự đăng ký" tag and the "Nguồn tài khoản" filter of the common tenant, the consent
//     evidence with the masked parent email (never the clear address) and its audit self_registration.evidence_viewed,
//     the self_registration_enabled switch turned off then always turned back on.
// Environment (AGENTS R3, nothing hardcoded): EW_E2E_PORTAL_URL, EW_E2E_PASSWORD (staff, ADR-0094); for the real links
// EW_E2E_API_URL (public gateway, …/api/v1), EW_E2E_MAILPIT_URL, EW_E2E_SELFREG_USERNAME and EW_E2E_SELFREG_PARENT_EMAIL
// of ONE student registered on the stack beforehand (username prefix e2e-selfreg-, quickstart §2 #6/#10). Tests whose
// variables are missing are skipped (OQ F051-9).
import { expect, test, type Page } from '@playwright/test';
import { e2eReady, signIn } from '../support/auth';
import { openOptions, openSelect, pickTenantFilter, spaGoto } from '../support/nav';

const env = (k: string) => process.env[k] ?? '';
const portalReady = !!env('EW_E2E_PORTAL_URL');
const SELF = env('EW_E2E_SELFREG_USERNAME');
const PARENT_EMAIL = env('EW_E2E_SELFREG_PARENT_EMAIL');
const MAILPIT = env('EW_E2E_MAILPIT_URL').replace(/\/+$/, '');
const API = env('EW_E2E_API_URL').replace(/\/+$/, '');
const linksReady = portalReady && !!SELF && !!PARENT_EMAIL && !!MAILPIT && !!API;

const EXPIRED = 'Link đã hết hạn hoặc đã được dùng';
// a well-formed link token (16–128 base64url) that the backend never issued
const UNKNOWN_TOKEN = 'e2e-unknown-token-0123456789abcdef';

/** Records the requests of the page (URL only — bodies may hold a password). */
function recordRequests(page: Page): string[] {
  const urls: string[] = [];
  page.on('request', (r) => urls.push(r.url()));
  return urls;
}

/** The public pages never load a workspace chunk nor a Keycloak page, and never call an API but the public parent routes. */
function expectPublicOnly(urls: string[]) {
  expect(urls.filter((u) => /\/workspaces\//.test(u)), 'workspace chunk loaded').toEqual([]);
  expect(urls.filter((u) => /\/realms\/|keycloak/i.test(u)), 'Keycloak page requested').toEqual([]);
  // the shell's session restore (refreshPortalToken, F051-AC-28: HttpOnly cookie only) is the one other call allowed
  expect(urls.filter((u) => /\/api\/v1\//.test(u) && !/\/api\/v1\/auth\/(parent\/|portal\/token:refresh)/.test(u)), 'other API calls').toEqual([]);
}

interface MailpitSummary {
  ID: string;
  Created: string;
}

/** The newest parent email to EW_E2E_SELFREG_PARENT_EMAIL whose body holds `path`, as a portal-relative link. */
async function parentLink(page: Page, path: string, after: number): Promise<string> {
  let link = '';
  await expect
    .poll(
      async () => {
        const list = await page.request.get(`${MAILPIT}/api/v1/search?query=${encodeURIComponent(`to:"${PARENT_EMAIL}"`)}&limit=20`);
        const msgs = ((await list.json()) as { messages?: MailpitSummary[] }).messages ?? [];
        for (const m of msgs.filter((x) => Date.parse(x.Created) >= after)) {
          const body = (await (await page.request.get(`${MAILPIT}/api/v1/message/${m.ID}`)).json()) as { Text?: string; HTML?: string };
          const found = `${body.Text ?? ''} ${body.HTML ?? ''}`.match(new RegExp(`https?://[^\\s"'<>]+${path}\\?token=[A-Za-z0-9_-]+`));
          if (found) {
            const u = new URL(found[0].replace(/&amp;/g, '&'));
            link = `${u.pathname}${u.search}`;
            return true;
          }
        }
        return false;
      },
      { timeout: 120_000, intervals: [2_000] },
    )
    .toBe(true);
  return link;
}

test.describe('@F135 Trang phụ huynh (công khai)', () => {
  test.skip(!portalReady, 'real stack not configured (EW_E2E_PORTAL_URL) — OQ F051-9');

  test('xác nhận email: link sai hoặc thiếu → hết hạn, token rời thanh địa chỉ, không tải workspace', async ({ page }) => {
    const urls = recordRequests(page);
    await page.goto(`/phu-huynh/xac-nhan?token=${UNKNOWN_TOKEN}`);
    await expect(page.getByText(EXPIRED)).toBeVisible({ timeout: 30_000 });
    expect(new URL(page.url()).search).toBe('');
    expect(urls.filter((u) => /\/api\/v1\/auth\/parent\/email:confirm/.test(u))).toHaveLength(1);
    await page.goto('/phu-huynh/xac-nhan');
    await expect(page.getByText(EXPIRED)).toBeVisible();
    expectPublicOnly(urls);
  });

  test('đặt lại mật khẩu: link sai → form, gửi → hết hạn; không lộ tài khoản nào', async ({ page }) => {
    const urls = recordRequests(page);
    await page.goto(`/phu-huynh/dat-lai-mat-khau?token=${UNKNOWN_TOKEN}`);
    await expect(page.getByLabel('Mật khẩu mới', { exact: true })).toBeVisible({ timeout: 30_000 });
    expect(new URL(page.url()).search).toBe('');
    await page.getByLabel('Mật khẩu mới', { exact: true }).fill('E2e-Mat-khau-2026');
    await page.getByLabel('Nhập lại mật khẩu mới', { exact: true }).fill('E2e-Mat-khau-2026');
    await page.getByRole('button', { name: 'Đặt mật khẩu mới' }).click();
    await expect(page.getByText(EXPIRED)).toBeVisible({ timeout: 30_000 });
    await page.goto('/phu-huynh/dat-lai-mat-khau');
    await expect(page.getByText(EXPIRED)).toBeVisible();
    expectPublicOnly(urls);
  });

  test('link thật trong Mailpit: xác nhận một lần; link đặt lại cấp mật khẩu + mã khôi phục mới', async ({ page }) => {
    test.skip(!linksReady, 'needs EW_E2E_API_URL, EW_E2E_MAILPIT_URL, EW_E2E_SELFREG_USERNAME, EW_E2E_SELFREG_PARENT_EMAIL');
    test.setTimeout(5 * 60_000);
    const urls = recordRequests(page);
    // The confirmation email of the registration (sent by the email-sender job of module identity).
    const confirm = await parentLink(page, '/phu-huynh/xac-nhan', 0);
    await page.goto(confirm);
    // the first open confirms; a later run of the suite finds the link already used (one-time) — both are shown here,
    // the success sentence only on the first open of the link
    const thanks = page.getByText('Cảm ơn phụ huynh đã xác nhận');
    await expect(thanks.or(page.getByText(EXPIRED))).toBeVisible({ timeout: 30_000 });
    test.info().annotations.push({ type: 'confirm', description: (await thanks.isVisible()) ? 'confirmed on this run' : 'link used by an earlier run' });
    expect(new URL(page.url()).search).toBe('');
    await page.goto(confirm); // one-time link
    await expect(page.getByText(EXPIRED)).toBeVisible({ timeout: 30_000 });

    // "Quên mật khẩu? → Gửi link cho phụ huynh" of the game: always 202; the link goes to the confirmed email only.
    const asked = Date.now() - 5_000;
    const r = await page.request.post(`${API}/auth/game/password:parent-link`, {
      headers: { 'Content-Type': 'application/json', 'Accept-Language': 'vi-VN' },
      data: { username: SELF, device_id: crypto.randomUUID() },
    });
    expect(r.status()).toBe(202);
    const reset = await parentLink(page, '/phu-huynh/dat-lai-mat-khau', asked);
    await page.goto(reset);
    await expect(page.getByLabel('Mật khẩu mới', { exact: true })).toBeVisible({ timeout: 30_000 });
    expect(new URL(page.url()).search).toBe('');
    const pw = `E2e-${crypto.randomUUID().slice(0, 12)}-Aa1`;
    await page.getByLabel('Mật khẩu mới', { exact: true }).fill(pw);
    await page.getByLabel('Nhập lại mật khẩu mới', { exact: true }).fill(pw);
    await page.getByRole('button', { name: 'Đặt mật khẩu mới' }).click();
    await expect(page.getByText('Đã đặt mật khẩu mới')).toBeVisible({ timeout: 30_000 });
    await expect(page.getByText(SELF, { exact: true })).toBeVisible();
    await expect(page.getByText(/^[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}$/)).toBeVisible();
    expectPublicOnly(urls);
  });
});

test.describe('@F135 System Admin: học sinh tự đăng ký', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  test('nhãn "Tự đăng ký", bộ lọc nguồn tài khoản, bằng chứng (email che) + audit', async ({ page }) => {
    test.skip(!SELF, 'needs EW_E2E_SELFREG_USERNAME (one student self-registered on this stack)');
    test.setTimeout(4 * 60_000);
    await signIn(page, 'sa.admin');
    const opened = new Date(Date.now() - 60_000).toISOString();
    await spaGoto(page, '/platform-admin/access-control?tab=users');
    await pickTenantFilter(page, /chung|common/i);
    await openSelect(page, 'Nguồn tài khoản');
    await openOptions(page).filter({ hasText: /^Tự đăng ký$/ }).first().click();
    await page.getByLabel('Tìm theo tên đăng nhập, email, họ tên', { exact: true }).fill(SELF);
    await page.keyboard.press('Enter');
    const row = page.locator('tr').filter({ has: page.getByText(SELF, { exact: true }) });
    await expect(row).toBeVisible({ timeout: 30_000 });
    await expect(row.getByText('Tự đăng ký', { exact: true })).toBeVisible();
    // every row of the filtered list is a self-registered account
    const rows = page.locator('tbody tr.ant-table-row');
    const n = await rows.count();
    for (let i = 0; i < n; i++) await expect(rows.nth(i).getByText('Tự đăng ký', { exact: true })).toBeVisible();

    await row.getByRole('button', { name: 'Chi tiết' }).click();
    const evidence = page.getByRole('region', { name: 'Bằng chứng đồng ý của phụ huynh' });
    await expect(evidence).toBeVisible({ timeout: 30_000 });
    await expect(evidence.getByText('2026-11-28', { exact: true })).toBeVisible();
    if (PARENT_EMAIL) {
      await expect(evidence.getByText(/^[^@\s]\*\*\*@[^@\s]\*\*\*\.[a-z.]+$/)).toBeVisible();
      await expect(page.getByText(PARENT_EMAIL)).toHaveCount(0); // never the clear address
    }
    await page.keyboard.press('Escape');

    // F135-AC-32: every view of the evidence is audited (Nhật ký toàn hệ thống, action filter in the URL).
    const to = new Date(Date.now() + 60_000).toISOString();
    await spaGoto(page, `/platform-admin/audit-logs?action=self_registration.evidence_viewed&from=${encodeURIComponent(opened)}&to=${encodeURIComponent(to)}`);
    await expect(page.locator('tbody tr.ant-table-row').filter({ hasText: 'self_registration.evidence_viewed' }).first()).toBeVisible({ timeout: 60_000 });
  });

  test('công tắc self_registration_enabled: tắt có lý do + xác nhận, luôn bật lại', async ({ page }) => {
    test.setTimeout(4 * 60_000);
    await signIn(page, 'sa.admin');
    const card = page.locator('.ant-card').filter({ hasText: 'Học sinh tự đăng ký trong game' });
    const toggle = async (on: boolean, reason: string) => {
      await spaGoto(page, '/platform-admin/system-settings');
      const sw = card.getByRole('switch', { name: 'Cho phép tự đăng ký' });
      await expect(sw).toBeEnabled({ timeout: 30_000 });
      if ((await sw.isChecked()) !== on) await sw.click();
      await card.getByLabel('Lý do').fill(reason);
      await card.getByRole('button', { name: 'Lưu' }).click();
      const dialog = page.getByRole('dialog');
      await dialog.getByRole('button', { name: 'Xác nhận' }).click();
      await expect(page.getByText('Đã lưu.', { exact: true }).first()).toBeVisible({ timeout: 30_000 });
    };
    let turnedOff = false;
    try {
      await toggle(false, 'Kiểm thử E2E F135: tắt tự đăng ký');
      turnedOff = true;
      if (API) {
        // the game reads the switch through the public terms route: enabled = false while it is off
        await expect
          .poll(async () => ((await (await page.request.get(`${API}/auth/game/registration-terms`)).json()) as { enabled?: boolean }).enabled, { timeout: 60_000 })
          .toBe(false);
      }
    } finally {
      // the platform default is always restored, from a fresh sign-in when the session was lost
      if (new URL(page.url()).pathname.startsWith('/login')) await signIn(page, 'sa.admin');
      await toggle(true, 'Kiểm thử E2E F135: bật lại tự đăng ký');
    }
    expect(turnedOff).toBe(true);
    if (API) {
      await expect
        .poll(async () => ((await (await page.request.get(`${API}/auth/game/registration-terms`)).json()) as { enabled?: boolean }).enabled, { timeout: 60_000 })
        .toBe(true);
    }
  });
});
