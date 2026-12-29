// @F057 T048 — the write scenarios of the quickstart on the REAL stack (OQ F051-9), as `sa.admin`:
//   F057-AC-07 clone wizard: a question of TH Demo A → PGD Demo: preview without conflict → createTenantClone (Idempotency-Key) →
//              job "Thành công" with its id_map; the copy belongs to PGD Demo, is a draft and is no longer tied to the source;
//   F057-AC-08 the source tenant is not offered as target, no student type is offered;
//   F057-AC-09 the soft-deleted question is in "Thùng rác" with its reason column; "Khôi phục" needs a reason →
//              restoreTrashItem (Idempotency-Key, X-Tenant-Id of the item) → the question is readable again;
//   F057-AC-16 a chat retention below the minimum of the server stays in the form;
//   F057-AC-23 the platform curfew: a wrong time and a missing reason are refused in the form, a change of one minute is saved
//              with a reason, a confirmation and If-Match; the window found before is put back and checked, also after a failure.
// The two questions belong to this run (`e2e-f057-<stamp>`) and are soft-deleted at the end. Needs EW_E2E_PORTAL_URL,
// EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Page } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, problemCode, type DirectApi } from '../support/directApi';
import { openOptions, openSelect, spaGoto } from '../support/nav';
import { waitReady } from '../support/platformAdmin';
import { fillSingleChoice, openNewQuestion, saveNewQuestion, softDeleteQuestion } from '../support/questionEditor';
import { openSession, type Session } from '../support/session';

const CLONES = /\/api\/v1\/admin\/tenant-clones(\?|$)/;
const PREVIEW = /\/api\/v1\/admin\/tenant-clones:preview$/;
const RESTORE = /\/api\/v1\/admin\/trash\/question\/[^/]+:restore$/;
const CURFEW = '/admin/settings/curfew';

interface Curfew {
  start: string;
  end: string;
}

/** Opens a searchable select, types and picks (the option list may still load). */
async function pick(page: Page, label: string, search: string, option: RegExp): Promise<void> {
  await openSelect(page, label);
  await page.keyboard.type(search);
  await openOptions(page).filter({ hasText: option }).first().click({ timeout: 30_000 });
}

test.describe('@F057 platform admin writes: clone, trash, settings (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  const stem = `e2e-f057-${Date.now().toString(36)} 3 + 4 = ?`;
  let admin: Session;
  let api: DirectApi;
  let source: { id: string; tenant: string } | undefined;
  let copy: { id: string; tenant: string } | undefined;
  let jobId: string | undefined;

  /** Reads the job and remembers its copy, so that the cleanup knows it even when the scenario failed half-way. */
  const readCopy = async () => {
    const job = await api.call('GET', `/admin/tenant-clones/${jobId!}`, { internal: true, tenant: null });
    const { id_map, target_tenant_id } = (await job.json()) as { id_map?: { source_id: string; clone_id: string }[]; target_tenant_id: string };
    const cloned = id_map?.find((m) => m.source_id === source!.id);
    if (cloned) copy = { id: cloned.clone_id, tenant: target_tenant_id };
  };

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    admin = await openSession(browser, 'sa.admin');
    const { page } = admin;
    api = directApi(page);
    await openNewQuestion(page);
    await fillSingleChoice(page, { stem, options: ['5', '6', '7', '8'], correct: 3, grade: 4 });
    await page.getByRole('combobox', { name: /^\*?\s*Tenant$/ }).click({ force: true });
    await openOptions(page).filter({ hasText: /TH Demo A/ }).first().click();
    const { id, response } = await saveNewQuestion(page);
    source = { id, tenant: response.request().headers()['x-tenant-id']! };
    expect(source.tenant, 'the question belongs to TH Demo A').toBeTruthy();
  });
  test.afterAll(async () => {
    test.setTimeout(2 * 60_000);
    try {
      if (jobId && !copy) await readCopy();
      for (const q of [source, copy]) if (q) expect([204, 404], 'cleanup: soft-delete the question').toContain(await softDeleteQuestion(api, q.id, q.tenant));
    } finally {
      await admin?.close();
    }
  });

  test('AC-07/08: a question of TH Demo A is cloned to PGD Demo; the copy is a draft of that tenant', async () => {
    test.setTimeout(4 * 60_000);
    const { page } = admin;
    await spaGoto(page, '/platform-admin/tenant-data');
    await page.getByRole('tab', { name: 'Clone giữa tenant' }).click();
    await pick(page, 'Tenant nguồn', 'th-demo-a', /th-demo-a/);
    await openSelect(page, 'Loại dữ liệu');
    await page.keyboard.type('Học sinh');
    await expect(openOptions(page).filter({ hasText: /Học sinh/ }), 'no student data type').toHaveCount(0);
    await page.keyboard.press('ControlOrMeta+a');
    await page.keyboard.type('Câu hỏi');
    await openOptions(page).filter({ hasText: /^Câu hỏi$/ }).first().click();
    await page.getByRole('combobox', { name: 'Mã bản ghi (UUID)', exact: true }).fill(source!.id);
    await page.keyboard.press('Enter');
    await page.getByRole('button', { name: 'Tiếp', exact: true }).click();

    await openSelect(page, 'Tenant đích');
    await expect(openOptions(page).first(), 'the tenants are loaded').toBeVisible({ timeout: 30_000 });
    await page.keyboard.type('th-demo-a');
    await expect(openOptions(page), 'the source is not a target').toHaveCount(0);
    await page.keyboard.press('ControlOrMeta+a');
    await page.keyboard.type('pgd-demo');
    await openOptions(page).filter({ hasText: /pgd-demo/ }).first().click({ timeout: 30_000 });
    const previewed = page.waitForResponse((r) => PREVIEW.test(r.url()), { timeout: 60_000 });
    await page.getByRole('button', { name: 'Tiếp', exact: true }).click();
    expect((await previewed).status(), 'previewTenantClone').toBe(200);
    await expect(page.getByTestId('clone-preview').getByText('Không có xung đột: có thể sang bước Chạy.')).toBeVisible({ timeout: 30_000 });
    await expect(page.getByTestId('clone-preview').getByText('Sẽ clone: 1')).toBeVisible();
    await page.getByRole('button', { name: 'Tiếp', exact: true }).click();
    await expect(page.getByText(/^Clone 1 bản ghi loại Câu hỏi từ /)).toBeVisible();

    const started = page.waitForResponse((r) => CLONES.test(r.url()) && r.request().method() === 'POST');
    await page.getByRole('button', { name: 'Chạy clone' }).click();
    const res = await started;
    expect(res.status(), 'createTenantClone').toBe(202);
    expect(res.request().headers()['idempotency-key'], 'Idempotency-Key').toBeTruthy();
    jobId = ((await res.json()) as { job_id: string }).job_id;
    await expect(page.getByTestId('clone-status')).toHaveText('Thành công', { timeout: 2 * 60_000 });
    const row = page.locator('tr.ant-table-row').filter({ hasText: source!.id });
    await expect(row).toBeVisible();

    await readCopy();
    if (!copy) throw new Error('the id_map has no entry for the source');
    await expect(row).toContainText(copy.id);
    const got = await api.call('GET', `/cms/learning/questions/${copy.id}`, { tenant: copy.tenant });
    expect(got.status(), 'the copy is readable in PGD Demo').toBe(200);
    const text = await got.text();
    expect(text).toContain(stem);
    expect(JSON.parse(text) as { status?: string }, 'the copy is a draft').toMatchObject({ status: 'draft' });
    expect((await api.call('GET', `/cms/learning/questions/${copy.id}`, { tenant: source!.tenant })).status(), 'not readable in the source tenant').toBe(404);
  });

  test('AC-09: the soft-deleted question is restored from the trash with a reason', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = admin;
    expect(await softDeleteQuestion(api, source!.id, source!.tenant), 'soft-delete').toBe(204);
    expect((await api.call('GET', `/cms/learning/questions/${source!.id}`, { tenant: source!.tenant })).status(), 'deleted').toBe(404);
    await spaGoto(page, '/platform-admin/trash');
    const row = page.locator('tr.ant-table-row').filter({ hasText: source!.id }); // the server names a deleted question by its id
    await expect(row).toBeVisible({ timeout: 60_000 });
    await expect(row).toContainText('TH Demo A');
    await expect(page.getByText('Xóa vĩnh viễn')).toHaveCount(0);
    await row.getByRole('button', { name: 'Khôi phục' }).click();
    const dialog = page.getByRole('dialog').filter({ hasText: 'Khôi phục' });
    const sent: string[] = [];
    page.on('request', (r) => {
      if (RESTORE.test(r.url())) sent.push(r.url());
    });
    await dialog.locator('.ant-modal-footer .ant-btn-primary').click();
    await expect(dialog.locator('.ant-form-item-explain-error').first(), 'the reason is mandatory').toBeVisible();
    expect(sent, 'nothing sent without a reason').toEqual([]);
    await dialog.getByRole('textbox').fill('Kiểm thử E2E F057: khôi phục');
    const restored = page.waitForResponse((r) => RESTORE.test(r.url()));
    await dialog.locator('.ant-modal-footer .ant-btn-primary').click();
    const res = await restored;
    expect(res.status(), `restoreTrashItem ${res.status() < 300 ? '' : await problemCode(res)}`).toBeLessThan(300);
    expect(res.request().headers()['idempotency-key'], 'Idempotency-Key').toBeTruthy();
    expect(res.request().headers()['x-tenant-id'], 'X-Tenant-Id of the item').toBe(source!.tenant);
    await expect(row).toHaveCount(0, { timeout: 30_000 });
    expect((await api.call('GET', `/cms/learning/questions/${source!.id}`, { tenant: source!.tenant })).status(), 'readable again').toBe(200);
  });

  test('AC-16/23: settings refuse wrong values; the platform curfew is changed with a reason and put back', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = admin;
    await spaGoto(page, '/platform-admin/system-settings');
    await waitReady(api);
    let etag = '';
    const read = async (): Promise<Curfew> => {
      const r = await api.call('GET', CURFEW, { internal: true, tenant: null });
      expect(r.status(), 'getPlatformCurfewSettings').toBe(200);
      etag = r.headers()['etag'] ?? '';
      return (await r.json()) as Curfew;
    };
    const puts: string[] = [];
    page.on('request', (r) => {
      if (r.method() === 'PUT' && /\/admin\/settings\//.test(r.url())) puts.push(r.url());
    });
    const card = (title: string) => page.locator('.ant-card').filter({ has: page.locator('.ant-card-head-title', { hasText: title }) });

    const chat = card('Thời hạn lưu chat gameplay');
    const days = chat.getByRole('spinbutton', { name: 'Số ngày lưu chat gameplay' });
    await expect(days).toBeEnabled({ timeout: 60_000 });
    const kept = await days.inputValue();
    await days.fill('1');
    await chat.getByLabel('Lý do').fill('Kiểm thử E2E F057');
    await chat.getByRole('button', { name: 'Lưu' }).click();
    await expect(chat.locator('.ant-form-item-explain-error').filter({ hasText: 'Tối thiểu' })).toBeVisible();
    await days.fill(kept);
    await chat.getByLabel('Lý do').fill('');

    const curfew = card('Giờ giới nghiêm platform');
    const end = curfew.getByRole('textbox', { name: 'Kết thúc (HH:MM)' });
    const reason = curfew.getByLabel('Lý do');
    const save = curfew.getByRole('button', { name: 'Lưu' });
    const before = await read();
    await expect(end).toHaveValue(before.end);
    await end.fill('25:00');
    await reason.fill('Kiểm thử E2E F057');
    await save.click();
    await expect(curfew.getByText('Nhập giờ dạng HH:MM (00:00–23:59).')).toBeVisible();
    const [h, m] = before.end.split(':') as [string, string];
    const changed = `${h}:${String(Number(m) === 59 ? 58 : Number(m) + 1).padStart(2, '0')}`;
    await end.fill(changed);
    await reason.fill('');
    await save.click();
    await expect(curfew.locator('.ant-form-item-explain-error').first(), 'the reason is mandatory').toBeVisible();
    expect(puts, 'nothing saved without a valid form').toEqual([]);

    const put = async (value: string, why: string) => {
      await end.fill(value);
      await reason.fill(why);
      await save.click();
      const confirm = page.getByRole('dialog').filter({ hasText: 'Lưu giờ giới nghiêm platform?' });
      await expect(confirm).toContainText('mọi học sinh của mọi tenant bị chặn');
      const saved = page.waitForResponse((r) => r.url().endsWith(CURFEW) && r.request().method() === 'PUT');
      await confirm.getByRole('button', { name: 'Xác nhận' }).click();
      const res = await saved;
      expect(res.status(), 'putPlatformCurfewSettings').toBeLessThan(300);
      return res;
    };
    try {
      const res = await put(changed, 'Kiểm thử E2E F057: đổi giờ giới nghiêm một phút');
      expect(res.request().headers()['if-match'], 'If-Match').toBeTruthy();
      expect(await read()).toMatchObject({ start: before.start, end: changed });
      await expect(curfew.getByTestId('curfew-range')).toContainText(changed);
    } finally {
      const now = await read();
      if (now.end !== before.end || now.start !== before.start) {
        const r = await api.call('PUT', CURFEW, {
          internal: true,
          tenant: null,
          headers: { 'if-match': etag },
          body: { start: before.start, end: before.end, reason: 'Kiểm thử E2E F057: khôi phục giờ giới nghiêm' },
        });
        expect(r.status(), `restore the curfew ${r.status() < 300 ? '' : await problemCode(r)}`).toBeLessThan(300);
      }
      expect(await read(), 'curfew restored').toMatchObject({ start: before.start, end: before.end });
    }
  });
});
