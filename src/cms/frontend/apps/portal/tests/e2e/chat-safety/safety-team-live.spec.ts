// @F122-live — writes of the Platform Safety Team on the REAL stack (quickstart of specs/122-portal-chat-safety steps 3, 4,
// 15, 16 and specs/136-free-text-nickname step 13), as `sm.antoan` (safety_moderator) now that F012 T058 resolves the case
// tenant (ADR-0108): every write sends `Idempotency-Key`, `If-Match` and `X-Tenant-Id` = tenant of the case (F122-AC-03); a
// stale ETag from another tab is refused and the screen reloads (F122-AC-04); `account_lock` is refused to a moderator who
// is not the shift lead (403, F122-AC-04); a tenant term is published only with a request code (F122-AC-15); a category
// the platform lets tenants toggle is switched off and back on, a locked one cannot be switched (F122-AC-16); the reported
// nickname of a case is reset (F136-AC-19).
// These tests WRITE on the shared stack, so they run only with the ids of cases made for them by the live client runs:
//   EW_E2E_CHAT_CASE_ID      — an open chat-message case of TH Demo A (F119 T032: B reports A's party message)
//   EW_E2E_NICKNAME_CASE_ID  — an open case whose subject is the student to reset (may be the same case; run it first)
//   EW_E2E_TERMS_TENANT      — name of the tenant of steps 15–16 (pgd-demo, e.g. /PGD/)
// plus EW_E2E_PORTAL_URL, EW_E2E_PASSWORD. The term added is a neutral placeholder (R15: no sensitive word in code); the
// toggled category is restored. Sanctions are short (1 minute). No secret is written anywhere (AGENTS R4).
import { expect, test, type Page, type Request } from '@playwright/test';
import { e2eReady, signIn } from '../support/auth';
import { openOptions, openSelect, spaGoto } from '../support/nav';

const CHAT_CASE = process.env.EW_E2E_CHAT_CASE_ID ?? '';
const NICK_CASE = process.env.EW_E2E_NICKNAME_CASE_ID ?? '';
const TERMS_TENANT = process.env.EW_E2E_TERMS_TENANT ?? '';
const CASE_WRITE = /\/admin\/moderation\/cases\/[0-9a-f-]+:(assign|act)$/;
const TAKE = /\/admin\/moderation\/cases\/[0-9a-f-]+:assign$/;

/** Case writes seen by the page: method, path, the three headers of F122-AC-03 and the status. */
function recordWrites(page: Page) {
  const out: { path: string; idem: string; ifMatch: string; tenant: string; status: number }[] = [];
  page.on('requestfinished', async (r: Request) => {
    if (r.method() === 'GET' || !CASE_WRITE.test(new URL(r.url()).pathname)) return;
    const h = await r.allHeaders();
    const res = await r.response();
    out.push({ path: new URL(r.url()).pathname, idem: h['idempotency-key'] ?? '', ifMatch: h['if-match'] ?? '', tenant: h['x-tenant-id'] ?? '', status: res?.status() ?? 0 });
  });
  return out;
}

async function pick(page: Page, label: string, option: string | RegExp) {
  await openSelect(page, label);
  await openOptions(page).filter({ hasText: option }).first().click();
}

/**
 * Opens `caseId` from the queue: an unassigned case is taken from its row first ("Nhận case" → assignModerationCase 200;
 * its content is readable by the assignee only, F121-AC-07), a case already mine is opened by its link.
 */
async function openCase(page: Page, caseId: string) {
  await spaGoto(page, '/live-ops/moderation-cases');
  const link = page.locator(`a[href$="${caseId}"]`);
  await expect(link).toBeVisible({ timeout: 20_000 });
  const take = link.locator('xpath=ancestor::tr[1]').getByRole('button', { name: 'Nhận case', exact: true });
  if (await take.count()) {
    const resp = page.waitForResponse((r) => TAKE.test(new URL(r.url()).pathname));
    await take.click();
    expect((await resp).status()).toBe(200);
  } else {
    await link.click();
  }
  await expect(page.getByText('Xử lý case')).toBeVisible({ timeout: 20_000 });
}

/** One action of the "Xử lý case" form; returns the response of actOnModerationCase. */
async function act(page: Page, action: string, note: string, extra?: (p: Page) => Promise<void>) {
  const form = page.locator('form[id="case_act"], form[name="case_act"]').first();
  await pick(page, 'Thao tác', action);
  if (extra) await extra(page);
  await form.getByLabel('Ghi chú', { exact: true }).fill(note);
  const resp = page.waitForResponse((r) => r.request().method() !== 'GET' && CASE_WRITE.test(new URL(r.url()).pathname));
  await form.getByRole('button', { name: 'Thực hiện', exact: true }).click();
  return resp;
}

test.describe('@F122-live Safety Team ghi trong tenant của case', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  test('steps 3 + 4: take, hide, restrict_text, stale ETag in another tab, account_lock refused, close', async ({ page, context }) => {
    test.skip(!CHAT_CASE, 'EW_E2E_CHAT_CASE_ID not set (case made by the F119 live run)');
    const writes = recordWrites(page);
    await signIn(page, 'sm.antoan');
    await openCase(page, CHAT_CASE);
    // another tab opens the same case now (its ETag goes stale with the first write below)
    const other = await context.newPage();
    await other.goto(page.url());
    if (new URL(other.url()).pathname.startsWith('/login')) {
      await signIn(other, 'sm.antoan');
      await spaGoto(other, `/live-ops/moderation-cases/${CHAT_CASE}`);
    }
    await expect(other.getByText('Xử lý case')).toBeVisible({ timeout: 20_000 });

    // "Ẩn tin" needs a message in the evidence of the case (a nickname case has none: the step is noted, not faked)
    await pick(page, 'Thao tác', 'Ẩn tin');
    if (await page.getByRole('combobox', { name: 'Tin nhắn', exact: true }).count()) {
      const hide = await act(page, 'Ẩn tin', 'E2E F122 bước 3: ẩn tin', async (p) => {
        await openSelect(p, 'Tin nhắn');
        await openOptions(p).first().click();
      });
      expect(hide.status()).toBe(200);
    } else {
      test.info().annotations.push({ type: 'not-run', description: 'remove_message: the case has no message evidence' });
    }
    const restrict = await act(page, 'Hạn chế', 'E2E F122 bước 3: chỉ quick message 1 phút', async (p) => {
      await pick(p, 'Biện pháp', 'Chỉ quick message');
      await p.getByLabel('Thời hạn (phút)', { exact: true }).fill('1');
    });
    expect(restrict.status()).toBe(200);

    // step 4: the other tab acts with its stale ETag → 412, reloaded with the message of F122-AC-04
    const staleForm = other.locator('form[id="case_act"], form[name="case_act"]').first();
    await staleForm.getByLabel('Ghi chú', { exact: true }).fill('E2E F122 bước 4: ETag cũ');
    const stale = other.waitForResponse((r) => r.request().method() !== 'GET' && CASE_WRITE.test(new URL(r.url()).pathname));
    await staleForm.getByRole('button', { name: 'Thực hiện', exact: true }).click();
    expect((await stale).status()).toBe(412);
    await expect(other.getByText('Case đã được người khác thay đổi — đã tải lại. Kiểm tra rồi thao tác lại.')).toBeVisible();
    await other.close();

    // step 4: account_lock needs the shift lead — sm.antoan is refused (403 with its message + trace id)
    const form = page.locator('form[id="case_act"], form[name="case_act"]').first();
    await pick(page, 'Thao tác', 'Hạn chế');
    await pick(page, 'Biện pháp', 'Khóa tài khoản');
    await page.getByLabel('Thời hạn (phút)', { exact: true }).fill('1');
    await form.getByLabel('Ghi chú', { exact: true }).fill('E2E F122 bước 4: khóa tài khoản (phải bị từ chối)');
    await form.getByRole('button', { name: 'Thực hiện', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: 'Xác nhận khóa tài khoản' });
    await dialog.getByRole('checkbox').check();
    const lock = page.waitForResponse((r) => r.request().method() !== 'GET' && CASE_WRITE.test(new URL(r.url()).pathname));
    await dialog.getByRole('button', { name: 'Khóa tài khoản', exact: true }).click();
    expect((await lock).status()).toBe(403);
    await expect(page.getByRole('alert').filter({ hasText: /Mã truy vết: [0-9a-f]{32}/ }).first()).toBeVisible();

    const close = await act(page, 'Đóng case', 'E2E F122 bước 3: đã xử lý');
    expect(close.status()).toBe(200);
    await expect.poll(() => writes.filter((w) => w.status === 200).length).toBeGreaterThanOrEqual(2); // restrict + close (+ take)
    const ok = writes.filter((w) => w.status === 200);
    expect(ok.every((w) => w.tenant === ok[0]!.tenant)).toBe(true);
    for (const w of writes) {
      expect(w.idem, `${w.path} Idempotency-Key`).not.toBe('');
      if (w.path.endsWith(':act')) expect(w.ifMatch, `${w.path} If-Match`).not.toBe('');
      expect(w.tenant, `${w.path} X-Tenant-Id`).toMatch(/^[0-9a-f-]{36}$/);
    }
    expect(new Set(writes.map((w) => w.tenant)).size).toBe(1);
  });

  test('F136 step 13: the moderator resets the reported nickname of the case', async ({ page }) => {
    test.skip(!NICK_CASE, 'EW_E2E_NICKNAME_CASE_ID not set (case made by the F136 report)');
    const writes = recordWrites(page);
    await signIn(page, 'sm.antoan');
    await openCase(page, NICK_CASE);
    const card = page.getByTestId('case-nickname-action');
    await card.getByLabel('Ghi chú đặt lại nickname', { exact: true }).fill('E2E F136 bước 13: nickname không phù hợp');
    const reset = page.waitForResponse((r) => r.request().method() !== 'GET' && CASE_WRITE.test(new URL(r.url()).pathname));
    await card.getByRole('button', { name: 'Đặt lại nickname', exact: true }).click();
    expect((await reset).status()).toBe(200);
    await expect(page.getByText('Đã đặt lại nickname. Học sinh sẽ chọn tên mới khi vào game.')).toBeVisible();
    for (const w of writes) {
      expect(w.idem).not.toBe('');
      expect(w.tenant).toMatch(/^[0-9a-f-]{36}$/);
    }
  });

  test('steps 15 + 16: tenant term published only with a request code; category toggles', async ({ page }) => {
    test.skip(!TERMS_TENANT, 'EW_E2E_TERMS_TENANT not set');
    const tenantHeaders: string[] = [];
    page.on('request', (r) => {
      if (r.method() !== 'GET' && /\/admin\/chat\/tenant-(terms|categories)/.test(new URL(r.url()).pathname)) tenantHeaders.push(r.headers()['x-tenant-id'] ?? '');
    });
    await signIn(page, 'sm.antoan');
    await spaGoto(page, '/live-ops/tenant-terms');
    await pick(page, 'Lọc tenant', new RegExp(TERMS_TENANT));
    await page.keyboard.press('Escape');
    await expect(page.getByRole('tab', { name: 'Từ', exact: true })).toBeVisible();
    // step 15: a neutral placeholder term (R15), then publish without / with the request code
    const placeholder = `zz e2e placeholder ${Date.now().toString(36)}`;
    await page.getByRole('button', { name: 'Thêm từ', exact: true }).click();
    const add = page.getByRole('dialog', { name: 'Thêm từ' });
    await openSelect(page, 'Nhóm từ');
    await openOptions(page).first().click();
    await add.getByLabel('Từ / cụm từ', { exact: true }).fill(placeholder);
    const created = page.waitForResponse((r) => r.request().method() === 'POST' && /\/admin\/chat\/tenant-terms$/.test(new URL(r.url()).pathname));
    await add.getByRole('button', { name: 'Lưu', exact: true }).click();
    expect((await created).status()).toBeLessThan(300);
    await page.getByRole('button', { name: 'Publish', exact: true }).click();
    const pub = page.getByRole('dialog', { name: 'Publish danh mục' });
    await pub.getByLabel('Tóm tắt thay đổi', { exact: true }).fill('E2E F122 bước 15: thêm từ bổ sung');
    await pub.getByRole('button', { name: 'Publish', exact: true }).click();
    await expect(pub.getByText('Tóm tắt phải có mã yêu cầu của tenant (YC-…).')).toBeVisible();
    await pub.getByLabel('Tóm tắt thay đổi', { exact: true }).fill('E2E F122 bước 15: thêm từ bổ sung YC-E2E-015');
    const published = page.waitForResponse((r) => r.request().method() === 'POST' && /tenant-terms:publish$/.test(new URL(r.url()).pathname));
    await pub.getByRole('button', { name: 'Publish', exact: true }).click();
    expect((await published).status()).toBeLessThan(300);
    // step 16: allow_tenant_toggle = true → off then back on (restored); false → the switch is locked
    await page.getByRole('tab', { name: 'Nhóm từ', exact: true }).click();
    const free = page.getByRole('switch', { name: 'Bật/tắt Chính trị, tôn giáo', exact: true });
    const wasOn = (await free.getAttribute('aria-checked')) === 'true';
    for (const reason of ['E2E F122 bước 16: tạm đổi theo yêu cầu YC-E2E-016', 'E2E F122 bước 16: khôi phục như trước']) {
      await free.click();
      const dlg = page.getByRole('dialog');
      await dlg.getByLabel('Lý do', { exact: true }).fill(reason);
      const toggled = page.waitForResponse((r) => r.request().method() !== 'GET' && /tenant-categories\/[^/]+:toggle$/.test(new URL(r.url()).pathname));
      await dlg.getByRole('button', { name: 'Xác nhận', exact: true }).click();
      expect((await toggled).status()).toBeLessThan(300);
      await expect(dlg).toBeHidden();
    }
    await expect(free).toHaveAttribute('aria-checked', String(wasOn));
    await expect(page.getByRole('switch', { name: 'Bật/tắt Từ thô tục', exact: true })).toBeDisabled();
    await expect(page.getByText('Platform không cho tenant bật/tắt nhóm này').first()).toBeVisible();
    expect(tenantHeaders.length).toBeGreaterThanOrEqual(4);
    expect(new Set(tenantHeaders).size).toBe(1);
  });
});
