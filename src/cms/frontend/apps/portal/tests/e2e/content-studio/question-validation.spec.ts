// @F053 T026 — grade 1–3 read-aloud audio and length limits of the question editor on the REAL stack (OQ F051-9), as
// `cm.noidung` (platform content named `e2e-f053-<stamp>`, soft-deleted at the end):
//   AC-04 a grade-3 question without stem audio: "Gửi duyệt" locked and the blocker "Câu hỏi lớp 1–3 thiếu âm thanh
//         đọc đề (hoặc lý do miễn)." listed; the server refuses the same submit with 422 AUDIO_REQUIRED naming
//         /stem/audio_ref; a stem audio upload (synthetic WAV) shows the pipeline status; an exemption reason lifts
//         the lock;
//   AC-14 every text field is cut at its OpenAPI maxLength with a counter (option 1000, feedback 500,
//         misconception_tag 64, change note 500); a value over the limit forced into the request in flight is
//         refused by the server with 422 VALIDATION_FAILED and the portal maps it to the field.
// Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, problemCode, type DirectApi } from '../support/directApi';
import {
  BLOCKERS,
  F053,
  UPDATE_DRAFT,
  blockers,
  fillSingleChoice,
  uniqueMedia,
  openNewQuestion,
  runName,
  saveNewQuestion,
  routeDevObjectStorage,
  softDeleteQuestion,
  statusBar,
  textIn,
} from '../support/questionEditor';
import { openSession, type Session } from '../support/session';

const AUDIO_GATE = 'Câu hỏi lớp 1–3 thiếu âm thanh đọc đề (hoặc lý do miễn).';

test.describe('@F053 question editor: grade 1–3 audio and length limits (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let s: Session;
  let api: DirectApi;
  const created: string[] = [];

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, F053.accounts.author);
    await routeDevObjectStorage(s.page);
    api = directApi(s.page);
  });
  test.afterAll(async () => {
    for (const id of created) {
      if (!api?.ready()) break;
      test.info().annotations.push({ type: 'cleanup', description: `soft-delete ${id}: ${await softDeleteQuestion(api, id, null)}` });
    }
    await s?.close();
  });

  test('AC-04: grade 3 without stem audio → submit locked + listed; server 422 AUDIO_REQUIRED; exemption unlocks', async () => {
    test.setTimeout(6 * 60_000);
    const { page } = s;
    await openNewQuestion(page);
    await fillSingleChoice(page, { stem: runName('Khối 3: 6 × 7 = ?'), options: ['36', '42', '48', '54'], correct: 2, grade: 3 });
    const { id } = await saveNewQuestion(page);
    created.push(id);
    const bar = statusBar(page);
    await expect(blockers(page).getByRole('button', { name: AUDIO_GATE })).toBeVisible({ timeout: 30_000 });
    await expect(bar.getByRole('button', { name: 'Gửi duyệt', exact: true })).toBeDisabled();

    // the server enforces the same rule (CONTENT_MODEL §8.1)
    const draft = await api.call('GET', `/cms/learning/questions/${id}/versions/1`, { tenant: null }); // the version ETag guards the workflow
    const etag = draft.headers()['etag'];
    const submit = await api.call('POST', `/cms/learning/content/question/${id}/versions/1:transition`, {
      tenant: null,
      idempotent: true,
      headers: etag ? { 'if-match': etag } : {},
      body: { action: 'submit_review' },
    });
    expect(submit.status(), `submit_review without stem audio ${submit.status() === 422 ? '' : await submit.text()}`).toBe(422);
    expect(await problemCode(submit)).toBe('AUDIO_REQUIRED');
    expect(JSON.stringify(await submit.json()), 'field named in the Problem').toContain('audio_ref');

    // a stem audio upload goes through the media pipeline (status shown on the field)
    await page.getByRole('button', { name: 'Tải lên' }).first().click();
    const dialog = page.getByRole('dialog', { name: 'Tải lên tệp mới' });
    await expect(dialog).toBeVisible();
    await dialog.locator('input[type=file]').setInputFiles(uniqueMedia('audio'));
    await dialog.getByLabel('Giấy phép / nguồn').fill(F053.media.image.license);
    const presigned = page.waitForResponse((r) => /\/cms\/media:presign-upload$/.test(r.url()), { timeout: 60_000 });
    await dialog.getByRole('button', { name: 'Tải lên', exact: true }).click();
    expect((await presigned).status(), 'presignMediaUpload (audio)').toBeLessThan(300);
    const pipeline = page.getByText(/^(Đang kiểm tra|Đang xử lý|Sẵn sàng|Bị từ chối)/).first();
    await expect(pipeline).toBeVisible({ timeout: 60_000 });
    const final = page.getByText(/^(Sẵn sàng|Bị từ chối)/).first();
    const settled = await final.waitFor({ timeout: 2 * 60_000 }).then(() => true).catch(() => false);
    test.info().annotations.push({ type: 'audio pipeline', description: settled ? ((await final.textContent()) ?? '') : 'still processing after 2 min' });
    if (settled && (await final.textContent())?.startsWith('Sẵn sàng')) {
      await expect(blockers(page).getByRole('button', { name: AUDIO_GATE })).toHaveCount(0, { timeout: 30_000 });
      // back to the "no audio" case for the exemption check
      await page.getByRole('button', { name: 'Bỏ chọn' }).first().click();
      await expect(blockers(page).getByRole('button', { name: AUDIO_GATE })).toBeVisible({ timeout: 30_000 });
    }

    // an exemption reason lifts the lock
    await page.getByLabel('Lý do miễn âm thanh đọc đề').fill(F053.audioExemptReason);
    await expect(blockers(page).getByRole('button', { name: AUDIO_GATE })).toHaveCount(0, { timeout: 30_000 });
    await expect(page.getByRole('list', { name: BLOCKERS })).toHaveCount(0);
    await expect(bar.getByRole('button', { name: 'Gửi duyệt', exact: true })).toBeEnabled({ timeout: 60_000 });
  });

  test('AC-14: counters and maxLength on every text field; 422 VALIDATION_FAILED mapped to the field', async () => {
    test.setTimeout(5 * 60_000);
    const { page } = s;
    await openNewQuestion(page);
    const long = (n: number) => 'x'.repeat(n + 25);
    const option = textIn(page, 'Phương án 1');
    await option.fill(long(F053.limits.option));
    await expect(option).toHaveValue('x'.repeat(F053.limits.option));
    await expect(page.getByRole('group', { name: 'Phương án 1', exact: true }).getByText(`${F053.limits.option}/${F053.limits.option}`).first()).toBeVisible();
    const feedback = page.getByRole('textbox', { name: 'Phản hồi khi học sinh chọn phương án này (Tiếng Việt)' }).nth(1);
    await feedback.fill(long(F053.limits.feedback));
    await expect(feedback).toHaveValue('x'.repeat(F053.limits.feedback));
    const tag = page.getByRole('textbox', { name: 'Mã quan niệm sai (misconception_tag)' }).nth(1);
    await tag.fill(long(F053.limits.misconceptionTag));
    expect((await tag.inputValue()).length).toBe(F053.limits.misconceptionTag);
    const note = page.getByRole('textbox', { name: 'Ghi chú thay đổi' });
    await note.fill(long(F053.limits.changeNote));
    expect((await note.inputValue()).length).toBe(F053.limits.changeNote);
    await expect(page.getByText(`${F053.limits.changeNote} / ${F053.limits.changeNote}`).first()).toBeVisible();

    // a value over the limit forced into the request: the server refuses it and the portal shows it on the field
    const marker = runName('quá dài');
    await fillSingleChoice(page, { stem: marker, options: ['1', '2', '3', '4'], correct: 1, grade: 4 });
    const { id } = await saveNewQuestion(page);
    created.push(id);
    let forced = false;
    await page.route(UPDATE_DRAFT, async (route) => {
      const body = route.request().postData() ?? '';
      if (forced || route.request().method() !== 'PATCH' || !body.includes(marker)) return route.continue();
      forced = true;
      return route.continue({ postData: body.replace(marker, 'y'.repeat(F053.limits.stem + 1)) });
    });
    const refused = page.waitForResponse((r) => UPDATE_DRAFT.test(r.url()) && r.request().method() === 'PATCH' && r.status() === 422, { timeout: 90_000 });
    await textIn(page, 'Đề bài').fill(`${marker} (sửa)`);
    const res = await refused;
    expect(await problemCode(res)).toBe('VALIDATION_FAILED');
    expect(JSON.stringify(await res.json()), 'field path of the error').toMatch(/stem/);
    await page.unroute(UPDATE_DRAFT);
    await expect(page.getByText(/Giá trị không hợp lệ\.|Dữ liệu nhập chưa hợp lệ/).first()).toBeVisible({ timeout: 30_000 });
  });
});
