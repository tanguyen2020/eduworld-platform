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
// The describe "quickstart T050" at the end runs every other step of the quickstart (live run 2026-12-03, see there).
// After an interrupted switch run (TH Demo A left with a step off): EW_E2E_SWITCH_RESTORE=1 --grep "switches \(cleanup\)"
// rejects the pending E2E requests and turns every step of TH Demo A back on (verified on the screen).
import { randomUUID } from 'node:crypto';
import { expect, request as pwRequest, test, type APIRequestContext, type APIResponse, type Browser, type BrowserContext, type Page, type Request } from '@playwright/test';
import { uuidv7 } from '../../../src/shared/api/ids';
import { e2eReady, signIn } from '../support/auth';
import { flagRow, holdPermissions, readFlag, setFlag, type FlagState, type FlagTarget } from '../support/featureFlags';
import { openOptions, openSelect, spaGoto } from '../support/nav';
import { apiPath, recordNetwork, type NetworkLog } from '../support/network';
import { enterTenant, openSession, type Session } from '../support/session';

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
    await page.getByRole('button', { name: 'Xuất bản', exact: true }).click();
    const pub = page.getByRole('dialog', { name: 'Xuất bản danh mục' });
    await pub.getByLabel('Tóm tắt thay đổi', { exact: true }).fill('E2E F122 bước 15: thêm từ bổ sung');
    await pub.getByRole('button', { name: 'Xuất bản', exact: true }).click();
    await expect(pub.getByText('Tóm tắt phải có mã yêu cầu của tenant (YC-…).')).toBeVisible();
    await pub.getByLabel('Tóm tắt thay đổi', { exact: true }).fill('E2E F122 bước 15: thêm từ bổ sung YC-E2E-015');
    const published = page.waitForResponse((r) => r.request().method() === 'POST' && /tenant-terms:publish$/.test(new URL(r.url()).pathname));
    await pub.getByRole('button', { name: 'Xuất bản', exact: true }).click();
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

// ── Quickstart T050, every other step (live run 2026-12-03) ─────────────────────────────────────────────────────────────
// Each account signs in at most once per run (support/session.ts keeps its cookies). Writes on the shared stack are
// limited to: one school notification on an open case of TH Demo A (step 5, once — skipped when the case already has
// one) and its acknowledgement (step 19); a placeholder platform term added then soft deleted and a publish whose content
// equals the published catalogue (steps 7–8, skipped when someone else has drafts); moderation switch requests of TH Demo A
// (steps 11, 27), turned back on and verified in `finally`; the chat policy of school DEMOA1 (steps 21, 22, 28) put back
// to the inherited values; the platform default of `menu.live_ops.tenant_terms` (step 29) put back to its first value.
// Step 25 (internal gateway down) is SIMULATED with a Playwright route that drops `/__internal` (UI evidence only).

const TH_DEMO_A = /TH Demo A|th-demo-a/;
const LIVE_OPS_CHUNK = /\/src\/workspaces\/live-ops\/index\.tsx$|\/assets\/workspace-live-ops-[^/]*\.js$/;
const PLATFORM_CHUNK = /\/src\/workspaces\/platform-admin\/index\.tsx$|\/assets\/workspace-platform-admin-[^/]*\.js$/;
const FORBIDDEN = 'Không có quyền truy cập';

/** First API response whose path matches `re` (any method unless given). */
function apiResponse(page: Page, re: RegExp, method?: string, timeout = 60_000) {
  return page.waitForResponse((r) => re.test(new URL(r.url()).pathname) && (!method || r.request().method() === method), { timeout });
}

type ModerationStatusBody = { disabled_steps: string[]; enabled_all: boolean; expires_at?: string | null };

/** Reloads `page` and returns getTenantModerationStatus of that boot — the school banner renders from it (useModerationStatus). */
async function reloadModerationStatus(page: Page): Promise<ModerationStatusBody> {
  const status = apiResponse(page, /\/tenant\/chat\/moderation-status$/, 'GET', 90_000);
  await page.reload();
  const res = await status;
  expect(res.status()).toBe(200);
  return (await res.json()) as ModerationStatusBody;
}

/** True when the status turns no step off (or its expiry lapsed, which the banner also hides — bannerLevels). */
const moderationAllOn = (s: ModerationStatusBody) =>
  (s.disabled_steps.length === 0 && s.enabled_all) || (!!s.expires_at && Date.parse(s.expires_at) <= Date.now());

async function withSession<T>(browser: Browser, user: string, fn: (s: Session) => Promise<T>, onContext?: (c: BrowserContext) => void | Promise<void>): Promise<T> {
  const s = await openSession(browser, user, onContext);
  try {
    return await fn(s);
  } finally {
    await s.close();
  }
}

/** putChatPolicy / getChatPolicy of a school level. */
const SCHOOL_POLICY = /\/tenant\/chat-policies\/school\/[^/]+$/;

/** Rows of the table of the active tab (or of the page when there is no tab). */
const tableRows = (page: Page) => page.locator('.ant-table-tbody tr.ant-table-row:visible');

/** Progress line of a long live test (stdout of the list reporter), so a stall shows where it is. */
const started = Date.now();
const mark = (label: string) => process.stdout.write(`[T050 +${Math.round((Date.now() - started) / 1000)}s] ${label}\n`);

test.describe('@F122-live quickstart T050 (các bước còn lại)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ timeout: 15 * 60_000 });
  test.use({ actionTimeout: 45_000, navigationTimeout: 90_000 });

  test('steps 1, 2, 9: queue of the Safety Moderator, case evidence, read-only catalogue, switches 403', async ({ browser }) => {
    let net!: NetworkLog;
    const consoleLines: string[] = [];
    await withSession(
      browser,
      'sm.antoan',
      async ({ page }) => {
        await spaGoto(page, '/live-ops/moderation-cases');
        const nav = page.getByRole('navigation', { name: 'Menu điều hướng' });
        await expect(page.getByRole('columnheader', { name: 'Tenant', exact: true })).toBeVisible({ timeout: 60_000 });
        await expect(page.getByRole('columnheader', { name: 'Hạn xử lý', exact: true })).toBeVisible();
        // only the Kiểm duyệt menus (F122-AC-24) — no Live dashboard / Game Analytics; F143 sidebar: "Trang chủ" then the
        // "Kiểm duyệt" group title (both menuitems), then its menus
        await expect(nav.getByRole('menuitem')).toHaveText(['Trang chủ', 'Kiểm duyệt', 'Hàng đợi case kiểm duyệt', 'Biện pháp xử lý', 'Từ bổ sung của tenant']);
        // step 1: tenant filter from listModerationCaseTenants (never listTenants), p1 of two tenants
        await openSelect(page, 'Lọc tenant');
        await expect(openOptions(page).first()).toBeVisible();
        const names = (await openOptions(page).allTextContents()).map((x) => x.trim());
        expect(names.length).toBeGreaterThanOrEqual(2);
        for (const n of names.slice(0, 2)) await openOptions(page).filter({ hasText: n }).first().click();
        await page.keyboard.press('Escape');
        const p1 = page.waitForResponse((r) => /\/admin\/moderation\/cases$/.test(new URL(r.url()).pathname) && new URL(r.url()).searchParams.get('severity') === 'p1');
        await pick(page, 'Mức', 'Nghiêm trọng (p1)');
        const p1Url = new URL((await p1).url());
        const tenantParams = [...p1Url.searchParams.entries()].filter(([k]) => k.startsWith('tenant_ids')).flatMap(([, v]) => v.split(','));
        expect(tenantParams.length).toBe(2);
        const rows = tableRows(page);
        await expect(rows.first()).toBeVisible({ timeout: 30_000 });
        for (const txt of await rows.allTextContents()) expect(txt).toContain('Nghiêm trọng (p1)');
        expect(net.api().some((r) => apiPath(r) === '/admin/moderation/case-tenants')).toBe(true);
        expect(net.api().some((r) => apiPath(r) === '/admin/tenants')).toBe(false);
        test.info().annotations.push({ type: 'step-1', description: `tenants in the filter: ${names.join(', ')}; p1 rows: ${await rows.count()}` });

        // step 2: open a p1 case of mine — evidence (original, revision), history, search inside the case only
        await rows.first().getByRole('link', { name: 'Mở', exact: true }).click();
        await expect(page.getByText('Bằng chứng', { exact: true })).toBeVisible({ timeout: 30_000 });
        await expect(page.getByText('Nội dung gốc').first()).toBeVisible({ timeout: 30_000 });
        await expect(page.getByText('Bản sửa').first()).toBeVisible();
        await expect(page.getByText('Lịch sử thao tác', { exact: true })).toBeVisible();
        await expect(page.getByRole('searchbox')).toHaveCount(1);
        const search = page.waitForResponse((r) => /\/admin\/moderation\/cases\/[^/]+\/messages$/.test(new URL(r.url()).pathname) && new URL(r.url()).searchParams.get('q') === 'Hẹn');
        await page.getByRole('searchbox', { name: 'Tìm trong case này' }).fill('Hẹn');
        await page.getByRole('searchbox', { name: 'Tìm trong case này' }).press('Enter');
        expect((await search).status()).toBe(200);

        // step 9: catalogue read only (D, T062) — no term text in storage or console; switches → 403
        await spaGoto(page, '/platform-admin/chat-safety');
        await page.getByRole('tab', { name: 'Từ', exact: true }).click({ timeout: 60_000 });
        const termsPane = page.locator('.ant-tabs-tabpane-active');
        await expect(termsPane.locator('.ant-table-tbody tr:not(.ant-table-measure-row)').first()).toBeVisible({ timeout: 30_000 });
        for (const b of ['Thêm từ', 'Thêm nhóm từ', 'Xuất bản', 'Xóa', 'Sửa']) await expect(page.getByRole('button', { name: b, exact: true })).toHaveCount(0);
        const terms = (await termsPane.locator('.ant-table-tbody tr.ant-table-row td:first-child').allTextContents()).map((x) => x.trim()).filter(Boolean);
        const stored = await page.evaluate(() => JSON.stringify({ ...window.localStorage }) + JSON.stringify({ ...window.sessionStorage }));
        for (const term of terms) {
          expect(stored.includes(term), 'term in browser storage').toBe(false);
          expect(consoleLines.some((l) => l.includes(term)), 'term in console').toBe(false);
        }
        test.info().annotations.push({ type: 'step-9', description: `${terms.length} terms of the first page checked against storage and console` });
        await spaGoto(page, '/platform-admin/moderation-switches');
        await expect(page.getByText(FORBIDDEN)).toBeVisible({ timeout: 60_000 });
      },
      (c) => {
        net = recordNetwork(c);
        c.on('console', (m) => consoleLines.push(m.text()));
      },
    );
  });

  test('steps 5, 6: notify the school of a TH Demo A case; common tenant case has no button; platform notifications', async ({ browser }) => {
    await withSession(browser, 'sm.antoan', async ({ page }) => {
      await spaGoto(page, '/live-ops/moderation-cases');
      const rows = tableRows(page);
      await expect(rows.first()).toBeVisible({ timeout: 60_000 });
      // an open (not closed) case of TH Demo A
      const open = rows.filter({ hasText: TH_DEMO_A }).filter({ hasNotText: 'Đã đóng' }).first();
      test.skip(!(await open.count()), 'no open case of TH Demo A on the stack');
      await open.getByRole('link', { name: 'Mở', exact: true }).click();
      await expect(page.getByText('Xử lý case')).toBeVisible({ timeout: 30_000 });
      const notifications = page.locator('.ant-card').filter({ has: page.getByText('Thông báo nhà trường', { exact: true }) });
      const already = (await notifications.locator('.ant-list-item').count()) > 0;
      await page.getByRole('button', { name: 'Gửi thông báo trường', exact: true }).click();
      const drawer = page.getByRole('dialog', { name: 'Gửi thông báo nhà trường' });
      await expect(drawer.getByText('Chọn trường trước.')).toBeVisible();
      await openSelect(page, 'Trường nhận thông báo');
      expect(await openOptions(page).count()).toBeGreaterThanOrEqual(1);
      await openOptions(page).first().click();
      const students = drawer.getByRole('checkbox');
      await expect(students.first()).toBeVisible({ timeout: 15_000 });
      expect(await students.count()).toBeLessThanOrEqual(20);
      if (already) {
        test.info().annotations.push({ type: 'step-5', description: 'the case already has a school notification: not sent again' });
        await page.keyboard.press('Escape');
        await expect(drawer).toBeHidden();
      } else {
        await students.first().check();
        const summary = drawer.getByLabel('Tóm tắt cho nhà trường');
        await expect(summary).toHaveAttribute('maxlength', '1000');
        await summary.fill('Vụ việc: nickname không phù hợp (E2E F122 bước 5). Biện pháp đã áp dụng: đặt lại nickname. Đề nghị nhà trường nhắc nhở học sinh.');
        const sent = apiResponse(page, /\/admin\/moderation\/cases\/[^/]+:notify-school$/, 'POST');
        await drawer.getByRole('button', { name: 'Gửi thông báo', exact: true }).click();
        const res = await sent;
        expect(res.status()).toBeLessThan(300);
        const h = await res.request().allHeaders();
        expect(h['idempotency-key']).toMatch(/^[0-9a-f-]{36}$/);
        expect(h['x-tenant-id']).toMatch(/^[0-9a-f-]{36}$/);
        await expect(notifications.locator('.ant-list-item').first()).toBeVisible({ timeout: 30_000 });
      }
      // a case of the common tenant: no notify button, "liên hệ trực tiếp"
      await spaGoto(page, '/live-ops/moderation-cases');
      await rows.filter({ hasText: 'EduWorld chung' }).first().getByRole('link', { name: 'Mở', exact: true }).click({ timeout: 60_000 });
      await expect(page.getByText(/Safety Team liên hệ trực tiếp/)).toBeVisible({ timeout: 30_000 });
      await expect(page.getByRole('button', { name: 'Gửi thông báo trường' })).toHaveCount(0);
      // step 6: platform view of the school notifications, overdue / acknowledged filters
      await spaGoto(page, '/live-ops/moderation-cases');
      await page.getByRole('tab', { name: 'Thông báo nhà trường', exact: true }).click({ timeout: 60_000 });
      const pane = page.locator('.ant-tabs-tabpane-active');
      for (const col of ['Tenant', 'Gửi lúc', 'Hạn xác nhận', 'Kết quả liên hệ']) await expect(pane.getByRole('columnheader', { name: col, exact: true })).toBeVisible({ timeout: 30_000 });
      const overdue = page.waitForResponse((r) => /school-notifications/.test(r.url()) && new URL(r.url()).searchParams.get('overdue') === 'true');
      await pick(page, 'Trạng thái', 'Quá hạn');
      expect((await overdue).status()).toBe(200);
      const acked = page.waitForResponse((r) => /school-notifications/.test(r.url()) && new URL(r.url()).searchParams.get('acknowledged') === 'true');
      await pick(page, 'Trạng thái', 'Đã xác nhận');
      expect((await acked).status()).toBe(200);
      await pick(page, 'Trạng thái', 'Tất cả');
      await expect(tableRows(page).filter({ hasText: TH_DEMO_A }).first()).toBeVisible({ timeout: 30_000 });
    });
  });

  test('steps 18, 19, 20: the school sees it (phone too) and acknowledges once — 409 the second time', async ({ browser }) => {
    let net!: NetworkLog;
    await withSession(
      browser,
      'ad.truong.a',
      async ({ page, context }) => {
        // the list of the screen (default: waiting for acknowledgement, last 30 days → created_from); the menu badge
        // query of the shell has no created_from. The rows are waited for from its answer (the empty state is a page
        // template of F144, not antd Empty).
        const listed = page.waitForResponse(
          (r) => new URL(r.url()).pathname.endsWith('/tenant/safety/school-notifications') && new URL(r.url()).searchParams.has('created_from'),
          { timeout: 60_000 },
        );
        await spaGoto(page, '/school-lms/safety-notifications');
        const res = await listed;
        expect(res.status()).toBe(200);
        const waiting = ((await res.json()) as { data: unknown[] }).data.length;
        const rows = tableRows(page);
        expect(net.api().some((r) => apiPath(r) === '/tenant/safety/school-notifications' && r.queryNames.includes('created_from'))).toBe(true);
        test.skip(!waiting, 'no notification waiting for acknowledgement (step 5 sends one; acknowledged on an earlier run)');
        await expect(rows.first()).toBeVisible({ timeout: 30_000 });
        await expect(page.getByTestId('safety-notifications-badge')).toBeVisible();
        await expect(page.getByText('Thông báo không chứa nội dung chat của học sinh.')).toBeVisible();
        const title = ((await rows.first().getByRole('link').first().textContent()) ?? '').trim();
        // step 20: 390 px → cards (no table) and a detail page with the confirm button
        await page.setViewportSize({ width: 390, height: 844 });
        await expect(page.getByTestId('responsive-cards')).toBeVisible({ timeout: 15_000 });
        await expect(page.getByRole('columnheader')).toHaveCount(0);
        await page.getByRole('link', { name: title }).first().click();
        await expect(page.getByTestId('notification-detail')).toBeVisible({ timeout: 30_000 });
        await expect(page.getByRole('button', { name: 'Xác nhận đã liên hệ phụ huynh' })).toBeVisible();
        await page.setViewportSize({ width: 1280, height: 900 });
        const detailUrl = new URL(page.url()).pathname;
        // step 18 (T071): module chat fills students[].grade_level from its ref.students projection (live student of the
        // school); display_name stays optional (resolved by the portal via identity — not available yet, the id is shown)
        await expect(page.getByTestId('notification-detail').getByText(/Khối \d/).first()).toBeVisible({ timeout: 30_000 });
        // step 19: a second tab opens the same notification, the first acknowledges, the second gets 409
        const other = await context.newPage();
        await other.goto(detailUrl);
        await expect(other.getByRole('button', { name: 'Xác nhận đã liên hệ phụ huynh' })).toBeVisible({ timeout: 60_000 });
        await page.getByRole('button', { name: 'Xác nhận đã liên hệ phụ huynh' }).click();
        await expect(page.getByText('Chọn kết quả liên hệ.')).toBeVisible();
        await page.getByLabel('Không cần liên hệ', { exact: true }).check();
        await expect(page.getByLabel('Ghi chú liên hệ')).toHaveAttribute('maxlength', '500');
        await page.getByLabel('Ghi chú liên hệ').fill('E2E F122 bước 19: kiểm thử, không cần liên hệ');
        const ack = apiResponse(page, /\/school-notifications\/[^/]+:acknowledge$/, 'POST');
        await page.getByRole('button', { name: 'Xác nhận đã liên hệ phụ huynh' }).click();
        const ackRes = await ack;
        expect(ackRes.status()).toBeLessThan(300);
        expect((await ackRes.request().allHeaders())['idempotency-key']).toMatch(/^[0-9a-f-]{36}$/);
        await expect(page.getByText('Đã xác nhận.')).toBeVisible({ timeout: 30_000 });
        await other.getByLabel('Đã liên hệ phụ huynh', { exact: true }).check();
        const again = apiResponse(other, /\/school-notifications\/[^/]+:acknowledge$/, 'POST');
        await other.getByRole('button', { name: 'Xác nhận đã liên hệ phụ huynh' }).click();
        expect((await again).status()).toBe(409);
        await expect(other.getByText('Thông báo đã được xác nhận. Đã tải lại.').or(other.getByText('Đã xác nhận.')).first()).toBeVisible({ timeout: 30_000 });
        await other.close();
      },
      (c) => {
        net = recordNetwork(c);
      },
    );
  });

  test('step 18 (T071): the grade (Khối) of the students of the school in the list and the detail — read only', async ({ browser }) => {
    await withSession(browser, 'ad.truong.a', async ({ page }) => {
      await spaGoto(page, '/school-lms/safety-notifications');
      await expect(page.getByRole('combobox', { name: 'Trạng thái', exact: true })).toBeVisible({ timeout: 60_000 });
      // "Tất cả" sends no acknowledged filter (the first load asks for the pending ones only)
      const listed = page.waitForResponse(
        (r) => /\/tenant\/safety\/school-notifications$/.test(new URL(r.url()).pathname) && !new URL(r.url()).searchParams.has('acknowledged'),
        { timeout: 60_000 },
      );
      await pick(page, 'Trạng thái', 'Tất cả');
      const res = await listed;
      expect(res.status()).toBe(200);
      const body = (await res.json()) as { data: { students?: { student_id: string; grade_level?: number; role: string }[] }[] };
      test.skip(!body.data.length, 'no notification of the school in the last 30 days');
      const students = body.data.flatMap((n) => n.students ?? []);
      expect(students.some((s) => Number.isInteger(s.grade_level) && s.grade_level! >= 1 && s.grade_level! <= 9), JSON.stringify(students)).toBe(true);
      expect(JSON.stringify(body)).not.toMatch(/"body"|class_name|school_name/);
      const row = tableRows(page).filter({ hasText: /\(Khối \d\)/ }).first();
      await expect(row).toBeVisible({ timeout: 30_000 });
      await row.getByRole('link').first().click();
      await expect(page.getByTestId('notification-detail').getByText(/Khối \d/).first()).toBeVisible({ timeout: 30_000 });
      test.info().annotations.push({ type: 'step-18', description: `grades: ${students.map((s) => `${s.role}:${s.grade_level ?? '-'}`).join(', ')}` });
    });
  });

  test('steps 7, 8: platform catalogue — filters in SQL, placeholder added then soft deleted, test text, publish', async ({ browser }) => {
    await withSession(browser, 'sa.admin', async ({ page }) => {
      await spaGoto(page, '/platform-admin/chat-safety');
      await page.getByRole('tab', { name: 'Từ', exact: true }).click({ timeout: 60_000 });
      const pane = page.locator('.ant-tabs-tabpane-active');
      const termsReq = (pred: (q: URLSearchParams) => boolean) =>
        page.waitForResponse((r) => /\/admin\/chat\/sensitive-terms$/.test(new URL(r.url()).pathname) && r.request().method() === 'GET' && pred(new URL(r.url()).searchParams));
      // drafts of anyone before this run (a publish would ship them)
      let req = termsReq((q) => q.get('status') === 'draft');
      await pick(page, 'Trạng thái', 'Bản nháp');
      const drafts = await req;
      expect(drafts.status()).toBe(200);
      // the table shows this page of drafts: count from the response, then wait until the rows are rendered
      const foreignDrafts = ((await drafts.json()) as { data: unknown[] }).data.length;
      await expect(pane.locator('.ant-table-tbody tr.ant-table-row')).toHaveCount(foreignDrafts);
      req = termsReq((q) => q.get('status') === 'draft' && q.get('locale') === 'en');
      await pick(page, 'Ngôn ngữ', 'en');
      expect((await req).status()).toBe(200);
      req = termsReq((q) => q.get('status') === 'draft' && q.get('locale') === 'en' && q.get('match_type') === 'word');
      await pick(page, 'Kiểu khớp', 'Từ');
      expect((await req).status()).toBe(200);
      // step 7: add a neutral placeholder (R15), validation first
      const placeholder = `zz e2e placeholder ${Date.now().toString(36)}`;
      await page.getByRole('button', { name: 'Thêm từ', exact: true }).click();
      const add = page.getByRole('dialog', { name: 'Thêm từ' });
      await add.getByRole('button', { name: 'Lưu', exact: true }).click();
      await expect(add.getByText('Chọn nhóm từ.')).toBeVisible();
      await expect(add.getByLabel('Từ / cụm từ', { exact: true })).toHaveAttribute('maxlength', '200');
      await add.getByRole('combobox', { name: 'Nhóm từ', exact: true }).click({ force: true });
      await openOptions(page).first().click();
      await add.getByLabel('Từ / cụm từ', { exact: true }).fill(placeholder);
      await add.getByRole('combobox', { name: 'Ngôn ngữ', exact: true }).click({ force: true });
      await openOptions(page).filter({ hasText: /^en$/ }).first().click();
      const created = apiResponse(page, /\/admin\/chat\/sensitive-terms$/, 'POST');
      await add.getByRole('button', { name: 'Lưu', exact: true }).click();
      expect((await created).status()).toBeLessThan(300);
      const row = pane.locator('tr').filter({ hasText: placeholder });
      await expect(row).toBeVisible({ timeout: 30_000 });
      await row.getByRole('button', { name: 'Xóa', exact: true }).click();
      const confirm = page.getByRole('dialog').filter({ hasText: 'Xóa từ này? (xóa mềm)' });
      const deleted = apiResponse(page, /\/admin\/chat\/sensitive-terms\/[^/]+$/, 'DELETE');
      await confirm.getByRole('button', { name: 'Xóa', exact: true }).click();
      expect((await deleted).status()).toBeLessThan(300);
      await expect(row).toHaveCount(0, { timeout: 30_000 });
      // step 8: test a text → decision (+ masked text when masked)
      await page.getByRole('tab', { name: 'Thử chuỗi', exact: true }).click();
      await page.getByLabel('Chuỗi cần thử').fill('xin chào các bạn, hẹn gặp lại');
      const tested = apiResponse(page, /sensitive-terms:test$/, 'POST');
      await page.locator('.ant-tabs-tabpane-active').getByRole('button', { name: 'Thử chuỗi', exact: true }).click();
      expect((await tested).status()).toBe(200);
      const result = page.getByRole('region', { name: 'Kết quả thử chuỗi' });
      await expect(result.getByText('Quyết định')).toBeVisible();
      await expect(result.locator('[data-decision]')).toBeVisible();
      // publish: summary required, then the version list with the regression figures
      await page.getByRole('tab', { name: 'Phiên bản', exact: true }).click();
      const versions = page.locator('.ant-tabs-tabpane-active');
      for (const col of ['Recall', 'Tỉ lệ chặn nhầm']) await expect(versions.getByRole('columnheader', { name: col, exact: true })).toBeVisible({ timeout: 30_000 });
      if (foreignDrafts > 0) {
        test.info().annotations.push({ type: 'step-8', description: `publish not run: ${foreignDrafts} draft term(s) of someone else would ship` });
        return;
      }
      const before = await versions.locator('.ant-table-tbody tr.ant-table-row').count();
      await versions.getByRole('button', { name: 'Xuất bản', exact: true }).click();
      const dlg = page.getByRole('dialog', { name: 'Xuất bản danh mục' });
      await dlg.getByRole('button', { name: 'Xuất bản', exact: true }).click();
      await expect(dlg.locator('.ant-form-item-explain-error').first()).toBeVisible();
      await dlg.getByLabel('Tóm tắt thay đổi', { exact: true }).fill('E2E F122 bước 8: publish kiểm thử, nội dung không đổi');
      const published = apiResponse(page, /:publish$/, 'POST');
      await dlg.getByRole('button', { name: 'Xuất bản', exact: true }).click();
      expect((await published).status()).toBeLessThan(300);
      await expect.poll(() => versions.locator('.ant-table-tbody tr.ant-table-row').count(), { timeout: 30_000 }).toBeGreaterThan(before);
    });
  });
});

/** Switch of `step` on the TH Demo A row of the switches table (aria-label "<step> — <tenant name>"). */
const tenantSwitch = (page: Page, step: string) => page.getByRole('switch', { name: new RegExp(`^${step} — (TH Demo A|th-demo-a)$`) });
const SWITCH_WRITE = /\/admin\/chat\/moderation-switches$/;
const SWITCHES = '/platform-admin/moderation-switches';

/** Opens the switches screen of a System Admin filtered on TH Demo A (topbar filter). */
async function openSwitches(page: Page) {
  await spaGoto(page, SWITCHES);
  await expect(page.getByRole('heading', { level: 1, name: 'Công tắc kiểm duyệt' })).toBeVisible({ timeout: 60_000 });
  // a router move to the same screen keeps its tab: back on "Công tắc" (else the history tab of step 12 hides the rows
  // and a teardown would toggle the topbar filter off instead of on)
  await page.getByRole('tab', { name: 'Công tắc', exact: true }).click();
  // the topbar filter is kept by the session (a second click on the option would clear it): pick it only when the row is not there
  const filtered = await tenantSwitch(page, 'Lọc spam').waitFor({ timeout: 15_000 }).then(() => true, () => false);
  if (!filtered) {
    // the topbar filter (the screen repeats it above the table; both hold the same selection)
    await page.getByRole('combobox', { name: 'Lọc tenant', exact: true }).first().click({ force: true });
    await openOptions(page).filter({ hasText: /Demo A/ }).first().click();
    await page.keyboard.press('Escape');
  }
  await expect(tenantSwitch(page, 'Lọc spam')).toBeVisible({ timeout: 60_000 });
}

/** Requests a switch change of the TH Demo A row through its dialog; returns the write response. */
async function requestSwitch(page: Page, step: string, reason: string, hours?: string) {
  await tenantSwitch(page, step).click();
  const dlg = page.getByRole('dialog', { name: new RegExp(step) });
  await dlg.getByLabel('Lý do', { exact: true }).fill(reason);
  if (hours) {
    await dlg.getByRole('combobox', { name: /Tự bật lại sau/ }).click({ force: true });
    await openOptions(page).filter({ hasText: new RegExp(`^${hours}$`) }).first().click();
  }
  const write = page.waitForResponse((r) => SWITCH_WRITE.test(new URL(r.url()).pathname) && r.request().method() !== 'GET', { timeout: 60_000 });
  await dlg.getByRole('button', { name: hours ? 'Gửi yêu cầu tắt' : 'Bật lại', exact: true }).click();
  return { dlg, res: await write };
}

/** Pending requests table row proposed with `reason`. */
const pendingRow = (page: Page, reason: string) => page.getByRole('region', { name: 'Yêu cầu chờ phê duyệt' }).locator('tr').filter({ hasText: reason });

/** Puts every switch of TH Demo A back on (approving with the second admin when the change is queued). */
async function restoreSwitches(admin: Page, admin2: Page, original: Record<string, boolean>, tag: string) {
  await openSwitches(admin);
  for (const [step, on] of Object.entries(original)) {
    const sw = tenantSwitch(admin, step);
    if (((await sw.getAttribute('aria-checked')) === 'true') === on) continue;
    const reason = `E2E F122 ${tag}: khôi phục ${step} như trước kiểm thử`;
    const { dlg, res } = await requestSwitch(admin, step, reason, on ? undefined : '1 giờ');
    expect(res.status(), `restore ${step}`).toBeLessThan(300);
    const body = (await res.json().catch(() => ({}))) as { status?: string };
    if (body.status === 'pending_approval') {
      await dlg.getByRole('button', { name: 'Đóng', exact: true }).click();
      await openSwitches(admin2);
      const approve = apiResponse(admin2, /moderation-switch-requests\/[^/]+:approve$|:approve$/, 'POST');
      await pendingRow(admin2, reason).getByRole('button', { name: 'Phê duyệt', exact: true }).click();
      expect((await approve).status()).toBeLessThan(300);
    }
  }
  await openSwitches(admin);
  for (const [step, on] of Object.entries(original)) await expect(tenantSwitch(admin, step)).toHaveAttribute('aria-checked', String(on), { timeout: 60_000 });
}


/** Teardown of the switch tests: rejects every request of an E2E run still pending, then puts TH Demo A back (verified). */
async function cleanupSwitches(admin: Page, admin2: Page, original: Record<string, boolean>) {
  await openSwitches(admin2).catch(() => undefined);
  const mine = admin2.getByRole('region', { name: 'Yêu cầu chờ phê duyệt' }).locator('tr').filter({ hasText: 'E2E F122' });
  while ((await mine.count().catch(() => 0)) > 0) {
    await mine.first().getByRole('button', { name: 'Từ chối', exact: true }).click();
    const rej = admin2.getByRole('dialog', { name: 'Từ chối yêu cầu tắt kiểm duyệt' });
    await rej.getByLabel('Lý do từ chối').fill('E2E F122: dọn yêu cầu kiểm thử còn treo');
    await rej.getByRole('button', { name: 'Từ chối', exact: true }).click();
    await expect(rej).toBeHidden({ timeout: 30_000 });
  }
  await restoreSwitches(admin, admin2, original, 'teardown');
}

test.describe('@F122-live quickstart T050 — công tắc kiểm duyệt (bước 10–14, 27)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ timeout: 20 * 60_000 });
  // bounded actions: without them a missing element (or a reload that never fires load) waits for the whole test
  test.use({ actionTimeout: 45_000, navigationTimeout: 90_000 });

  test('steps 10–14, 27: request spam off for TH Demo A, second admin approves, banners, history; restored', async ({ browser }) => {
    const admin = await openSession(browser, 'sa.admin');
    const admin2 = await openSession(browser, 'sa.admin2');
    const reason = `E2E F122 bước 11: tắt lọc spam để kiểm thử banner ${Date.now().toString(36)}`;
    const steps = ['Toàn bộ kiểm duyệt', 'Danh mục từ nhạy cảm', 'Lọc spam', 'Phát hiện bắt nạt', 'Phân tích sau'];
    const original: Record<string, boolean> = {};
    try {
      const page = admin.page;
      // step 10: platform row + TH Demo A, 6 switches per row (all + 4 steps; PII / grooming "Luôn bật")
      await openSwitches(page);
      for (const s of steps) original[s] = (await tenantSwitch(page, s).getAttribute('aria-checked')) === 'true';
      expect(Object.values(original).every(Boolean), 'TH Demo A starts with every step on').toBe(true);
      for (const col of [...steps, 'Thông tin cá nhân (PII)', 'Phát hiện dụ dỗ']) await expect(page.getByRole('columnheader', { name: col, exact: true })).toBeVisible();
      await expect(page.getByRole('cell', { name: 'Platform', exact: true })).toBeVisible();
      expect(await page.getByText('Luôn bật').count()).toBeGreaterThanOrEqual(4);
      expect(await page.getByRole('switch').count()).toBe(10); // 5 on the platform row + 5 on TH Demo A
      mark('step 10 ok');
      // step 11: no reason → refused by the form (no request); short reason → refused; reason + 2 hours → queued
      const writes: string[] = [];
      page.on('request', (r) => {
        if (SWITCH_WRITE.test(new URL(r.url()).pathname) && r.method() !== 'GET') writes.push(r.headers()['x-tenant-id'] ?? '');
      });
      await tenantSwitch(page, 'Lọc spam').click();
      const dlg = page.getByRole('dialog', { name: 'Tắt Lọc spam' });
      await expect(dlg.getByText(/học sinh 6–15 tuổi/)).toBeVisible();
      await dlg.getByRole('button', { name: 'Gửi yêu cầu tắt', exact: true }).click();
      await expect(dlg.getByText('Chọn thời hạn.')).toBeVisible();
      await expect(dlg.locator('.ant-form-item-explain-error')).toHaveCount(2);
      expect(writes).toHaveLength(0);
      await expect(dlg.getByLabel('Lý do', { exact: true })).toHaveAttribute('maxlength', '1000');
      await dlg.getByLabel('Lý do', { exact: true }).fill('ngắn quá');
      await dlg.getByRole('combobox', { name: /Tự bật lại sau/ }).click({ force: true });
      await openOptions(page).filter({ hasText: /^2 giờ$/ }).first().click();
      const short = page.waitForResponse((r) => SWITCH_WRITE.test(new URL(r.url()).pathname) && r.request().method() !== 'GET', { timeout: 10_000 }).catch(() => null);
      await dlg.getByRole('button', { name: 'Gửi yêu cầu tắt', exact: true }).click();
      const shortRes = await short;
      if (shortRes) expect(shortRes.status(), 'reason < 10 refused by the server').toBe(422);
      await expect(dlg.locator('.ant-form-item-explain-error').first()).toBeVisible();
      test.info().annotations.push({ type: 'step-11', description: shortRes ? `short reason → ${shortRes.status()} on the field` : 'short reason refused by the form' });
      await dlg.getByLabel('Lý do', { exact: true }).fill(reason);
      const queued = page.waitForResponse((r) => SWITCH_WRITE.test(new URL(r.url()).pathname) && r.request().method() !== 'GET', { timeout: 60_000 });
      await dlg.getByRole('button', { name: 'Gửi yêu cầu tắt', exact: true }).click();
      const q = await queued;
      expect(q.status()).toBeLessThan(300);
      expect(((await q.json()) as { status?: string }).status).toBe('pending_approval');
      expect((await q.request().allHeaders())['x-tenant-id']).toMatch(/^[0-9a-f-]{36}$/);
      await expect(dlg.getByText('Chờ phê duyệt')).toBeVisible();
      await dlg.getByRole('button', { name: 'Đóng', exact: true }).click();
      mark('step 11 queued');
      // step 27: the proposer sees the request without Approve / Reject; the switch is still on (not effective yet)
      await expect(pendingRow(page, reason)).toBeVisible({ timeout: 30_000 });
      await expect(pendingRow(page, reason).getByText('Yêu cầu của bạn — cần System Admin khác duyệt')).toBeVisible();
      await expect(pendingRow(page, reason).getByRole('button', { name: 'Phê duyệt' })).toHaveCount(0);
      await expect(tenantSwitch(page, 'Lọc spam')).toHaveAttribute('aria-checked', 'true');
      mark('step 27 proposer view ok');
      // step 27: sa.admin2 approves → the switch is off
      await openSwitches(admin2.page);
      const approve = apiResponse(admin2.page, /:approve$/, 'POST');
      await pendingRow(admin2.page, reason).getByRole('button', { name: 'Phê duyệt', exact: true }).click();
      expect((await approve).status()).toBeLessThan(300);
      await expect(tenantSwitch(admin2.page, 'Lọc spam')).toHaveAttribute('aria-checked', 'false', { timeout: 60_000 });

      mark('approved, spam off');
      // step 13: banners — tenant staff of TH Demo A (no reason), System Admin with / without the tenant filter
      await withSession(browser, 'ad.truong.a', async ({ page: school }) => {
        const banner = school.getByTestId('moderation-disabled-banner');
        await expect
          .poll(
            async () => {
              await school.reload();
              return banner.waitFor({ state: 'visible', timeout: 20_000 }).then(() => true, () => false);
            },
            { timeout: 4 * 60_000, intervals: [10_000] },
          )
          .toBe(true);
        await expect(banner).toContainText('Đang tắt kiểm duyệt: Lọc spam — đến');
        await expect(banner).not.toContainText(reason);
        await expect(banner).not.toContainText('E2E');
      });
      mark('school banner ok');
      await openSwitches(page);
      await expect(page.getByTestId('moderation-disabled-banner')).toContainText(/Lọc spam — đến/, { timeout: 90_000 });
      // clear the topbar filter: the multi-select drops TH Demo A when its option is clicked again
      await page.getByRole('combobox', { name: 'Lọc tenant', exact: true }).first().click({ force: true });
      await openOptions(page).filter({ hasText: /Demo A/ }).first().click();
      await page.keyboard.press('Escape');
      await expect(page.getByTestId('moderation-disabled-banner')).toContainText(/\d+ tenant đang tắt ít nhất một bước/, { timeout: 90_000 });
      await expect(page.getByTestId('moderation-disabled-banner').getByRole('link', { name: 'Xem công tắc kiểm duyệt' })).toBeVisible();
      mark('admin banners ok');
      // the Safety Moderator does not read listModerationSwitches (Clarifications 2026-11-24): no banner, no refused call
      await withSession(browser, 'sm.antoan', async ({ page: sm }) => {
        await spaGoto(sm, '/live-ops/moderation-cases');
        await expect(sm.getByRole('columnheader', { name: 'Tenant', exact: true })).toBeVisible({ timeout: 60_000 });
        await expect(sm.getByTestId('moderation-disabled-banner')).toHaveCount(0);
      });
      mark('sm no banner ok');
      // step 14: a school of another tenant sees no banner
      await withSession(browser, 'ad.truong.b', async ({ page: other }) => {
        // the banner renders from getTenantModerationStatus: the other tenant's answer has no step off, so no banner
        expect(moderationAllOn(await reloadModerationStatus(other))).toBe(true);
        await expect(other.getByTestId('moderation-disabled-banner')).toHaveCount(0);
      });

      mark('step 14 ok');
      // step 12: history — before / after, reason, actor, approver, source
      await openSwitches(page);
      await page.getByRole('tab', { name: 'Lịch sử', exact: true }).click();
      const hist = page.locator('.ant-tabs-tabpane-active tr').filter({ hasText: reason }).first();
      await expect(hist).toBeVisible({ timeout: 30_000 });
      await expect(hist).toContainText('Mọi bước bật');
      await expect(hist).toContainText('Lọc spam');
      await expect(hist).toContainText('Đã duyệt');
      await expect(hist.getByTestId('id-label')).toHaveCount(2); // actor + approver (IdLabel "Người dùng #…", F144)
      await page.getByRole('tab', { name: 'Công tắc', exact: true }).click();

      mark('step 12 ok');
      // restore spam (step 13: the banner of TH Demo A goes away)
      await restoreSwitches(page, admin2.page, original, 'bước 13');
      await withSession(browser, 'ad.truong.a', async ({ page: school }) => {
        await expect
          .poll(
            // the status of the boot says whether the banner must be gone (module chat reads the switch asynchronously)
            async () => (moderationAllOn(await reloadModerationStatus(school)) ? school.getByTestId('moderation-disabled-banner').count() : -1),
            { timeout: 4 * 60_000, intervals: [10_000] },
          )
          .toBe(0);
      });

      mark('restored, school banner gone');
    } finally {
      mark('finally');
      if (Object.keys(original).length) await cleanupSwitches(admin.page, admin2.page, original);
      await admin.close();
      await admin2.close();
    }
  });

  test('step 27 (reject): another System Admin rejects a request with a reason — gone, switch unchanged', async ({ browser }) => {
    const admin = await openSession(browser, 'sa.admin');
    const admin2 = await openSession(browser, 'sa.admin2');
    const steps = ['Toàn bộ kiểm duyệt', 'Danh mục từ nhạy cảm', 'Lọc spam', 'Phát hiện bắt nạt', 'Phân tích sau'];
    const original: Record<string, boolean> = {};
    try {
      const page = admin.page;
      await openSwitches(page);
      for (const s of steps) original[s] = (await tenantSwitch(page, s).getAttribute('aria-checked')) === 'true';
      expect(Object.values(original).every(Boolean), 'TH Demo A starts with every step on').toBe(true);
      // step 27: another request, rejected by sa.admin2 with a reason → gone, switch unchanged
      const reason2 = `E2E F122 bước 27: yêu cầu sẽ bị từ chối ${Date.now().toString(36)}`;
      const { dlg: dlg2, res: r2 } = await requestSwitch(page, 'Phát hiện bắt nạt', reason2, '1 giờ');
      expect(r2.status()).toBeLessThan(300);
      await dlg2.getByRole('button', { name: 'Đóng', exact: true }).click();
      await openSwitches(admin2.page);
      await pendingRow(admin2.page, reason2).getByRole('button', { name: 'Từ chối', exact: true }).click();
      const rej = admin2.page.getByRole('dialog', { name: 'Từ chối yêu cầu tắt kiểm duyệt' });
      await rej.getByRole('button', { name: 'Từ chối', exact: true }).click();
      await expect(rej.getByText('Nhập lý do.')).toBeVisible();
      await rej.getByLabel('Lý do từ chối').fill('E2E F122 bước 27: không đủ căn cứ để tắt');
      const rejected = apiResponse(admin2.page, /:reject$/, 'POST');
      await rej.getByRole('button', { name: 'Từ chối', exact: true }).click();
      const rr = await rejected;
      expect(rr.status()).toBeLessThan(300);
      const rh = await rr.request().allHeaders();
      expect(rh['if-match']).toBeTruthy();
      expect(rh['idempotency-key']).toMatch(/^[0-9a-f-]{36}$/);
      await expect(pendingRow(admin2.page, reason2)).toHaveCount(0, { timeout: 30_000 });
      await expect(tenantSwitch(admin2.page, 'Phát hiện bắt nạt')).toHaveAttribute('aria-checked', 'true');
    } finally {
      if (Object.keys(original).length) await cleanupSwitches(admin.page, admin2.page, original);
      await admin.close();
      await admin2.close();
    }
  });
});

test.describe('@F122-live quickstart T050 — công tắc kiểm duyệt (dọn sau lượt bị ngắt)', () => {
  test.skip(!e2eReady || process.env.EW_E2E_SWITCH_RESTORE !== '1', 'teardown after an interrupted switch run (EW_E2E_SWITCH_RESTORE=1)');
  test.use({ actionTimeout: 45_000, navigationTimeout: 90_000 });

  test('switches (cleanup): reject pending E2E requests, every step of TH Demo A back on', async ({ browser }) => {
    test.setTimeout(10 * 60_000);
    const admin = await openSession(browser, 'sa.admin');
    const admin2 = await openSession(browser, 'sa.admin2');
    try {
      const all = Object.fromEntries(['Toàn bộ kiểm duyệt', 'Danh mục từ nhạy cảm', 'Lọc spam', 'Phát hiện bắt nạt', 'Phân tích sau'].map((s) => [s, true]));
      await cleanupSwitches(admin.page, admin2.page, all);
    } finally {
      await admin.close();
      await admin2.close();
    }
  });
});

test.describe('@F122-live quickstart T050 — trường, phân quyền, lỗi, công tắc menu (bước 17, 21–22, 24–26, 28–29)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ timeout: 15 * 60_000 });
  test.use({ actionTimeout: 45_000, navigationTimeout: 90_000 });

  test('step 17: Tenant Admin reads the tenant categories only (no term, no write)', async ({ browser }) => {
    await withSession(browser, 'ad.donvi', async ({ page }) => {
      await spaGoto(page, '/school-lms/chat-safety');
      await page.getByRole('tab', { name: 'Nhóm từ', exact: true }).click({ timeout: 60_000 });
      const pane = page.locator('.ant-tabs-tabpane-active');
      for (const col of ['Tên nhóm từ', 'Mô tả', 'Mức', 'Trong tenant']) await expect(pane.getByRole('columnheader', { name: col, exact: true })).toBeVisible({ timeout: 30_000 });
      await expect(pane.locator('.ant-table-tbody tr.ant-table-row').first()).toBeVisible({ timeout: 30_000 });
      await expect(pane.getByRole('button')).toHaveCount(await pane.getByRole('button', { name: 'Tải thêm' }).count());
      await expect(pane.getByRole('switch')).toHaveCount(0);
      await expect(pane.getByRole('columnheader', { name: 'Từ / cụm từ' })).toHaveCount(0);
      await expect(pane.getByText(/^chatSafety\./)).toHaveCount(0); // every label translated (severity `watch`, T050 2026-12-03)
    });
  });

  test('steps 21, 22, 28: school chat policy — relax refused on the card, narrow + DM off saved, preset; put back', async ({ browser }) => {
    await withSession(browser, 'ad.truong.a', async ({ page }) => {
      // a reload drops the edits of the panel (they outlive an in-app navigation)
      const open = async () => {
        await spaGoto(page, '/school-lms/chat-safety');
        await page.reload();
        await expect(page.getByTestId('policy-card-direct')).toBeVisible({ timeout: 60_000 });
      };
      // the platform sets "strict" on every channel: the card of an inherited channel shows the effective strictness
      // (T070: getEffectiveChatPolicy returns it), so a save keeps "Nghiêm" without the School Admin touching it
      const strict = async (channel: string) => {
        const select = page.getByRole('combobox', { name: `Độ nghiêm ${channel}`, exact: true });
        const card = select.locator('xpath=ancestor::div[contains(@class,"ant-select")][1]');
        await expect(card, `strictness shown on the ${channel} card`).toHaveText('Nghiêm');
      };
      const reason = page.getByLabel('Lý do', { exact: true });
      const save = async (why: string) => {
        await reason.fill(why);
        const put = apiResponse(page, /\/tenant\/chat-policies\/school\/[^/]+$/, 'PUT');
        await page.getByRole('button', { name: 'Lưu', exact: true }).click();
        return put;
      };
      const setTime = async (label: string, v: string) => {
        const input = page.getByRole('textbox', { name: label, exact: true });
        await input.click();
        await input.fill(v);
        await input.press('Enter');
      };
      // effective policies read before any write (no school rule yet = the levels above): the values the teardown puts back
      const above = new Map<string, Record<string, unknown>>();
      page.on('response', async (r) => {
        if (!/chat-policies:effective$/.test(new URL(r.url()).pathname) || r.status() !== 200) return;
        const ch = new URL(r.url()).searchParams.get('channel_type') ?? '';
        if (!above.has(ch)) above.set(ch, (await r.json().catch(() => ({}))) as Record<string, unknown>);
      });
      const doc = page.waitForResponse((r) => SCHOOL_POLICY.test(new URL(r.url()).pathname) && r.request().method() === 'GET', { timeout: 60_000 });
      await open();
      // a school level cannot be removed (no delete operation): run on DEMOA1 only when it has none, or when the one it has
      // is the put-back of an earlier run of this test (rules equal to the levels above)
      const existing = await doc;
      const ownReason = existing.status() === 200 ? (((await existing.json()) as { reason?: string }).reason ?? '') : '';
      test.skip(existing.status() === 200 && !ownReason.startsWith('E2E F122'), 'DEMOA1 has its own chat policy: not overwritten by the test');
      if (existing.status() === 200) test.info().annotations.push({ type: 'step-21', description: `DEMOA1 school level of an earlier run: "${ownReason}"` });
      const limit = ((await page.getByTestId('policy-card-direct').getByText(/^Cấp trên:/).textContent()) ?? '').trim();
      let wrote = false;
      try {
        // step 22: match / team / party locked "Luôn bật"; no grade / class control; relaxing the hours is refused on the card
        for (const ch of ['match', 'team', 'party']) {
          await expect(page.getByTestId(`policy-card-${ch}`).getByText('Luôn bật')).toBeVisible();
          await expect(page.getByTestId(`policy-card-${ch}`).getByRole('switch')).toHaveCount(0);
        }
        await expect(page.locator('.ant-tabs-tabpane-active').getByText(/Khối|lớp|tên thật/i)).toHaveCount(0);
        const shown = ((await page.getByTestId('policy-card-world').locator('.ant-select').last().textContent()) ?? '').trim();
        test.info().annotations.push({ type: 'step-21', description: `inherited strictness shown on the World card: ${shown}` });
        await strict('Nhắn riêng');
        await setTime('Giờ bắt đầu Nhắn riêng', '05:00');
        await setTime('Giờ kết thúc Nhắn riêng', '23:00');
        const relax = await save('E2E F122 bước 22: thử nới giờ vượt cấp trên');
        wrote = relax.status() < 300;
        expect(relax.status()).toBe(422);
        const problem = (await relax.json()) as { code?: string; field?: string; channel_type?: string };
        expect(problem).toMatchObject({ code: 'CHAT_POLICY_RELAX_NOT_ALLOWED', field: 'allowed_hours', channel_type: 'direct' });
        await expect(page.getByTestId('policy-card-direct').getByRole('alert')).toContainText('(giờ chat)');
        // step 21: DM off + world hours narrowed → 200, own vs inherited labels
        await open();
        await page.getByRole('switch', { name: 'Bật Nhắn riêng', exact: true }).click();
        await strict('World');
        await setTime('Giờ bắt đầu World', '07:00');
        await setTime('Giờ kết thúc World', '20:00');
        const narrowed = await save('E2E F122 bước 21: tắt nhắn riêng, thu hẹp giờ world');
        wrote = true;
        expect(narrowed.status()).toBe(200);
        expect((await narrowed.request().allHeaders())['if-match']).toBeTruthy();
        await expect(page.getByText('Đã lưu chính sách chat của trường.')).toBeVisible();
        await open();
        await expect(page.getByTestId('policy-card-direct').getByText('Trường đặt')).toBeVisible();
        await expect(page.getByTestId('policy-card-world').getByText('Trường đặt')).toBeVisible();
        await expect(page.getByTestId('policy-card-area').getByText('Kế thừa')).toBeVisible();
        await expect(page.getByRole('switch', { name: 'Bật Nhắn riêng', exact: true })).toHaveAttribute('aria-checked', 'false');
        // step 28: preset for the whole school, no grade choice
        await page.getByRole('radio', { name: /^Chỉ tin nhắn nhanh và biểu tượng cảm xúc/ }).check();
        const preset = await save('E2E F122 bước 28: chế độ chỉ tin nhắn nhanh cho cả trường');
        expect(preset.status()).toBe(200);
        expect(((await preset.request().postDataJSON()) as { chat_policy_preset?: string }).chat_policy_preset).toBe('quick_message_emote_only');
      } finally {
        if (wrote) {
          // back to the inherited values: preset standard, DM on, no school hours (a school policy cannot be removed — no
          // delete operation — so the rules left equal the values of the levels above)
          await open();
          await page.getByRole('radio', { name: /^Chuẩn/ }).check();
          const dm = page.getByRole('switch', { name: 'Bật Nhắn riêng', exact: true });
          if ((await dm.getAttribute('aria-checked')) === 'false' && (await dm.isDisabled())) {
            // T070 regression (core-api without exclude_school): the effective policy holds the school's own "off", so the
            // editor cannot turn DM back on. The test fails, but the stack is still put back: the save is rewritten to the
            // values read before the test wrote
            expect.soft(false, 'DM switch locked by the school level after the save (exclude_school, T070)').toBe(true);
            test.info().annotations.push({ type: 'step-21', description: 'teardown through a rewritten save: DM switch locked by the school level (core-api before exclude_school)' });
            const back = (ch: string) => {
              const e = above.get(ch) ?? {};
              return { channel_type: ch, enabled: true, allowed_kinds: e.allowed_kinds, slow_mode_seconds: e.slow_mode_seconds ?? 0, validation: { strictness: (e.strictness as string) ?? 'strict' },
                max_text_length: e.max_text_length, rate: e.rate };
            };
            expect(above.get('direct')?.enabled, 'effective direct read before the test').toBe(true);
            await page.route(SCHOOL_POLICY, async (r) => {
              if (r.request().method() !== 'PUT') return r.continue();
              const sent = r.request().postDataJSON() as { reason: string; chat_policy_preset: string };
              return r.continue({ postData: JSON.stringify({ ...sent, rules: [back('direct'), back('world')] }) });
            });
          } else if ((await dm.getAttribute('aria-checked')) === 'false') await dm.click();
          // controls of a channel that is off are not rendered (the rewritten save covers them)
          for (const ch of ['Nhắn riêng', 'World']) if (await page.getByRole('combobox', { name: `Độ nghiêm ${ch}`, exact: true }).count()) await strict(ch);
          for (const ch of ['Nhắn riêng', 'World']) {
            for (const end of ['Giờ bắt đầu', 'Giờ kết thúc']) {
              const input = page.getByRole('textbox', { name: `${end} ${ch}`, exact: true });
              if (!(await input.count()) || !(await input.inputValue())) continue;
              await input.hover();
              await input.locator('xpath=ancestor::div[contains(@class,"ant-picker")][1]').locator('.ant-picker-clear').click();
            }
          }
          const restored = await save('E2E F122: khôi phục giá trị kế thừa sau kiểm thử');
          await page.unroute(SCHOOL_POLICY);
          expect(restored.status()).toBe(200);
          // the stored document (the save may have been rewritten above)
          const body = (await restored.json()) as { chat_policy_preset: string; rules: { channel_type: string; enabled?: boolean; allowed_hours?: unknown }[] };
          expect(body.chat_policy_preset).toBe('standard');
          for (const r of body.rules) {
            expect(r.enabled, `${r.channel_type} enabled`).not.toBe(false);
            expect(r.allowed_hours, `${r.channel_type} hours`).toBeUndefined();
          }
          await open();
          await expect(page.getByRole('switch', { name: 'Bật Nhắn riêng', exact: true })).toHaveAttribute('aria-checked', 'true');
          await expect(page.getByRole('radio', { name: /^Chuẩn/ })).toBeChecked();
          await expect(page.getByTestId('policy-card-direct').getByText(/^Cấp trên:/)).toHaveText(limit);
        }
      }
    });
  });

  test('step 24: tenant staff and the content admin get the 403 page on E/D chat-safety URLs, without the chunk', async ({ browser }) => {
    for (const [user, tenant] of [['ad.truong.a'], ['qlcm.truong.a', /Demo A/], ['cm.noidung']] as const) {
      let net!: NetworkLog;
      await withSession(
        browser,
        user,
        async ({ page }) => {
          if (tenant) await enterTenant(page, tenant);
          await page.getByRole('navigation', { name: 'Menu điều hướng' }).first().waitFor({ timeout: 60_000 });
          for (const path of ['/live-ops/moderation-cases', '/live-ops/tenant-terms', '/platform-admin/moderation-switches', '/platform-admin/chat-safety']) {
            await spaGoto(page, path);
            await expect(page.getByText(FORBIDDEN), `${user} ${path}`).toBeVisible({ timeout: 60_000 });
          }
          const chunks = net.all().filter((r) => LIVE_OPS_CHUNK.test(r.path) || PLATFORM_CHUNK.test(r.path));
          expect(chunks.map((r) => r.path), `${user}: no E/D chunk`).toEqual([]);
          expect(net.api().filter((r) => /\/admin\/(moderation|chat)\//.test(apiPath(r))), `${user}: no E/D API call`).toEqual([]);
        },
        (c) => {
          net = recordNetwork(c);
        },
      );
    }
  });

  test('steps 25, 26: VPN notice (SIMULATED: internal gateway dropped by a route), limits with counters, retry keeps the key', async ({ browser }) => {
    await withSession(browser, 'sm.antoan', async ({ page, context }) => {
      // step 25 — SIMULATION (UI evidence only): every request to the internal gateway prefix fails like an unreachable VPN
      await spaGoto(page, '/live-ops/tenant-terms');
      let blocked = 0;
      await context.route(/\/__internal\//, (r) => {
        blocked += 1;
        return r.abort('connectionfailed');
      });
      // a fresh load: no cached query, every E/D call goes through the dropped route (the client retries with backoff first)
      await spaGoto(page, '/live-ops/moderation-cases');
      await page.reload();
      await expect(page.getByText(/Cần kết nối mạng quản trị \(VPN\)/).first()).toBeVisible({ timeout: 120_000 });
      test.info().annotations.push({ type: 'step-25', description: `SIMULATED: ${blocked} request(s) to the internal gateway dropped` });
      await context.unroute(/\/__internal\//);
      // step 26a: pasted long text is cut at maxLength with a counter (case note 1000)
      await spaGoto(page, '/live-ops/tenant-terms');
      await spaGoto(page, '/live-ops/moderation-cases');
      const rows = tableRows(page);
      await expect(rows.first()).toBeVisible({ timeout: 60_000 });
      await rows.filter({ hasText: TH_DEMO_A }).filter({ hasNotText: 'Đã đóng' }).first().getByRole('link', { name: 'Mở', exact: true }).click();
      const note = page.locator('form[id="case_act"], form[name="case_act"]').first().getByLabel('Ghi chú', { exact: true });
      await note.fill('x'.repeat(1200));
      expect((await note.inputValue()).length).toBe(1000);
      await expect(page.getByText('1000/1000')).toBeVisible();
      await note.fill('');
      // step 26b: the network drops during a confirmation; the retry of the same intent sends the same Idempotency-Key
      await spaGoto(page, '/live-ops/tenant-terms');
      await openSelect(page, 'Lọc tenant');
      await openOptions(page).filter({ hasText: TH_DEMO_A }).first().click();
      await page.keyboard.press('Escape');
      await page.getByRole('tab', { name: 'Nhóm từ', exact: true }).click({ timeout: 60_000 });
      const sw = page.getByRole('switch', { name: 'Bật/tắt Chính trị, tôn giáo', exact: true });
      const wasOn = (await sw.getAttribute('aria-checked')) === 'true';
      const keys: string[] = [];
      let dropped = false;
      await context.route(/tenant-categories\/[^/]+:toggle$/, async (r) => {
        keys.push(r.request().headers()['idempotency-key'] ?? '');
        if (!dropped) {
          dropped = true;
          return r.abort('internetdisconnected');
        }
        return r.continue();
      });
      try {
        // the first attempt is dropped; the API client retries the write by itself (it carries an Idempotency-Key —
        // shared/api/client.ts) with the SAME key, and the toggle lands once
        const ok = page.waitForResponse((r) => /tenant-categories\/[^/]+:toggle$/.test(new URL(r.url()).pathname) && r.request().method() !== 'GET', { timeout: 60_000 });
        await sw.click();
        const dlg = page.getByRole('dialog');
        await dlg.getByLabel('Lý do', { exact: true }).fill('E2E F122 bước 26: mạng rớt rồi thử lại YC-E2E-026');
        await dlg.getByRole('button', { name: 'Xác nhận', exact: true }).click();
        expect((await ok).status()).toBeLessThan(300);
        expect(keys).toHaveLength(2);
        expect(keys[0]).toMatch(/^[0-9a-f-]{36}$/);
        expect(keys[1], 'retry keeps the Idempotency-Key').toBe(keys[0]);
        await expect(dlg).toBeHidden({ timeout: 30_000 });
        await expect(sw).toHaveAttribute('aria-checked', String(!wasOn), { timeout: 30_000 });
      } finally {
        await context.unroute(/tenant-categories\/[^/]+:toggle$/);
        // put the category back as it was (verified)
        if (((await sw.getAttribute('aria-checked')) === 'true') !== wasOn) {
          await sw.click();
          const dlg = page.getByRole('dialog');
          await dlg.getByLabel('Lý do', { exact: true }).fill('E2E F122 bước 26: khôi phục như trước');
          const back = page.waitForResponse((r) => /tenant-categories\/[^/]+:toggle$/.test(new URL(r.url()).pathname) && r.request().method() !== 'GET');
          await dlg.getByRole('button', { name: 'Xác nhận', exact: true }).click();
          expect((await back).status()).toBeLessThan(300);
        }
        await expect(sw).toHaveAttribute('aria-checked', String(wasOn), { timeout: 30_000 });
      }
    });
  });

  test('step 29: platform default of menu.live_ops.tenant_terms off → menu gone, 403 FEATURE_DISABLED; the case queue cannot be turned off', async ({ browser }) => {
    const flag: FlagTarget = { key: 'menu.live_ops.tenant_terms', kind: 'Menu' };
    let hold: Awaited<ReturnType<typeof holdPermissions>> | undefined;
    const sm = await openSession(browser, 'sm.antoan', async (c) => {
      hold = await holdPermissions(c, /\/admin\/chat\/tenant-(terms|categories)/);
    });
    const admin = await openSession(browser, 'sa.admin');
    let original: FlagState | undefined;
    let queueTurnedOff = false;
    const link = sm.page.locator('nav[aria-label="Menu điều hướng"] a[href="/live-ops/tenant-terms"]');
    const pickTenant = async () => {
      await spaGoto(sm.page, '/live-ops/moderation-cases');
      await spaGoto(sm.page, '/live-ops/tenant-terms');
      const listed = sm.page.waitForResponse((r) => /\/admin\/chat\/tenant-(terms|categories)/.test(new URL(r.url()).pathname), { timeout: 60_000 });
      await openSelect(sm.page, 'Lọc tenant');
      await openOptions(sm.page).filter({ hasText: TH_DEMO_A }).first().click();
      await sm.page.keyboard.press('Escape');
      return listed;
    };
    try {
      expect((await pickTenant()).status()).toBe(200);
      await expect(link.first()).toBeVisible();
      original = await readFlag(admin.page, flag);
      await setFlag(admin.page, flag, 'off', 'E2E F122 bước 29: tắt tạm menu từ bổ sung của tenant');
      // the backend applies the change within tens of seconds: the stale portal (permissions held) asks again until refused
      await expect
        .poll(
          async () => {
            if (!hold!.disabledSeen()) {
              await sm.page.reload();
              await sm.page.getByRole('navigation', { name: 'Menu điều hướng' }).first().waitFor({ timeout: 30_000 }).catch(() => undefined);
              await pickTenant().catch(() => undefined);
            }
            return hold!.disabledSeen();
          },
          { timeout: 4 * 60_000, intervals: [15_000] },
        )
        .toBe(true);
      expect(hold!.featureKey()).toBe('menu.live_ops.tenant_terms');
      test.info().annotations.push({ type: 'step-29', description: `refused calls: ${hold!.apiCalls().join(', ')}` });
      await expect(sm.page.getByText('Tính năng đang tắt').first()).toBeVisible({ timeout: 30_000 });
      await expect.poll(() => hold!.reloadsAfterRelease(), { timeout: 60_000 }).toBeGreaterThan(0);
      await expect(link).toHaveCount(0, { timeout: 60_000 });
      // the case queue is protected: the editor offers no "Tắt"; a request that still asks for it gets 422 from the server
      const row = await flagRow(admin.page, { key: 'menu.live_ops.moderation_cases', kind: 'Menu' });
      await row.getByRole('button', { name: 'Sửa' }).click();
      const dialog = admin.page.getByRole('dialog');
      await expect(dialog.getByText('Mục được bảo vệ: không tắt được.')).toBeVisible();
      await expect(dialog.getByLabel('Tắt', { exact: true })).toBeDisabled();
      await admin.page.route(/\/admin\/feature-flags\/menu\.live_ops\.moderation_cases$/, async (r) => {
        const body = { ...(r.request().postDataJSON() as Record<string, unknown>), state: 'disabled' };
        return r.continue({ postData: JSON.stringify(body) });
      });
      await dialog.getByLabel('Lý do').fill('E2E F122 bước 29: thử tắt hàng đợi case (phải bị từ chối)');
      const refused = admin.page.waitForResponse((r) => /\/feature-flags\/menu\.live_ops\.moderation_cases$/.test(r.url()) && r.request().method() === 'PUT');
      await dialog.getByRole('button', { name: 'Lưu' }).click();
      const res = await refused;
      queueTurnedOff = res.status() < 300;
      expect(res.status()).toBe(422);
      expect(((await res.json()) as { code?: string }).code).toBe('FEATURE_NOT_DISABLEABLE');
      await admin.page.unroute(/\/admin\/feature-flags\/menu\.live_ops\.moderation_cases$/);
      await dialog.getByRole('button', { name: /Hủy|Cancel/ }).click();
      // still in the menu: rendered under "Kiểm duyệt", which the sidebar may show collapsed after the reloads above
      await expect(sm.page.locator('nav[aria-label="Menu điều hướng"] a[href="/live-ops/moderation-cases"]').first()).toBeAttached();
    } finally {
      await admin.page.unroute(/\/admin\/feature-flags\//).catch(() => undefined);
      if (queueTurnedOff) await setFlag(admin.page, { key: 'menu.live_ops.moderation_cases', kind: 'Menu' }, 'on', 'E2E F122 bước 29: khôi phục hàng đợi case');
      if (original) {
        await setFlag(admin.page, flag, original, 'E2E F122 bước 29: khôi phục sau kiểm thử');
        expect(await readFlag(admin.page, flag), 'flag restored').toBe(original);
      }
      await sm.close();
      await admin.close();
    }
  });
});

test.describe('@F122-live quickstart T050 — club (bước 23, phần đọc)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ timeout: 10 * 60_000 });
  test.use({ actionTimeout: 45_000, navigationTimeout: 90_000 });

  // Approve and "Gỡ thành viên" are not run: a club waiting for approval needs a student to create it in the game and a
  // removable member needs a second student to join (student logins + the one-device rule on the shared stack), and a
  // removal cannot be undone from the portal. Only the read side runs here.
  test('step 23 (read): clubs of the school by status, members by nickname with cursor pages, no club chat screen', async ({ browser }) => {
    await withSession(browser, 'ad.truong.a', async ({ page }) => {
      await spaGoto(page, '/school-lms/clubs');
      await expect(page.getByRole('combobox', { name: 'Trạng thái', exact: true })).toBeVisible({ timeout: 60_000 });
      const listed = page.waitForResponse((r) => /\/social\/clubs$/.test(new URL(r.url()).pathname) && new URL(r.url()).searchParams.get('status') === 'active');
      await pick(page, 'Trạng thái', 'Đang hoạt động');
      const res = await listed;
      expect(res.status()).toBe(200);
      // the table shows this page of active clubs: count from the response, then wait until the rows are rendered
      const count = ((await res.json()) as { data: unknown[] }).data.length;
      const rows = tableRows(page);
      await expect(rows).toHaveCount(count);
      test.info().annotations.push({ type: 'step-23', description: `active clubs of DEMOA1: ${count}` });
      if (!count) return;
      const members = page.waitForResponse((r) => /\/clubs\/[^/]+\/members$/.test(new URL(r.url()).pathname));
      await rows.first().getByRole('button', { name: 'Thành viên', exact: true }).click();
      expect((await members).status()).toBe(200);
      const dlg = page.getByRole('dialog');
      await expect(dlg.getByRole('columnheader', { name: 'Biệt danh', exact: true })).toBeVisible();
      await dlg.getByRole('button', { name: 'Close' }).click();
    });
  });
});

// ---------- step 23 (write): approve a student club, members, "Gỡ thành viên" ----------

const CLUB_WRITE = process.env.EW_E2E_CLUB_WRITE === '1';
const CLUB_OWNER = process.env.EW_E2E_CLUB_OWNER ?? 'hs.phuc.5'; // grade 5 of DEMOA1 (creation needs grade 4–9)
const CLUB_MEMBER = process.env.EW_E2E_CLUB_MEMBER ?? 'hs.nam.2'; // any student of DEMOA1
// gateway of the game routes: EW_E2E_API_URL, else the same-origin /api proxy of the portal dev server
const GAME_API = (process.env.EW_E2E_API_URL ?? `${(process.env.EW_E2E_PORTAL_URL ?? '').replace(/\/$/, '')}/api/v1`).replace(/\/?$/, '/');

/** A seeded student signed in ONCE through the real gateway (gameLogin + createGameSession), as the game client would. */
interface Player {
  username: string;
  userId: string;
  api: APIRequestContext;
  end(): Promise<void>;
}

async function gamePlayer(username: string): Promise<Player> {
  const device = randomUUID();
  const anon = await pwRequest.newContext({ baseURL: GAME_API, extraHTTPHeaders: { 'Accept-Language': 'vi-VN' } });
  const login = await anon.post('auth/game/login', {
    data: { username, password: process.env.EW_E2E_PASSWORD, device_id: device, client_version: '0.9.0', platform: 'web' },
  });
  const status = login.status();
  // read before disposing the context (the body goes with it); the body holds tokens: never printed
  const body = (status === 200 ? await login.json() : {}) as { tokens: { access_token: string }; bootstrap: { tenant_id: string; user: { user_id: string } } };
  const problem = status === 200 ? '' : await login.text();
  await anon.dispose();
  expect(status, `${username}: gameLogin (one login per run — Keycloak locks repeated grants) ${problem}`).toBe(200);
  const api = await pwRequest.newContext({
    baseURL: GAME_API,
    extraHTTPHeaders: {
      Authorization: `Bearer ${body.tokens.access_token}`,
      'X-Tenant-Id': body.bootstrap.tenant_id,
      'X-Device-Id': device,
      'Accept-Language': 'vi-VN',
    },
  });
  let gs = await api.post('game/sessions', { headers: { 'Idempotency-Key': uuidv7() }, data: { client_platform: 'web', client_version: '0.9.0' } });
  if (gs.status() === 409) {
    // a session left on another device (e.g. an interrupted earlier run): the client confirms and takes over (new key)
    gs = await api.post('game/sessions', { headers: { 'Idempotency-Key': uuidv7() }, data: { client_platform: 'web', client_version: '0.9.0', takeover: true } });
  }
  expect(gs.status(), `${username}: createGameSession`).toBeLessThan(300);
  const session = ((await gs.json()) as { game_session_id: string }).game_session_id;
  return {
    username,
    userId: body.bootstrap.user.user_id,
    api,
    async end() {
      await api.post(`game/sessions/${session}:end`).catch(() => undefined);
      await api.dispose();
    },
  };
}

/** Sets "Cho học sinh tạo câu lạc bộ" of the first school (DEMOA1) on the school settings tab; returns the value before. */
async function setClubCreation(page: Page, on: boolean): Promise<boolean> {
  await page.goto('/school-lms/settings'); // full load: no dialog of an earlier step left open
  await page.getByRole('tab', { name: 'Cài đặt trường', exact: true }).click();
  await openSelect(page, 'Trường');
  await openOptions(page).first().click();
  const card = page.getByTestId('school-policy');
  const sw = card.getByRole('switch', { name: 'Cho học sinh tạo câu lạc bộ', exact: true });
  await expect(sw).toBeVisible({ timeout: 60_000 });
  const before = (await sw.getAttribute('aria-checked')) === 'true';
  if (before !== on) {
    await sw.click();
    const saved = apiResponse(page, /\/schools\/[^/]+\/settings$/, 'PATCH');
    await card.getByRole('button', { name: 'Lưu', exact: true }).click();
    const res = await saved;
    expect(res.status(), `updateSchoolSettings ${res.request().postData()} → ${await res.text()}`).toBe(200);
  }
  return before;
}

/** Archives every synthetic "E2E F122 CLB …" club of the school (active or pending) from the portal list; a full page load first closes any open dialog. */
async function archiveSyntheticClubs(page: Page): Promise<void> {
  for (const [status, value] of [['Đang hoạt động', 'active'], ['Chờ duyệt', 'pending_approval']] as const) {
    for (let i = 0; i < 5; i++) {
      // listed before the load: "Chờ duyệt" is the default filter of the screen (no new request when picked again)
      const listed = page.waitForResponse(
        (r) => /\/social\/clubs$/.test(new URL(r.url()).pathname) && r.request().method() === 'GET' && new URL(r.url()).searchParams.get('status') === value,
        { timeout: 60_000 },
      );
      await page.goto('/school-lms/clubs');
      await expect(page.getByRole('combobox', { name: 'Trạng thái', exact: true })).toBeVisible({ timeout: 60_000 });
      await pick(page, 'Trạng thái', status);
      const clubs = (await (await listed).json()) as { data: { name: string }[] };
      if (!clubs.data.some((c) => c.name.startsWith('E2E F122 CLB'))) break;
      const row = tableRows(page).filter({ hasText: 'E2E F122 CLB' }).first();
      await expect(row).toBeVisible();
      await row.getByRole('button', { name: 'Lưu trữ', exact: true }).click();
      const archived = apiResponse(page, /\/social\/clubs\/[^/]+:archive$/, 'POST');
      await page.getByRole('dialog').getByRole('button', { name: 'Lưu trữ', exact: true }).click();
      const res = await archived;
      test.info().annotations.push({ type: 'cleanup', description: `archive synthetic club (${status}): ${res.status()}` });
      expect(res.status()).toBe(204); // archiveClub: 204 No Content
    }
  }
}

test.describe('@F122-live quickstart T050 — club (bước 23, dọn dữ liệu tổng hợp)', () => {
  test.skip(!e2eReady || process.env.EW_E2E_CLUB_CLEANUP !== '1', 'cleanup after an interrupted step 23 run (EW_E2E_CLUB_CLEANUP=1)');
  test.use({ actionTimeout: 45_000, navigationTimeout: 90_000 });
  test('step 23 (cleanup): archive the synthetic clubs, student_club_creation off', async ({ browser }) => {
    await withSession(browser, 'ad.truong.a', async ({ page }) => {
      try {
        await archiveSyntheticClubs(page);
      } finally {
        await setClubCreation(page, false);
        expect(await setClubCreation(page, false)).toBe(false);
      }
    });
  });
});

test.describe('@F122-live quickstart T050 — club (bước 23, duyệt/gỡ thành viên)', () => {
  test.skip(!e2eReady || !CLUB_WRITE, 'writes a SYNTHETIC club with two seeded students (EW_E2E_CLUB_WRITE=1)');
  test.describe.configure({ timeout: 15 * 60_000 });
  test.use({ actionTimeout: 45_000, navigationTimeout: 90_000 });

  // SYNTHETIC data (R17): the club is named "E2E F122 …" and archived at the end; the two seeded students of DEMOA1 sign in
  // once each through the real gateway (no Godot). Only the membership of the member in this synthetic club is ended
  // (removal cannot be undone); the school setting student_club_creation is put back and read again in `finally`.
  test('step 23: student club pending → approved; members by nickname; Gỡ thành viên with reason + Idempotency-Key, team channel left', async ({ browser }) => {
    const players: Player[] = [];
    let clubId = '';
    await withSession(browser, 'ad.truong.a', async ({ page }) => {
      const before = await setClubCreation(page, true);
      try {
        mark('step 23: student_club_creation on');
        const owner = await gamePlayer(CLUB_OWNER);
        players.push(owner);
        // school.updated reaches the chat projection asynchronously: retry the creation while it is still disabled (403)
        // (a refused attempt creates nothing, so each attempt carries its own Idempotency-Key — a replayed key would return the 403;
        // keys are UUIDv7, ADR-0089 §4)
        let created!: APIResponse;
        await expect
          .poll(
            async () => {
              created = await owner.api.post('social/clubs', {
                headers: { 'Idempotency-Key': uuidv7() },
                data: { club_type: 'interest_group', name: `E2E F122 CLB ${Date.now().toString(36)}`, description: 'Dữ liệu kiểm thử tổng hợp (E2E F122 bước 23)' },
              });
              return created.status();
            },
            { timeout: 60_000, intervals: [3_000] },
          )
          .not.toBe(403);
        expect(created.status(), await created.text()).toBe(201);
        const club = (await created.json()) as { club_id: string; name: string; status: string };
        clubId = club.club_id;
        expect(club.status).toBe('pending_approval');
        mark(`step 23: club ${clubId} pending_approval`);

        // portal: approve the pending club (Idempotency-Key)
        await spaGoto(page, '/school-lms/clubs');
        const row = tableRows(page).filter({ hasText: club.name });
        await expect(row).toBeVisible({ timeout: 60_000 });
        await row.getByRole('button', { name: 'Duyệt', exact: true }).click();
        const approved = apiResponse(page, /\/social\/clubs\/[^/]+:approve$/, 'POST');
        await page.getByRole('dialog').getByRole('button', { name: 'Duyệt', exact: true }).click();
        const ap = await approved;
        expect(ap.status()).toBe(200);
        expect((await ap.request().allHeaders())['idempotency-key']).toMatch(/^[0-9a-f-]{36}$/);
        expect(((await ap.json()) as { status: string }).status).toBe('active');

        // the second student asks to join, the owner accepts (game routes through the gateway)
        const member = await gamePlayer(CLUB_MEMBER);
        players.push(member);
        const asked = await member.api.post(`social/clubs/${clubId}/join-requests`, { headers: { 'Idempotency-Key': uuidv7() } });
        expect(asked.status(), await asked.text()).toBe(201);
        const requestId = ((await asked.json()) as { request_id: string }).request_id;
        const accepted = await owner.api.post(`social/club-join-requests/${requestId}:accept`, { headers: { 'Idempotency-Key': uuidv7() } });
        expect(accepted.status(), await accepted.text()).toBe(200);
        mark('step 23: member joined');

        // portal: members (nicknames, cursor) → Gỡ thành viên with a reason
        await pick(page, 'Trạng thái', 'Đang hoạt động');
        const activeRow = tableRows(page).filter({ hasText: club.name });
        await expect(activeRow).toContainText('2/', { timeout: 60_000 });
        const members = apiResponse(page, /\/clubs\/[^/]+\/members$/, 'GET');
        await activeRow.getByRole('button', { name: 'Thành viên', exact: true }).click();
        const listed = await members;
        expect(listed.status()).toBe(200);
        expect(new URL(listed.url()).pathname).toMatch(/\/tenant\/social\/clubs\/[^/]+\/members$/);
        const page1 = (await listed.json()) as { data: { user_id: string; role: string; nickname?: string }[]; page?: { has_more: boolean } };
        expect(page1.data.map((m) => m.user_id).sort()).toEqual([owner.userId, member.userId].sort());
        expect(JSON.stringify(page1)).not.toMatch(/full_name|display_name|grade_level|school_name/);
        const dlg = page.getByRole('dialog');
        await expect(dlg.getByRole('columnheader', { name: 'Biệt danh', exact: true })).toBeVisible();
        const memberRow = dlg.locator('tr.ant-table-row').filter({ hasText: 'Thành viên' }).filter({ hasNotText: 'Chủ club' });
        await memberRow.getByRole('button', { name: 'Gỡ thành viên', exact: true }).click();
        await dlg.getByLabel('Lý do gỡ', { exact: true }).fill('E2E F122 bước 23: gỡ thành viên khỏi club kiểm thử');
        const removed = apiResponse(page, /\/tenant\/social\/clubs\/[^/]+\/members\/[^/]+:remove$/, 'POST');
        await dlg.getByRole('button', { name: 'Gỡ thành viên', exact: true }).last().click();
        const rm = await removed;
        expect(rm.status()).toBe(204); // no body: reading it would throw
        expect((await rm.request().allHeaders())['idempotency-key']).toMatch(/^[0-9a-f-]{36}$/);
        expect(new URL(rm.url()).pathname).toContain(member.userId);
        mark('step 23: member removed');

        // the removed student is no longer a member (its own view of the club) and no club chat screen exists in the portal
        const mine = await member.api.get(`social/clubs/${clubId}`);
        const view = mine.status() === 200 ? ((await mine.json()) as { my_role?: string | null }) : {};
        expect(view.my_role ?? null).toBeNull();
        await dlg.getByRole('button', { name: 'Close' }).click();
        // no screen to read the club chat: the club row offers members/approve/archive only
        await expect(activeRow.getByRole('button', { name: /chat|tin nhắn/i })).toHaveCount(0);
        await expect(activeRow.getByRole('link', { name: /chat|tin nhắn/i })).toHaveCount(0);
      } finally {
        for (const p of players) await p.end();
        try {
          if (clubId) await archiveSyntheticClubs(page);
        } finally {
          const restored = await setClubCreation(page, before);
          // read it back: the toggle shows the value before the test
          expect(await setClubCreation(page, before)).toBe(before);
          test.info().annotations.push({ type: 'restore', description: `student_club_creation back to ${before} (was ${restored} during the test)` });
        }
      }
    });
  });
});

/** Switch of `step` on the platform row of the switches table. */
const platformSwitch = (page: Page, step: string) => page.getByRole('switch', { name: `${step} — Platform`, exact: true });

/**
 * The switch dialog offers 1 hour at least: the test shortens `expires_at` of its own request to `minutes` from now on the
 * way out (SIMULATED time warp of quickstart step 13 — the server accepts any expiry in (now, now + 24 h]), so the switch
 * turns itself back on, which also bounds what the test changes on the shared stack. Returns the expiry sent.
 */
async function shortExpiry(page: Page, minutes: number): Promise<() => number> {
  let expiresAt = 0;
  await page.route(SWITCH_WRITE, async (r) => {
    const body = r.request().method() === 'GET' ? null : (r.request().postDataJSON() as Record<string, unknown>);
    if (!body?.expires_at) return r.continue();
    expiresAt = Date.now() + minutes * 60_000;
    return r.continue({ postData: JSON.stringify({ ...body, expires_at: new Date(expiresAt).toISOString() }) });
  });
  return () => expiresAt;
}

/**
 * Seconds from `expiresAt` until `check` holds, reloading every 5 s (≤ `limitS` after the expiry). Each reload waits for
 * the GET answer matching `loaded` (the data the screen renders from) and hands its body to `check`.
 */
async function secondsAfterExpiry(page: Page, expiresAt: number, limitS: number, loaded: RegExp, check: (body: unknown) => Promise<boolean>): Promise<number> {
  // Deliberate fixed wait: the switch turns itself back on only once the shortened expires_at has passed (shortExpiry,
  // SIMULATED step 13) — there is no signal to wait on before that moment.
  await page.waitForTimeout(Math.max(0, expiresAt - Date.now()));
  await expect
    .poll(
      async () => {
        const data = apiResponse(page, loaded, 'GET');
        await page.reload();
        return check(await (await data).json());
      },
      { message: `back on ≤ ${limitS} s after expires_at`, timeout: Math.max(5_000, expiresAt + limitS * 1000 - Date.now()), intervals: [5_000] },
    )
    .toBe(true);
  return Math.round((Date.now() - expiresAt) / 1000);
}

test.describe('@F122-live quickstart T050 — bước cấp trên bị khóa (10), hết hạn tự bật lại (13)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ timeout: 25 * 60_000 });
  test.use({ actionTimeout: 45_000, navigationTimeout: 90_000 });

  test('step 10: a step off at platform level is locked on the tenant row; step 13: expired switches turn back on, banner gone ≤ 60 s', async ({ browser }) => {
    const admin = await openSession(browser, 'sa.admin');
    const admin2 = await openSession(browser, 'sa.admin2');
    const tag = Date.now().toString(36);
    const original: Record<string, boolean> = {};
    const approve = async (reason: string) => {
      await openSwitches(admin2.page);
      const ok = apiResponse(admin2.page, /:approve$/, 'POST');
      await pendingRow(admin2.page, reason).getByRole('button', { name: 'Phê duyệt', exact: true }).click();
      expect((await ok).status()).toBeLessThan(300);
    };
    try {
      const page = admin.page;
      await openSwitches(page);
      original['Lọc spam'] = (await tenantSwitch(page, 'Lọc spam').getAttribute('aria-checked')) === 'true';
      expect(original['Lọc spam'], 'TH Demo A starts with spam on').toBe(true);
      await expect(platformSwitch(page, 'Lọc spam')).toHaveAttribute('aria-checked', 'true');

      // step 10: "Lọc spam" off at platform level (3 minutes), approved by the second admin
      const platformReason = `E2E F122 bước 10: tắt lọc spam cấp platform 3 phút ${tag}`;
      const platformExpiry = await shortExpiry(page, 3);
      await platformSwitch(page, 'Lọc spam').click();
      const dlg = page.getByRole('dialog', { name: /Lọc spam/ });
      await dlg.getByLabel('Lý do', { exact: true }).fill(platformReason);
      await dlg.getByRole('combobox', { name: /Tự bật lại sau/ }).click({ force: true });
      await openOptions(page).filter({ hasText: /^1 giờ$/ }).first().click();
      const queued = page.waitForResponse((r) => SWITCH_WRITE.test(new URL(r.url()).pathname) && r.request().method() !== 'GET', { timeout: 60_000 });
      await dlg.getByRole('button', { name: 'Gửi yêu cầu tắt', exact: true }).click();
      const q = await queued;
      expect(((await q.json()) as { status?: string }).status).toBe('pending_approval');
      expect((await q.request().allHeaders())['x-tenant-id'], 'platform level: no X-Tenant-Id').toBeUndefined();
      await dlg.getByRole('button', { name: 'Đóng', exact: true }).click();
      await page.unroute(SWITCH_WRITE);
      await approve(platformReason);
      await openSwitches(page);
      await expect(platformSwitch(page, 'Lọc spam')).toHaveAttribute('aria-checked', 'false', { timeout: 60_000 });
      const locked = tenantSwitch(page, 'Lọc spam');
      await expect(locked).toBeDisabled();
      await expect(locked).toHaveAttribute('aria-checked', 'false');
      await expect(locked.locator('xpath=..')).toContainText('Platform đang tắt');
      await expect(tenantSwitch(page, 'Phát hiện bắt nạt'), 'other steps of the tenant stay switchable').toBeEnabled();
      mark('step 10 locked by platform ok');

      // step 13 (platform level): after expires_at the step turns itself back on and the tenant row is unlocked
      const platformBack = await secondsAfterExpiry(page, platformExpiry(), 120, SWITCH_WRITE, async () =>
        (await platformSwitch(page, 'Lọc spam').getAttribute('aria-checked', { timeout: 10_000 }).catch(() => null)) === 'true' &&
        (await tenantSwitch(page, 'Lọc spam').isEnabled({ timeout: 10_000 }).catch(() => false)));
      test.info().annotations.push({ type: 'step-13', description: `platform spam back on ${platformBack} s after expires_at` });
      mark(`platform back on after ${platformBack} s`);

      // step 13 (tenant level): spam of TH Demo A off for 3 minutes → the school banner, gone ≤ 60 s after expires_at
      const tenantReason = `E2E F122 bước 13: tắt lọc spam TH Demo A 3 phút ${tag}`;
      const tenantExpiry = await shortExpiry(page, 3);
      const { dlg: tdlg, res } = await requestSwitch(page, 'Lọc spam', tenantReason, '1 giờ');
      expect(((await res.json()) as { status?: string }).status).toBe('pending_approval');
      await tdlg.getByRole('button', { name: 'Đóng', exact: true }).click();
      await page.unroute(SWITCH_WRITE);
      await approve(tenantReason);
      await withSession(browser, 'ad.truong.a', async ({ page: school }) => {
        const banner = school.getByTestId('moderation-disabled-banner');
        await expect
          .poll(async () => {
            await school.reload();
            return banner.waitFor({ state: 'visible', timeout: 15_000 }).then(() => true, () => false);
          }, { timeout: Math.max(30_000, tenantExpiry() - Date.now() - 10_000), intervals: [5_000] })
          .toBe(true);
        await expect(banner).toContainText('Đang tắt kiểm duyệt: Lọc spam — đến');
        const gone = await secondsAfterExpiry(school, tenantExpiry(), 120, /\/tenant\/chat\/moderation-status$/, async (body) =>
          moderationAllOn(body as ModerationStatusBody) && (await banner.count()) === 0);
        test.info().annotations.push({ type: 'step-13', description: `school banner gone ${gone} s after expires_at` });
        mark(`school banner gone after ${gone} s`);
        expect(gone, 'banner gone ≤ 60 s after expires_at (+ one 5 s reload)').toBeLessThanOrEqual(67);
      });
      await openSwitches(page);
      await expect(tenantSwitch(page, 'Lọc spam')).toHaveAttribute('aria-checked', 'true', { timeout: 60_000 });
    } finally {
      mark('finally');
      await admin.page.unroute(SWITCH_WRITE).catch(() => undefined);
      // the platform step first (turning it back on needs no approval), then TH Demo A (verified)
      await openSwitches(admin.page).catch(() => undefined);
      const p = platformSwitch(admin.page, 'Lọc spam');
      if ((await p.getAttribute('aria-checked').catch(() => 'true')) === 'false') {
        await p.click();
        const dlg = admin.page.getByRole('dialog', { name: /Lọc spam/ });
        await dlg.getByLabel('Lý do', { exact: true }).fill(`E2E F122 ${tag}: bật lại lọc spam cấp platform sau kiểm thử`);
        const back = admin.page.waitForResponse((r) => SWITCH_WRITE.test(new URL(r.url()).pathname) && r.request().method() !== 'GET', { timeout: 60_000 });
        await dlg.getByRole('button', { name: 'Bật lại', exact: true }).click();
        expect((await back).status()).toBe(200);
      }
      await expect(platformSwitch(admin.page, 'Lọc spam')).toHaveAttribute('aria-checked', 'true', { timeout: 60_000 });
      if (Object.keys(original).length) await cleanupSwitches(admin.page, admin2.page, original);
      await admin.close();
      await admin2.close();
    }
  });
});
