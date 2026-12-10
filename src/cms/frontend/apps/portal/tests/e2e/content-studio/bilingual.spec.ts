// @F053 T042 — bilingual fields of the question editor on the REAL stack (OQ F051-9), `cm.noidung` (author) and
// `cm.duyet` (reviewer), platform content named `e2e-f053-<stamp>`, soft-deleted at the end:
//   AC-21 every learning text field has two columns, the `content_language` column (Tiếng Việt) first and labelled
//         "Gốc"; below the large breakpoint the field becomes tabs VI | EN;
//   AC-22 a badge per field: "Đủ" (both), "Thiếu bản dịch" (no en), "Thiếu bản gốc" (no vi);
//   AC-23 a missing original (vi) locks "Gửi duyệt" with the field listed — clicking the entry moves the focus to the
//         field; the server answers the same submit with 422 TRANSLATION_INCOMPLETE;
//   AC-24 only optional translations missing: submit allowed, the publish dialog warns "partial" and the publish goes
//         through ("Đã xuất bản v1");
//   AC-25 (Removed, ADR-0097) negative check only: no "Xuất file dịch" / "Nhập file dịch" button.
// Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, problemCode, type DirectApi } from '../support/directApi';
import { spaGoto } from '../support/nav';
import {
  F053,
  PUBLISH,
  TRANSITION,
  UPDATE_DRAFT,
  blockers,
  fillSingleChoice,
  openNewQuestion,
  questionUrl,
  runName,
  saveNewQuestion,
  softDeleteQuestion,
  statusBar,
  textIn,
} from '../support/questionEditor';
import { openSession, type Session } from '../support/session';

const ORIGINAL_MISSING = 'Đề bài chưa có nội dung theo ngôn ngữ gốc.';
const PARTIAL = 'Một số trường chưa có bản dịch (trạng thái bản dịch: Thiếu). Vẫn có thể xuất bản.';

test.describe('@F053 bilingual question fields (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let s: Session;
  let api: DirectApi;
  let questionId: string | undefined;
  const stem = runName('Thủ đô của Việt Nam là?');

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, F053.accounts.author);
    api = directApi(s.page);
  });
  test.afterAll(async () => {
    if (questionId && api?.ready()) test.info().annotations.push({ type: 'cleanup', description: `soft-delete ${questionId}: ${await softDeleteQuestion(api, questionId, null)}` });
    if (s) await s.page.setViewportSize({ width: 1440, height: 900 }).catch(() => undefined);
    await s?.close();
  });

  test('AC-21/22/25: vi column first with "Gốc", badges Đủ / Thiếu bản dịch / Thiếu bản gốc, no translation file buttons', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = s;
    await page.setViewportSize({ width: 1440, height: 900 });
    await openNewQuestion(page);
    const group = page.getByRole('group', { name: 'Đề bài', exact: true });
    const vi = textIn(page, 'Đề bài', 'Tiếng Việt');
    const en = textIn(page, 'Đề bài', 'Tiếng Anh');
    const [viBox, enBox] = [await vi.boundingBox(), await en.boundingBox()];
    expect(viBox!.x, 'original (vi) column before en').toBeLessThan(enBox!.x);
    await expect(group.getByText('Gốc', { exact: true }).first()).toBeVisible();

    await fillSingleChoice(page, { stem, options: ['Hà Nội', 'Huế', 'Đà Nẵng', 'Cần Thơ'], correct: 1, grade: 5 });
    await en.fill('e2e-f053 What is the capital of Viet Nam?');
    await expect(group.getByText('Đủ', { exact: true }).first()).toBeVisible();
    await expect(page.getByRole('group', { name: 'Phương án 1', exact: true }).getByText('Thiếu bản dịch', { exact: true }).first()).toBeVisible();
    await vi.fill('');
    await expect(group.getByText('Thiếu bản gốc', { exact: true }).first()).toBeVisible();
    await vi.fill(stem);
    await expect(page.getByRole('button', { name: /Xuất file dịch|Nhập file dịch/ })).toHaveCount(0);
  });

  test('AC-23: missing original → submit locked, entry jumps to the field; server 422 TRANSLATION_INCOMPLETE', async () => {
    test.setTimeout(4 * 60_000);
    const { page } = s;
    const saved = await saveNewQuestion(page);
    questionId = saved.id;
    const patched = page.waitForResponse((r) => UPDATE_DRAFT.test(r.url()) && r.request().method() === 'PATCH', { timeout: 90_000 });
    await textIn(page, 'Đề bài').fill('');
    expect((await patched).status()).toBeLessThan(300);
    const entry = blockers(page).getByRole('button', { name: ORIGINAL_MISSING });
    await expect(entry).toBeVisible({ timeout: 30_000 });
    await expect(statusBar(page).getByRole('button', { name: 'Gửi duyệt', exact: true })).toBeDisabled();
    await page.getByRole('heading', { level: 1 }).click();
    await entry.click();
    await expect(textIn(page, 'Đề bài')).toBeFocused();

    const got = await api.call('GET', `/cms/learning/questions/${questionId}/versions/1`, { tenant: null });
    const etag = got.headers()['etag'];
    const submit = await api.call('POST', `/cms/learning/content/question/${questionId}/versions/1:transition`, {
      tenant: null,
      idempotent: true,
      headers: etag ? { 'if-match': etag } : {},
      body: { action: 'submit_review' },
    });
    expect(submit.status(), `submit_review without the original ${submit.status() === 422 ? '' : await submit.text()}`).toBe(422);
    expect(await problemCode(submit)).toBe('TRANSLATION_INCOMPLETE');

    const back = page.waitForResponse((r) => UPDATE_DRAFT.test(r.url()) && r.request().method() === 'PATCH' && r.status() < 300, { timeout: 90_000 });
    await textIn(page, 'Đề bài').fill(stem);
    await back;
    await expect(entry).toHaveCount(0, { timeout: 30_000 });
  });

  test('AC-21: below the large breakpoint the field becomes tabs VI | EN', async () => {
    const { page } = s;
    await page.setViewportSize({ width: 900, height: 900 });
    const group = page.getByRole('group', { name: 'Đề bài', exact: true });
    await expect(group.getByRole('tab', { name: /VI/ })).toBeVisible({ timeout: 30_000 });
    await expect(group.getByRole('tab', { name: /EN/ })).toBeVisible();
    const [viTab, enTab] = [await group.getByRole('tab', { name: /VI/ }).boundingBox(), await group.getByRole('tab', { name: /EN/ }).boundingBox()];
    expect(viTab!.x, 'original tab first').toBeLessThan(enTab!.x);
    await page.setViewportSize({ width: 1440, height: 900 });
    await expect(textIn(page, 'Đề bài', 'Tiếng Anh')).toBeVisible({ timeout: 30_000 });
  });

  test('AC-24: only optional translations missing → submit, then publish with the "partial" warning', async ({ browser }) => {
    test.setTimeout(5 * 60_000);
    const { page } = s;
    await expect(page.getByText(PARTIAL).first()).toBeVisible({ timeout: 30_000 });
    const bar = statusBar(page);
    await expect(bar.getByRole('button', { name: 'Gửi duyệt', exact: true })).toBeEnabled({ timeout: 60_000 });
    const submitted = page.waitForResponse((r) => TRANSITION.test(r.url()), { timeout: 60_000 });
    await bar.getByRole('button', { name: 'Gửi duyệt', exact: true }).click();
    expect((await submitted).status(), 'submit_review with only translations missing').toBeLessThan(300);

    const reviewer = await openSession(browser, F053.accounts.reviewer);
    try {
      const rp = reviewer.page;
      await spaGoto(rp, questionUrl(questionId!));
      const rbar = statusBar(rp);
      const approved = rp.waitForResponse((r) => TRANSITION.test(r.url()), { timeout: 60_000 });
      await rbar.getByRole('button', { name: 'Duyệt' }).click({ timeout: 60_000 });
      expect((await approved).status()).toBeLessThan(300);
      await rbar.getByRole('button', { name: 'Xuất bản ngay' }).click({ timeout: 30_000 });
      const dialog = rp.getByRole('dialog', { name: 'Xuất bản ngay' });
      await expect(dialog).toBeVisible();
      await expect(dialog.getByText(/bản dịch|partial/i).first()).toBeVisible();
      const published = rp.waitForResponse((r) => PUBLISH.test(r.url()), { timeout: 60_000 });
      await dialog.getByRole('button', { name: 'Xuất bản', exact: true }).click();
      expect((await published).status(), 'publish with translation_status partial').toBeLessThan(300);
      await expect(rbar.getByText('Đã xuất bản v1')).toBeVisible({ timeout: 30_000 });
    } finally {
      await reviewer.close();
    }
  });
});
