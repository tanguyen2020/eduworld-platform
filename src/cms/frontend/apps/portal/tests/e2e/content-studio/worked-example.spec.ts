// @F053 T056 — worked example block and its link from a question on the REAL stack (OQ F051-9; Lesson Builder F054
// Done), as `cm.noidung` (platform content named `e2e-f053-<stamp>`, soft-deleted at the end):
//   AC-31 the Lesson Builder adds a "Ví dụ mẫu" block: problem, 3 steps (1–8 allowed, step audio optional above grade
//         3), optional self-explanation, a block id unique in the version; the save sends it in `blocks[]`;
//   AC-32 a new question with the same LO lists that lesson under "Bài học cùng mục tiêu" and its block under "Khối ví
//         dụ mẫu"; the save sends `worked_example_ref` = {content_item_id, block_id}.
//   F053 Clarifications 2026-12-10: a lesson with LOs and no topic pins the curriculum version of its LOs (the same
//         version the topic of AC-31 pins), createLesson 201.
// Curriculum: Toán, khối 4, MATH.G4.T02 / MATH.G4.NUM.FRACTION_BASIC of the seeded platform curriculum. Needs
// EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Page } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, type DirectApi } from '../support/directApi';
import { openOptions, spaGoto } from '../support/nav';
import { CREATE_QUESTION, F053, choose, fillSingleChoice, openNewQuestion, runName, saveNewQuestion, softDeleteQuestion } from '../support/questionEditor';
import { openSession, type Session } from '../support/session';

const LO = /^MATH\.G4\.NUM\.FRACTION_BASIC/;
const CREATE_LESSON = /\/api\/v1\/cms\/learning\/lessons$/;

interface LessonBlock {
  kind: string;
  id?: string;
  content?: { id?: string; steps?: unknown[]; problem?: unknown };
  steps?: unknown[];
}

async function pickMulti(page: Page, label: string, option: RegExp): Promise<void> {
  const box = page.getByRole('combobox', { name: label, exact: true });
  await expect(box).toBeEnabled({ timeout: 30_000 });
  await box.click({ force: true });
  await openOptions(page).filter({ hasText: option }).first().click({ timeout: 30_000 });
  await page.keyboard.press('Escape');
}

test.describe('@F053 worked example block and worked_example_ref (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let s: Session;
  let api: DirectApi;
  let lessonId: string | undefined;
  let blockId: string | undefined;
  let questionId: string | undefined;
  let topicVersion: string | undefined;
  let noTopicLessonId: string | undefined;
  const title = runName('Bài học phân số');

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, F053.accounts.author);
    api = directApi(s.page);
  });
  test.afterAll(async () => {
    if (api?.ready()) {
      if (questionId) test.info().annotations.push({ type: 'cleanup', description: `soft-delete question ${questionId}: ${await softDeleteQuestion(api, questionId, null)}` });
      for (const id of [lessonId, noTopicLessonId]) {
        if (!id) continue;
        const got = await api.call('GET', `/cms/learning/lessons/${id}`, { tenant: null });
        const etag = got.headers()['etag'];
        const del = await api.call('DELETE', `/cms/learning/lessons/${id}`, { tenant: null, headers: etag ? { 'if-match': etag } : {} });
        test.info().annotations.push({ type: 'cleanup', description: `soft-delete lesson ${id}: ${del.status()}` });
      }
    }
    await s?.close();
  });

  test('AC-31: Lesson Builder — "Ví dụ mẫu" block with 3 steps saved in blocks[] with a unique id', async () => {
    test.setTimeout(4 * 60_000);
    const { page } = s;
    await spaGoto(page, '/content-studio/lessons/new');
    await expect(page.getByRole('heading', { name: 'Tạo bài học', level: 1 })).toBeVisible({ timeout: 60_000 });
    await page.getByRole('textbox', { name: 'Tiêu đề (Tiếng Việt)' }).fill(title);
    await choose(page, 'Môn học', /^Toán/);
    await choose(page, 'Khối lớp', /(^|\D)4$/);
    await pickMulti(page, 'Chủ đề', /MATH\.G4\.T02/);
    await pickMulti(page, 'Mục tiêu học tập (LO)', LO);

    await page.getByRole('button', { name: '+ Ví dụ mẫu' }).click();
    const card = page.locator('.ant-card').filter({ has: page.getByText('Ví dụ mẫu', { exact: true }) }).last();
    await expect(card).toBeVisible();
    await card.getByRole('group', { name: 'Đề bài', exact: true }).getByRole('textbox', { name: 'Đoạn văn (Tiếng Việt)' }).first().fill(`${F053.namePrefix} Rút gọn phân số 6/8.`);
    const addStep = card.getByRole('button', { name: /^Thêm bước/ });
    const steps = ['Tìm ước chung lớn nhất của 6 và 8 là 2.', 'Chia cả tử và mẫu cho 2.', 'Được phân số 3/4.'];
    for (const [i, text] of steps.entries()) {
      const existing = await card.getByRole('group', { name: 'Nội dung bước', exact: true }).count();
      if (existing <= i) await addStep.click();
      await card.getByRole('group', { name: 'Nội dung bước', exact: true }).nth(i).getByRole('textbox', { name: 'Đoạn văn (Tiếng Việt)' }).first().fill(`${F053.namePrefix} ${text}`);
    }
    await expect(card.getByText('Âm thanh đọc bước (tùy chọn)').first()).toBeVisible();
    blockId = ((await card.locator('.ant-card-extra code, .ant-card-extra .ant-typography code').first().textContent()) ?? '').trim();
    expect(blockId, 'block id shown on the card').toBeTruthy();

    const created = page.waitForResponse((r) => CREATE_LESSON.test(r.url()) && r.request().method() === 'POST', { timeout: 60_000 });
    await page.getByRole('region', { name: 'Trạng thái và thao tác' }).getByRole('button', { name: 'Lưu', exact: true }).click();
    const res = await created;
    expect(res.status(), `createLesson ${res.status() === 201 ? '' : `${await res.text()} <= title ${JSON.stringify((res.request().postDataJSON() as { title?: unknown }).title)}`}`).toBe(201);
    const body = res.request().postDataJSON() as { blocks?: LessonBlock[]; curriculum_version_id?: string };
    topicVersion = body.curriculum_version_id;
    expect(topicVersion, 'curriculum_version_id of the topic').toBeTruthy();
    const worked = (body.blocks ?? []).filter((b) => b.kind === 'worked_example');
    expect(worked, 'one worked_example block').toHaveLength(1);
    const w = worked[0]!;
    expect(w.id ?? w.content?.id).toBe(blockId);
    expect((w.content?.steps ?? w.steps ?? []).length, 'three steps').toBe(3);
    const lesson = (await res.json()) as { content_id?: string; lesson_id?: string };
    lessonId = lesson.content_id ?? lesson.lesson_id;
    expect(lessonId).toBeTruthy();
  });

  test('AC-32: a question with the same LO picks the block → worked_example_ref in the save', async () => {
    test.setTimeout(4 * 60_000);
    const { page } = s;
    await openNewQuestion(page);
    await fillSingleChoice(page, { stem: runName('Rút gọn 6/8 được?'), options: ['3/4', '2/3', '6/4', '1/2'], correct: 1, grade: 4, topic: /MATH\.G4\.T02/, objective: LO });
    await pickMulti(page, 'Bài học cùng mục tiêu', new RegExp(title.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')));
    await pickMulti(page, 'Khối ví dụ mẫu', new RegExp(blockId!));
    const req = page.waitForRequest((r) => CREATE_QUESTION.test(r.url()) && r.method() === 'POST', { timeout: 60_000 });
    const { id } = await saveNewQuestion(page);
    questionId = id;
    const sent = JSON.stringify((await req).postDataJSON());
    expect(sent).toContain('worked_example_ref');
    expect(sent).toContain(lessonId!);
    expect(sent).toContain(blockId!);
  });

  test('a lesson with LOs and no topic pins the curriculum version of its LOs (F053 Clarifications 2026-12-10)', async () => {
    test.setTimeout(4 * 60_000);
    const { page } = s;
    await spaGoto(page, '/content-studio/lessons/new');
    await expect(page.getByRole('heading', { name: 'Tạo bài học', level: 1 })).toBeVisible({ timeout: 60_000 });
    await page.getByRole('textbox', { name: 'Tiêu đề (Tiếng Việt)' }).fill(runName('Bài học LO không chủ đề'));
    await choose(page, 'Môn học', /^Toán/);
    await choose(page, 'Khối lớp', /(^|\D)4$/);
    await pickMulti(page, 'Mục tiêu học tập (LO)', LO);
    await expect(page.getByText(/thuộc nhiều phiên bản chương trình/)).toHaveCount(0);
    const created = page.waitForResponse((r) => CREATE_LESSON.test(r.url()) && r.request().method() === 'POST', { timeout: 60_000 });
    await page.getByRole('region', { name: 'Trạng thái và thao tác' }).getByRole('button', { name: 'Lưu', exact: true }).click();
    const res = await created;
    const body = res.request().postDataJSON() as { topic_id?: string; curriculum_version_id?: string; objective_ids?: string[] };
    expect(res.status(), `createLesson ${res.status() === 201 ? '' : await res.text()}`).toBe(201);
    expect(body.topic_id, 'no topic picked').toBeUndefined();
    expect(body.objective_ids?.length, 'one LO').toBe(1);
    expect(body.curriculum_version_id, 'version of the LO = version of the topic of AC-31').toBe(topicVersion);
    const lesson = (await res.json()) as { content_id?: string; lesson_id?: string };
    noTopicLessonId = lesson.content_id ?? lesson.lesson_id;
  });
});
