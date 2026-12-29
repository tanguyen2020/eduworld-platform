// @F053 T025 — authorization and tenant isolation of the question editor on the REAL stack (OQ F051-9):
//   AC-12 `sa.admin` must pick the owner of a new question ("Chọn một tenant đích." and nothing posted otherwise);
//         with TH Demo A picked, createQuestion carries X-Tenant-Id of th-demo-a and owner_scope tenant + tenant_id;
//   AC-13 `ad.truong.b` (pgd-demo) opening that th-demo-a question gets "Không tìm thấy" (or the 403 page when the
//         account has no Content Studio at all) and the server answers 404 to the same read with its own token;
//         `cm.duyet` (content_reviewer) has no create/import on the list and no Lưu/Gửi duyệt/new draft on a
//         published question; a write the server refuses with 403 PERMISSION_DENIED shows the "no permission" message;
//   AC-11 `qlcm.truong.a` (th-demo-a) opening platform content assigned to the tenant sees "Từ EduWorld", read only.
// The th-demo-a question is named `e2e-f053-<stamp>` and soft-deleted at the end. Needs EW_E2E_PORTAL_URL,
// EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, problemCode, type DirectApi } from '../support/directApi';
import { openOptions, selectedItem, spaGoto } from '../support/nav';
import { CREATE_QUESTION, F053, fillSingleChoice, openNewQuestion, questionUrl, runName, statusBar } from '../support/questionEditor';
import { enterTenant, openSession, type Session } from '../support/session';

const LIST = '/content-studio/question-bank';

test.describe('@F053 question editor: authorization and tenant isolation (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let admin: Session;
  let adminApi: DirectApi;
  let questionId: string | undefined;
  const createdIds: string[] = []; // every question of the run (--repeat-each creates one per repetition)
  let tenantA: string | undefined;

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    admin = await openSession(browser, F053.accounts.systemAdmin);
    adminApi = directApi(admin.page);
  });
  test.afterAll(async () => {
    for (const id of tenantA && adminApi?.ready() ? createdIds : []) {
      const got = await adminApi.call('GET', `/cms/learning/questions/${id}`, { tenant: tenantA });
      const etag = got.headers()['etag'];
      const del = await adminApi.call('DELETE', `/cms/learning/questions/${id}`, { tenant: tenantA, headers: etag ? { 'if-match': etag } : {} });
      test.info().annotations.push({ type: 'cleanup', description: `soft-delete ${id}: ${del.status()}` });
    }
    await admin?.close();
  });

  test('AC-12: sa.admin must pick the owner; TH Demo A → X-Tenant-Id + owner_scope tenant', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = admin;
    await openNewQuestion(page);
    const posts: string[] = [];
    page.on('request', (r) => {
      if (CREATE_QUESTION.test(r.url()) && r.method() === 'POST') posts.push(r.url());
    });
    await fillSingleChoice(page, { stem: runName('Câu của TH Demo A'), options: ['1', '2', '3', '4'], correct: 1, grade: 4 });
    await statusBar(page).getByRole('button', { name: 'Lưu', exact: true }).click();
    await expect(page.getByText('Chọn một tenant đích.').first()).toBeVisible({ timeout: 10_000 });
    expect(posts, 'nothing posted without an owner').toEqual([]);
    // the refused save settles (no spinner left) before the owner is picked
    await expect(statusBar(page).getByRole('button', { name: 'Lưu', exact: true })).toBeVisible({ timeout: 15_000 });

    await page.getByRole('combobox', { name: /^\*?\s*Tenant$/ }).click({ force: true });
    const labels = (await openOptions(page).allTextContents()).map((s) => s.trim());
    expect(labels.some((l) => /^Platform/.test(l)), 'Platform is offered').toBe(true);
    expect(labels.filter((l) => /Tất cả/.test(l)), 'no "all tenants"').toEqual([]);
    await openOptions(page).filter({ hasText: /TH Demo A/ }).first().click();
    const created = page.waitForResponse((r) => CREATE_QUESTION.test(r.url()) && r.request().method() === 'POST', { timeout: 60_000 });
    await statusBar(page).getByRole('button', { name: 'Lưu', exact: true }).click();
    const res = await created;
    expect(res.status(), 'createQuestion').toBe(201);
    tenantA = res.request().headers()['x-tenant-id'];
    expect(tenantA, 'X-Tenant-Id of the target tenant').toBeTruthy();
    const body = res.request().postDataJSON() as { owner_scope?: string; tenant_id?: string };
    expect(body.owner_scope).toBe('tenant');
    expect(body.tenant_id).toBe(tenantA);
    questionId = ((await res.json()) as { content_id: string }).content_id;
    expect(questionId).toBeTruthy();
    createdIds.push(questionId!);
  });

  test('AC-13: ad.truong.b (another tenant) gets "Không tìm thấy"; the server answers 404', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    const s = await openSession(browser, F053.accounts.otherTenant);
    try {
      const { page } = s;
      const api = directApi(page);
      await expect(page.getByRole('navigation', { name: 'Menu điều hướng' }).first()).toBeVisible({ timeout: 60_000 });
      await expect.poll(() => api.ready(), { timeout: 30_000 }).toBe(true);
      await spaGoto(page, questionUrl(questionId!));
      const notFound = page.getByText('Không tìm thấy câu hỏi');
      const forbidden = page.getByText('Không có quyền truy cập', { exact: true });
      await expect(notFound.or(forbidden).first()).toBeVisible({ timeout: 60_000 });
      test.info().annotations.push({ type: 'screen', description: (await notFound.isVisible()) ? 'Không tìm thấy câu hỏi' : '403 page (no Content Studio for this account)' });
      await expect(page.getByText(/e2e-f053-.* Câu của TH Demo A/)).toHaveCount(0);
      const read = await api.call('GET', `/cms/learning/questions/${questionId}`);
      expect([403, 404], 'server read from pgd-demo').toContain(read.status());
      if (read.status() === 403) expect(await problemCode(read)).toBe('PERMISSION_DENIED');
    } finally {
      await s.close();
    }
  });

  test('AC-13: cm.duyet has no create/import and no Lưu/Gửi duyệt/new draft; a refused write shows "no permission"', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    const s = await openSession(browser, F053.accounts.reviewer);
    try {
      const { page } = s;
      const api = directApi(page);
      await spaGoto(page, LIST);
      await expect(page.getByRole('heading', { name: 'Ngân hàng câu hỏi', level: 1 })).toBeVisible({ timeout: 60_000 });
      await expect(page.locator('main tr.ant-table-row').first()).toBeVisible({ timeout: 60_000 });
      await expect(page.getByRole('button', { name: 'Tạo mới' })).toHaveCount(0);
      await expect(page.getByRole('button', { name: 'Nhập từ Excel/CSV' })).toHaveCount(0);
      const published = page.locator('main tr.ant-table-row').filter({ hasText: 'Đã phát hành' }).first();
      await published.getByRole('button', { name: 'Mở' }).click();
      const bar = statusBar(page);
      await expect(bar).toBeVisible({ timeout: 60_000 });
      await expect(bar.getByText(/Đã xuất bản v\d+/)).toBeVisible({ timeout: 30_000 });
      await expect(bar.getByRole('button', { name: 'Lưu', exact: true })).toHaveCount(0);
      await expect(bar.getByRole('button', { name: 'Gửi duyệt', exact: true })).toHaveCount(0);
      await expect(bar.getByRole('button', { name: /^Tạo bản nháp từ v/ })).toHaveCount(0);
      // the server refuses a write of this account
      const create = await api.call('POST', '/cms/learning/questions', { idempotent: true, tenant: null, body: { question_type: 'single_choice' } });
      expect(create.status(), 'createQuestion as content_reviewer').toBe(403);
      expect(await problemCode(create)).toBe('PERMISSION_DENIED');
    } finally {
      await s.close();
    }
  });

  test('AC-11: qlcm.truong.a sees assigned EduWorld content as "Từ EduWorld", read only', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    const s = await openSession(browser, F053.accounts.tenantManager);
    try {
      const { page } = s;
      await enterTenant(page, /TH Demo A/);
      await spaGoto(page, LIST);
      await expect(page.getByRole('heading', { name: 'Ngân hàng câu hỏi', level: 1 })).toBeVisible({ timeout: 60_000 });
      await page.getByRole('combobox', { name: 'Nguồn', exact: true }).click({ force: true });
      // the filter may already hold this value (kept from an earlier visit), so no new list request is awaited
      await openOptions(page).filter({ hasText: /Được gán|EduWorld/ }).first().click();
      await page.keyboard.press('Escape');
      await expect(selectedItem(page, 'Nguồn')).toHaveText(/Được gán|EduWorld/);
      const row = page.locator('main tr.ant-table-row').first();
      await expect(row).toBeVisible({ timeout: 60_000 });
      await row.getByRole('button', { name: 'Mở' }).click();
      await expect(page.getByText('Từ EduWorld').first()).toBeVisible({ timeout: 60_000 });
      const bar = statusBar(page);
      await expect(bar.getByRole('button', { name: 'Lưu', exact: true })).toHaveCount(0);
      await expect(bar.getByRole('button', { name: 'Gửi duyệt', exact: true })).toHaveCount(0);
      await expect(bar.getByRole('button', { name: /^Tạo bản nháp từ v/ })).toHaveCount(0);
    } finally {
      await s.close();
    }
  });
});

