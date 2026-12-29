// @F057 T019 — a platform record assigned to tenants, on the REAL stack (OQ F051-9), as `sa.admin`:
//   F057-AC-05 "Gán cho tenant" of a platform question → TH Demo A + PGD Demo in one assignToTenants (Idempotency-Key, no
//              X-Tenant-Id); the tab "Tenant được gán" lists both (listTenantAssignments);
//   F057-AC-20 the answer of the first request is lost on the way back → the portal retries with the same Idempotency-Key and the
//              question is still assigned once to each tenant;
//   TC-CMS-ASG-02 `ad.truong.a` (th-demo-a) reads it as "Từ EduWorld": no input to edit, no Lưu / Gửi duyệt / new draft, and
//              the server refuses its write with 403;
//   F057-AC-06 "Gỡ gán" names the consequence (history and assigned work stay) → unassignFromTenants with an
//              Idempotency-Key; the tenant gets "Không tìm thấy" and the server answers 404.
// The question belongs to this run (written by `cm.noidung`, approved and published by `cm.duyet`, `e2e-f057-<stamp>`): no
// assignment of the shared content is touched. It is unassigned and soft-deleted at the end, also after a failure.
// Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Request } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, type DirectApi } from '../support/directApi';
import { openOptions, openSelect, spaGoto } from '../support/nav';
import { assignedTenants, publishPlatformQuestion, waitReady, removePlatformQuestion } from '../support/platformAdmin';
import { F053, questionUrl, statusBar, textIn } from '../support/questionEditor';
import { openSession, type Session } from '../support/session';

const ASSIGNMENTS = /\/api\/v1\/admin\/tenant-assignments(\?|$)/;

test.describe('@F057 platform content assigned to tenants (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  const stem = `e2e-f057-${Date.now().toString(36)} 2 + 4 = ?`;
  let admin: Session;
  let adminApi: DirectApi;
  let questionId: string | undefined;
  let tenantA: string;
  let tenantB: string;

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(5 * 60_000);
    // the System Admin first: the cleanup needs its session even when the question is only half way through the workflow
    admin = await openSession(browser, 'sa.admin');
    adminApi = directApi(admin.page);
    await spaGoto(admin.page, '/platform-admin/tenant-data');
    await waitReady(adminApi);
    const author = await openSession(browser, F053.accounts.author);
    const reviewer = await openSession(browser, F053.accounts.reviewer);
    try {
      const authorApi = directApi(author.page);
      const reviewerApi = directApi(reviewer.page);
      await spaGoto(reviewer.page, '/content-studio/question-bank');
      await waitReady(reviewerApi);
      await publishPlatformQuestion({ page: author.page, api: authorApi }, reviewerApi, stem, (id) => (questionId = id));
    } finally {
      await author.close();
      await reviewer.close();
    }
  });

  test.afterAll(async () => {
    test.setTimeout(2 * 60_000);
    try {
      if (questionId && adminApi?.ready()) {
        const left = await assignedTenants(adminApi, 'question', questionId);
        if (left.length) {
          const r = await adminApi.call('DELETE', '/admin/tenant-assignments', { internal: true, tenant: null, idempotent: true, body: { resource_type: 'question', resource_id: questionId, tenant_ids: left, reason: 'e2e-f057 cleanup' } });
          expect(r.status(), 'cleanup: unassign').toBeLessThan(300);
        }
        expect(await assignedTenants(adminApi, 'question', questionId), 'no assignment left').toEqual([]);
        expect([204, 404], 'cleanup: unpublish and soft-delete the question').toContain(await removePlatformQuestion(adminApi, questionId));
      }
    } finally {
      await admin?.close();
    }
  });

  test('AC-05/20: assign to two tenants; a lost answer is retried with the same Idempotency-Key', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = admin;
    await openSelect(page, 'Loại dữ liệu');
    await page.keyboard.type('Câu hỏi');
    await openOptions(page).filter({ hasText: /^Câu hỏi$/ }).first().click();
    await page.getByLabel('Mã bản ghi (UUID)').fill(questionId!);
    const listed = page.waitForResponse((r) => ASSIGNMENTS.test(r.url()) && r.request().method() === 'GET');
    await page.getByRole('button', { name: 'Xem tenant được gán' }).click();
    expect((await listed).status(), 'listTenantAssignments').toBe(200);
    const tab = page.getByRole('region', { name: 'Tenant được gán' });
    await expect(tab.getByText('Dữ liệu này chưa gán cho tenant nào')).toBeVisible();

    await tab.getByRole('button', { name: 'Gán cho tenant' }).click();
    const dialog = page.getByRole('dialog', { name: 'Gán dữ liệu platform cho tenant' });
    const tenants = dialog.getByRole('combobox', { name: 'Tenant', exact: true });
    // the input is read only until the list is open, and a click during the opening of the dialog can be lost
    await expect(async () => {
      if ((await tenants.getAttribute('aria-expanded')) !== 'true') await tenants.click({ force: true });
      await expect(tenants).toHaveAttribute('aria-expanded', 'true', { timeout: 2_000 });
    }).toPass({ timeout: 30_000 });
    for (const [code, name] of [['th-demo-a', /th-demo-a/], ['pgd-demo', /pgd-demo/]] as const) {
      await page.keyboard.press('ControlOrMeta+a'); // a pick keeps the search text
      await page.keyboard.type(code);
      await openOptions(page).filter({ hasText: name }).first().click();
    }
    await page.keyboard.press('Escape');

    const sent: Request[] = [];
    let lost = false;
    await page.route(ASSIGNMENTS, async (route) => {
      if (route.request().method() !== 'POST') return route.continue();
      sent.push(route.request());
      if (lost) return route.continue();
      lost = true;
      const done = await route.fetch(); // the server did the work…
      expect(done.status(), 'assignToTenants (answer lost)').toBe(200);
      return route.abort('connectionreset'); // …the browser never hears of it
    });
    const ok = dialog.getByRole('button', { name: 'Xác nhận' });
    // the client of the portal repeats the request by itself after a network error (shared/api/middleware/retry.ts)
    const retried = page.waitForResponse((r) => ASSIGNMENTS.test(r.url()) && r.request().method() === 'POST');
    await ok.click();
    const res = await retried;
    await page.unroute(ASSIGNMENTS);
    expect(res.status(), 'assignToTenants (retry)').toBe(200);
    const keys = sent.map((r) => r.headers()['idempotency-key']);
    expect(keys.length).toBeGreaterThanOrEqual(2);
    expect(keys[0], 'Idempotency-Key').toBeTruthy();
    expect(new Set(keys).size, 'the retry keeps the Idempotency-Key').toBe(1);
    for (const r of sent) expect(r.headers()['x-tenant-id'], 'platform data: no X-Tenant-Id').toBeUndefined();
    const body = sent[0]!.postDataJSON() as { resource_type: string; resource_id: string; tenant_ids: string[] };
    expect(body).toMatchObject({ resource_type: 'question', resource_id: questionId });
    expect(body.tenant_ids).toHaveLength(2);
    [tenantA, tenantB] = body.tenant_ids as [string, string];

    await expect(dialog).toBeHidden({ timeout: 30_000 });
    await expect(tab.locator('tr.ant-table-row')).toHaveCount(2, { timeout: 30_000 });
    await expect(tab.locator('tr.ant-table-row').filter({ hasText: 'TH Demo A' })).toHaveCount(1);
    await expect(tab.locator('tr.ant-table-row').filter({ hasText: 'PGD Demo' })).toHaveCount(1);
    expect(await assignedTenants(adminApi, 'question', questionId!), 'one assignment per tenant').toEqual([tenantA, tenantB].sort());
  });

  test('TC-CMS-ASG-02 / AC-06: ad.truong.a reads it only; after "Gỡ gán" it is gone for the tenant', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    const school = await openSession(browser, 'ad.truong.a');
    try {
      const { page } = school;
      const api = directApi(page);
      await spaGoto(page, '/content-studio/question-bank');
      await waitReady(api);
      await spaGoto(page, questionUrl(questionId!));
      await expect(page.getByTestId('assigned-badge')).toHaveText('Từ EduWorld', { timeout: 60_000 });
      await expect(textIn(page, 'Đề bài')).toHaveValue(stem);
      await expect(textIn(page, 'Đề bài')).not.toBeEditable();
      const bar = statusBar(page);
      for (const name of ['Lưu', 'Gửi duyệt', 'Xuất bản ngay']) await expect(bar.getByRole('button', { name, exact: true }), name).toHaveCount(0);
      await expect(bar.getByRole('button', { name: /Tạo bản nháp/ })).toHaveCount(0);

      const got = await api.call('GET', `/cms/learning/questions/${questionId}`);
      expect(got.status(), 'assigned: readable by the tenant').toBe(200);
      const etag = got.headers()['etag'];
      const write = await api.call('PATCH', `/cms/learning/questions/${questionId}/versions/1`, { body: { difficulty: 3 }, idempotent: true, headers: { 'content-type': 'application/merge-patch+json', ...(etag ? { 'if-match': etag } : {}) } });
      expect(write.status(), 'the tenant writes platform content').toBe(403);

      // AC-06 on the System Admin side
      const tab = admin.page.getByRole('region', { name: 'Tenant được gán' });
      await tab.locator('tr.ant-table-row').filter({ hasText: 'TH Demo A' }).getByRole('button', { name: 'Gỡ gán' }).click();
      const dialog = admin.page.getByRole('dialog').filter({ hasText: 'Gỡ gán khỏi' });
      await expect(dialog).toContainText('Lịch sử học tập và bài đã giao giữ nguyên.');
      await dialog.getByLabel('Lý do').fill('Kiểm thử E2E F057: gỡ gán');
      const removed = admin.page.waitForResponse((r) => ASSIGNMENTS.test(r.url()) && r.request().method() === 'DELETE');
      await dialog.getByRole('button', { name: 'Xác nhận' }).click();
      const res = await removed;
      expect(res.status(), 'unassignFromTenants').toBeLessThan(300);
      expect(res.request().headers()['idempotency-key']).toBeTruthy();
      expect((res.request().postDataJSON() as { tenant_ids: string[] }).tenant_ids).toEqual([tenantA]);
      await expect(tab.locator('tr.ant-table-row').filter({ hasText: 'TH Demo A' })).toHaveCount(0, { timeout: 30_000 });
      await expect(tab.locator('tr.ant-table-row').filter({ hasText: 'PGD Demo' })).toHaveCount(1);

      await spaGoto(page, '/content-studio/question-bank');
      await expect(page.getByRole('heading', { name: 'Ngân hàng câu hỏi', level: 1 })).toBeVisible({ timeout: 30_000 });
      await expect.poll(async () => (await api.call('GET', `/cms/learning/questions/${questionId}`)).status(), { timeout: 60_000, message: 'no longer readable by the tenant' }).toBe(404);
      await page.reload(); // drops the copy the browser kept
      await spaGoto(page, questionUrl(questionId!));
      await expect(page.getByText('Không tìm thấy câu hỏi')).toBeVisible({ timeout: 60_000 });
    } finally {
      await school.close();
    }
  });
});
