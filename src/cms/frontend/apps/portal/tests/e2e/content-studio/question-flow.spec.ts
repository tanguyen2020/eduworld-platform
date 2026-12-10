// @F053 T024 — author → review → publish of a question on the REAL stack (OQ F051-9), platform content of
// `cm.noidung` (author) and `cm.duyet` (reviewer), every item named `e2e-f053-<stamp>` and soft-deleted at the end:
//   AC-01 the "Dạng câu hỏi" select offers the 11 types of QuestionType and each one shows its own form;
//   AC-05 an image block takes a new upload (presignMediaUpload + PUT + complete) only with "Giấy phép / nguồn" and
//         "Mô tả ảnh (alt)", and shows the pipeline status until "Sẵn sàng" (or "Bị từ chối");
//   AC-06 a saved draft autosaves with updateQuestionDraft + If-Match and shows "Đã lưu lúc HH:mm";
//   AC-07 the same draft changed in a second tab: the first tab's next save gets 412/409 → banner "Người khác đã sửa
//         bản nháp này", autosave stops, the local text stays, nothing is overwritten;
//   AC-09 "Gửi duyệt" → transition submit_review (If-Match + Idempotency-Key), the author never sees Duyệt/Từ chối;
//         the reviewer approves;
//   AC-10 "Xuất bản ngay" clicked twice → every publish request carries the same Idempotency-Key, exactly one release
//         (listContentReleases), status bar "Đã xuất bản v1".
// Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Page, type Request } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, type DirectApi } from '../support/directApi';
import { openOptions, spaGoto } from '../support/nav';
import {
  F053,
  PUBLISH,
  TRANSITION,
  UPDATE_DRAFT,
  fillSingleChoice,
  uniqueMedia,
  openNewQuestion,
  questionUrl,
  runName,
  saveNewQuestion,
  routeDevObjectStorage,
  softDeleteQuestion,
  statusBar,
  textIn,
} from '../support/questionEditor';
import { openSession, type Session } from '../support/session';

const TYPES = 11;

async function typeOptions(page: Page): Promise<string[]> {
  await page.getByRole('combobox', { name: 'Dạng câu hỏi', exact: true }).click({ force: true });
  const options = openOptions(page);
  await expect(options.first()).toBeVisible();
  // the list is virtual: scroll through it to read every option
  const seen = new Set<string>();
  for (let i = 0; i < 6; i++) {
    for (const t of await options.allTextContents()) seen.add(t.trim());
    await page.locator('.ant-select-dropdown:not(.ant-select-dropdown-hidden) .rc-virtual-list-holder').last().evaluate((el) => el.scrollBy(0, 200)).catch(() => undefined);
  }
  await page.keyboard.press('Escape');
  return [...seen];
}

test.describe('@F053 question: author, review, publish (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let author: Session;
  let api: DirectApi;
  let questionId: string | undefined;
  const stem = runName('Đề: 12 + 30 = ?');

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    author = await openSession(browser, F053.accounts.author);
    await routeDevObjectStorage(author.page);
    api = directApi(author.page);
  });
  test.afterAll(async () => {
    if (questionId && api?.ready()) {
      const status = await softDeleteQuestion(api, questionId, null);
      test.info().annotations.push({ type: 'cleanup', description: `soft-delete ${questionId}: ${status}` });
    }
    await author?.close();
  });

  test('AC-01: 11 question types, each with its own form', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = author;
    await openNewQuestion(page);
    const labels = await typeOptions(page);
    expect(labels, labels.join(' | ')).toHaveLength(TYPES);
    const forms = new Set<string>();
    const typeSelect = page.getByRole('combobox', { name: 'Dạng câu hỏi', exact: true });
    const shown = typeSelect.locator('xpath=ancestor::div[contains(concat(" ", @class, " "), " ant-select ")][1]').locator('.ant-select-selection-item');
    const seenTypes = new Set<string>();
    for (let i = 0; i < TYPES; i++) {
      if (i > 0) {
        // the next type with the keyboard: the dropdown opens on the current one, ArrowDown + Enter picks the next
        const before = (await shown.textContent())?.trim();
        await typeSelect.focus();
        await page.keyboard.press('ArrowDown');
        await expect(page.locator('.ant-select-dropdown:not(.ant-select-dropdown-hidden)').last()).toBeVisible();
        await page.keyboard.press('ArrowDown');
        await page.keyboard.press('Enter');
        // a confirm of the previous change may still be fading out: the open one is the last
        const confirm = page.locator('.ant-modal-confirm:not(.ant-zoom-leave)').filter({ hasText: 'Đổi dạng câu hỏi?' });
        if (await confirm.last().waitFor({ timeout: 3_000 }).then(() => true).catch(() => false)) await confirm.last().getByRole('button', { name: 'Đổi dạng' }).click();
        await expect(shown).not.toHaveText(before ?? '', { timeout: 10_000 });
      }
      const label = ((await shown.textContent()) ?? '').trim();
      seenTypes.add(label);
      // the answer part of the form (between the stem and "Giải thích và gợi ý") is type specific
      const answer = (await page.locator('main').innerText()).split('Giải thích và gợi ý')[0]!.split('Đáp án').slice(1).join('Đáp án');
      forms.add(answer.replace(/o_[a-z0-9]+/g, '').replace(/\s+/g, ' ').trim());
    }
    expect([...seenTypes].sort(), 'every offered type visited').toEqual([...labels].sort());
    expect(forms.size, 'a distinct answer form per type').toBe(TYPES);
  });

  test('save, AC-06 autosave with If-Match, AC-05 image upload with licence and alt', async () => {
    test.setTimeout(5 * 60_000);
    const { page } = author;
    await openNewQuestion(page);
    await fillSingleChoice(page, { stem, options: ['32', '42', '52', '18'], correct: 2, grade: 4 });
    const saved = await saveNewQuestion(page);
    questionId = saved.id;

    // AC-06: a change autosaves (PATCH + If-Match) and the bar shows the time of the save
    const patch = page.waitForResponse((r) => UPDATE_DRAFT.test(r.url()) && r.request().method() === 'PATCH', { timeout: 90_000 });
    await textIn(page, 'Đề bài').fill(`${stem} (sửa)`);
    const res = await patch;
    expect(res.request().headers()['if-match'], 'If-Match of updateQuestionDraft').toMatch(/^W\/"\d+"$|^"?\d+"?$/);
    expect(res.status(), `updateQuestionDraft ${res.status() < 300 ? '' : await res.text()}`).toBeLessThan(300);
    await expect(statusBar(page).getByText(/^Đã lưu lúc \d{1,2}:\d{2}/)).toBeVisible({ timeout: 30_000 });

    // AC-05: an image block in the explanation, new upload with licence + alt, pipeline status shown
    const explanation = page.getByRole('group', { name: 'Giải thích', exact: true });
    await explanation.getByRole('combobox', { name: 'Thêm khối nội dung' }).click({ force: true });
    await openOptions(page).filter({ hasText: /^Hình ảnh$/ }).first().click();
    await explanation.getByRole('button', { name: 'Tải lên' }).first().click();
    const dialog = page.getByRole('dialog', { name: 'Tải lên tệp mới' });
    await expect(dialog).toBeVisible();
    await dialog.locator('input[type=file]').setInputFiles(uniqueMedia('image'));
    // licence and alt are required: OK without them is refused on the form
    const presign = page.waitForRequest((r) => /\/cms\/media:presign-upload$/.test(r.url()), { timeout: 5_000 }).then(() => true).catch(() => false);
    await dialog.getByRole('button', { name: 'Tải lên', exact: true }).click();
    await expect(dialog.getByText('Bắt buộc ghi giấy phép hoặc nguồn.')).toBeVisible();
    await expect(dialog.getByText('Ảnh phải có mô tả.')).toBeVisible();
    expect(await presign, 'no presign before the licence and alt are filled').toBe(false);
    await dialog.getByLabel('Giấy phép / nguồn').fill(F053.media.image.license);
    await dialog.getByLabel('Mô tả ảnh (alt)').fill(F053.media.image.altText);
    const presigned = page.waitForResponse((r) => /\/cms\/media:presign-upload$/.test(r.url()), { timeout: 60_000 });
    await dialog.getByRole('button', { name: 'Tải lên', exact: true }).click();
    expect((await presigned).status(), 'presignMediaUpload').toBeLessThan(300);
    const status = explanation.getByText(/^(Đang kiểm tra|Đang xử lý|Sẵn sàng|Bị từ chối)/).first();
    await expect(status).toBeVisible({ timeout: 60_000 });
    await expect(explanation.getByText(/^(Sẵn sàng|Bị từ chối)/).first()).toBeVisible({ timeout: 3 * 60_000 });
    test.info().annotations.push({ type: 'pipeline', description: (await explanation.getByText(/^(Sẵn sàng|Bị từ chối)/).first().textContent()) ?? '' });
    // the image block keeps its own alt (explanation.blocks.N.alt, required): filled, the draft autosaves clean
    const altSaved = page.waitForResponse((r) => UPDATE_DRAFT.test(r.url()) && r.request().method() === 'PATCH', { timeout: 90_000 });
    await explanation.getByRole('textbox', { name: /Mô tả ảnh \(alt\)/ }).fill(F053.media.image.altText);
    expect((await altSaved).status(), 'autosave with the block alt').toBeLessThan(300);
    await expect(page.getByRole('button', { name: /explanation\.blocks\.0\.alt/ })).toHaveCount(0);
  });

  test('AC-07: a change from a second tab → conflict banner in the first, no overwrite', async () => {
    test.setTimeout(4 * 60_000);
    const { page, context } = author;
    await spaGoto(page, questionUrl(questionId!));
    await expect(textIn(page, 'Đề bài')).toHaveValue(new RegExp(stem.slice(0, 20)), { timeout: 60_000 });
    const other = await context.newPage();
    try {
      await other.goto(questionUrl(questionId!));
      await expect(textIn(other, 'Đề bài')).toBeVisible({ timeout: 60_000 });
      const otherSave = other.waitForResponse((r) => UPDATE_DRAFT.test(r.url()) && r.request().method() === 'PATCH', { timeout: 90_000 });
      await textIn(other, 'Đề bài').fill(`${stem} (tab 2)`);
      expect((await otherSave).status(), 'second tab saves').toBeLessThan(300);
    } finally {
      await other.close();
    }
    const patches: Request[] = [];
    page.on('request', (r) => {
      if (UPDATE_DRAFT.test(r.url()) && r.method() === 'PATCH') patches.push(r);
    });
    const refused = page.waitForResponse((r) => UPDATE_DRAFT.test(r.url()) && r.request().method() === 'PATCH', { timeout: 90_000 });
    const mine = `${stem} (tab 1)`;
    await textIn(page, 'Đề bài').fill(mine);
    const r = await refused;
    expect([409, 412], 'stale If-Match refused').toContain(r.status());
    await expect(page.getByText('Người khác đã sửa bản nháp này')).toBeVisible({ timeout: 30_000 });
    await expect(textIn(page, 'Đề bài')).toHaveValue(mine);
    const count = patches.length;
    await textIn(page, 'Đề bài').fill(`${mine}!`);
    await expect.poll(() => patches.length, { timeout: 15_000, message: 'autosave stopped' }).toBe(count);
    // the server kept the second tab's text
    const server = await api.call('GET', `/cms/learning/questions/${questionId}`, { tenant: null });
    expect(JSON.stringify(await server.json())).toContain('(tab 2)');
    await page.getByRole('button', { name: 'Tải bản mới' }).click();
    await expect(textIn(page, 'Đề bài')).toHaveValue(/\(tab 2\)/, { timeout: 30_000 });
  });

  test('AC-09: submit for review (If-Match + Idempotency-Key), no Duyệt/Từ chối for the author', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = author;
    const bar = statusBar(page);
    await expect(bar.getByRole('button', { name: 'Gửi duyệt', exact: true })).toBeEnabled({ timeout: 60_000 });
    const submitted = page.waitForResponse((r) => TRANSITION.test(r.url()), { timeout: 60_000 });
    await bar.getByRole('button', { name: 'Gửi duyệt', exact: true }).click();
    const res = await submitted;
    expect(res.status(), 'transition submit_review').toBeLessThan(300);
    expect(res.request().headers()['if-match']).toBeTruthy();
    expect(res.request().headers()['idempotency-key']).toBeTruthy();
    expect((res.request().postDataJSON() as { action?: string }).action).toBe('submit_review');
    await expect(bar.getByRole('button', { name: 'Gửi duyệt', exact: true })).toHaveCount(0, { timeout: 30_000 });
    await expect(bar.getByRole('button', { name: 'Duyệt' })).toHaveCount(0);
    await expect(bar.getByRole('button', { name: 'Từ chối' })).toHaveCount(0);
  });

  test('AC-09/10: reviewer approves; "Xuất bản ngay" twice → one release, "Đã xuất bản v1"', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    const reviewer = await openSession(browser, F053.accounts.reviewer);
    try {
      const { page } = reviewer;
      const rapi = directApi(page);
      await spaGoto(page, questionUrl(questionId!));
      const bar = statusBar(page);
      await expect(bar.getByRole('button', { name: 'Duyệt' })).toBeVisible({ timeout: 60_000 });
      const approved = page.waitForResponse((r) => TRANSITION.test(r.url()), { timeout: 60_000 });
      await bar.getByRole('button', { name: 'Duyệt' }).click();
      const a = await approved;
      expect(a.status(), 'transition approve').toBeLessThan(300);
      expect((a.request().postDataJSON() as { action?: string }).action).toBe('approve');

      await expect(bar.getByRole('button', { name: 'Xuất bản ngay' })).toBeVisible({ timeout: 30_000 });
      const publishes: Request[] = [];
      page.on('request', (r) => {
        if (PUBLISH.test(r.url())) publishes.push(r);
      });
      await bar.getByRole('button', { name: 'Xuất bản ngay' }).click();
      const dialog = page.getByRole('dialog', { name: 'Xuất bản ngay' });
      await expect(dialog).toBeVisible();
      await dialog.getByLabel('Ghi chú thay đổi').fill(runName('xuất bản'));
      const ok = dialog.getByRole('button', { name: 'Xuất bản', exact: true });
      const first = page.waitForResponse((r) => PUBLISH.test(r.url()), { timeout: 60_000 });
      await ok.click();
      await ok.click({ timeout: 2_000 }).catch(() => undefined); // second click while the first is in flight
      expect((await first).status(), 'publishContentVersion').toBeLessThan(300);
      await expect(bar.getByText('Đã xuất bản v1')).toBeVisible({ timeout: 30_000 });
      expect(new Set(publishes.map((r) => r.headers()['idempotency-key'])).size, 'one Idempotency-Key for every publish request').toBe(1);
      const releases = await rapi.call('GET', `/cms/learning/content/question/${questionId}/releases`, { tenant: null });
      expect(releases.status()).toBe(200);
      const list = ((await releases.json()) as { data?: unknown[]; items?: unknown[] });
      expect((list.data ?? list.items ?? []).length, 'exactly one release').toBe(1);
    } finally {
      await reviewer.close();
    }
  });
});
