// @F058 T031 — US1 + US2 end to end on the REAL stack: `qlcm.truong.a` (TH Demo A) authors a grade-3 quiz from published
// true/false questions (F058-AC-01…AC-04, AC-09 audio exemption, AC-28 Idempotency-Key) → previews v1 as the student
// sees it (AC-10/AC-11: createLearningPreviewSession 201, no answer key / feedback in the network, no attempt) → submits
// for review (AC-12; the author has no "Duyệt") → `sa.admin` approves the task of lane tenant (TH Demo A has no tenant
// reviewer in the seed) → the author publishes now (AC-14: one publish intent) → the student `hs.an.3a` does the quiz
// through the REAL game API exactly as the game client does (gameLogin → createGameSession → getLearningActivity →
// startActivityAttempt → submitActivityResponse → submitActivityAttempt; no Godot) and receives v1: the render and the
// attempt pin the published version 1 (ADR-0043, R11, R31) and carry no answer key (R6, ADR-0016); the server grades.
// The student signs in ONCE per run (lockout of the IdP after failures — never retried). Every run adds one published
// "[E2E] …" quiz to th-demo-a and one practice attempt of hs.an.3a (no delete of published content, ADR-0015).
// The API base comes from the runtime config of the portal (`/config.json` `apiBaseUrl`), the password from
// EW_E2E_PASSWORD (AGENTS R3, R4); nothing is logged. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise (OQ F051-9).
import { randomUUID } from 'node:crypto';
import { expect, request as playwrightRequest, test, type APIRequestContext, type Locator, type Page } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { uuidv7 } from '../../../src/shared/api/ids';
import { CONTENT, re } from '../support/contentFixture';
import { openOptions, pickTenantFilter, spaGoto } from '../support/nav';
import { enterTenant, openSession, type Session } from '../support/session';

const BAR = 'Trạng thái và thao tác';
/** Think time of the student before each answer (ms): above answer_rate and the rapid-guess threshold of grade 3. */
const ANSWER_WAIT_MS = 4000;
const TENANT = re(CONTENT.tenant.name);
/** Keys of an answer key / scoring rule / per-option feedback that must never reach a student or the preview (R6). */
const ANSWER_KEYS = /"(answer_key|correct_option_id|correct_option_ids|correct_answer|accepted_answers|is_correct|scoring_rule|explanation|feedback|option_feedback|hints)"/;

async function pick(page: Page, label: string, option: RegExp, scope: Page | Locator = page): Promise<void> {
  await scope.getByRole('combobox', { name: label, exact: true }).locator('xpath=ancestor::div[contains(@class,"ant-select")][1]').click();
  await openOptions(page).filter({ hasText: option }).first().click();
  await page.keyboard.press('Escape');
}

/** Adds the n-th published question of `type` (not added yet) from the picker of the quiz source. */
async function addQuestion(page: Page, type: string, n: number): Promise<void> {
  await page.getByRole('button', { name: '+ Chọn câu hỏi đã xuất bản' }).click();
  const dialog = page.getByRole('dialog', { name: 'Chọn câu hỏi đã xuất bản' });
  await expect(dialog).toBeVisible();
  const items = dialog.locator('.ant-list-item').filter({ hasText: `· ${type}` });
  const more = dialog.getByRole('button', { name: /Tải thêm|Xem thêm/ });
  await expect(items.first().or(more).first()).toBeVisible({ timeout: 30_000 });
  while ((await items.count()) <= n && (await more.isVisible())) await more.click();
  await items.nth(n).getByRole('button', { name: 'Thêm' }).click();
  await page.keyboard.press('Escape');
  await expect(dialog).toBeHidden();
}

/** Raw answer of a true/false item from its render payload (one statement → `value`, several → `statement_values`). */
function trueFalseAnswer(payload: Record<string, unknown>): Record<string, unknown> {
  const statements = payload.statements as { id: string }[] | undefined; // specs/schemas/question.schema.json
  if (Array.isArray(statements) && statements.length) return { statement_values: Object.fromEntries(statements.map((s) => [s.id, true])) };
  return { value: true };
}

interface Student {
  api: APIRequestContext;
  headers: Record<string, string>;
}

/** gameLogin → createGameSession as the game client (F061): ONE sign-in, never retried; takeover of a previous session. */
async function studentSession(portalBase: string): Promise<Student> {
  const portal = await playwrightRequest.newContext({ baseURL: portalBase });
  const config = (await (await portal.get('/config.json')).json()) as { apiBaseUrl?: string };
  await portal.dispose();
  expect(config.apiBaseUrl, 'apiBaseUrl of the portal runtime config').toBeTruthy();
  const api = await playwrightRequest.newContext({ baseURL: `${config.apiBaseUrl!.replace(/\/+$/, '')}/`, extraHTTPHeaders: { 'Accept-Language': 'vi' } });
  const { username, clientVersion, platform } = CONTENT.quiz.student;
  const deviceId = randomUUID();
  const login = await api.post('auth/game/login', {
    data: { username, password: process.env.EW_E2E_PASSWORD ?? '', device_id: deviceId, client_version: clientVersion, platform },
  });
  // the body holds tokens: only the status and the problem code are reported
  const problemCode = async () => (login.ok() ? '' : (((await login.json().catch(() => ({}))) as { code?: string }).code ?? ''));
  expect(login.status(), `gameLogin of ${username} (single attempt): ${await problemCode()}`).toBe(200);
  const body = (await login.json()) as { tokens: { access_token: string }; bootstrap: { tenant_id: string; student?: { grade_level?: number } } };
  expect(body.bootstrap.student?.grade_level).toBe(CONTENT.quiz.student.grade);
  const headers = { Authorization: `Bearer ${body.tokens.access_token}`, 'X-Tenant-Id': body.bootstrap.tenant_id };
  let takeover = false;
  for (;;) {
    const gs = await api.post('game/sessions', {
      headers: { ...headers, 'Idempotency-Key': uuidv7(), 'X-Device-Id': deviceId },
      data: { client_platform: platform, client_version: clientVersion, ...(takeover ? { takeover: true } : {}) },
    });
    if (gs.status() === 409 && !takeover) {
      takeover = true; // an active session of a previous run: take it over, as the game asks the student
      continue;
    }
    expect(gs.status(), `createGameSession: ${gs.ok() ? '' : (((await gs.json().catch(() => ({}))) as { code?: string }).code ?? '')}`).toBe(201);
    break;
  }
  return { api, headers };
}

test.describe('@F058 Quiz — soạn → xem trước → duyệt → xuất bản → học sinh hs.an.3a làm và nhận v1', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  const title = `${CONTENT.quiz.titlePrefix} ${Date.now().toString(36)}`;
  let quizId: string | undefined;
  let published = false;
  let author: Session;

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    author = await openSession(browser, CONTENT.tenant.author);
    await enterTenant(author.page, TENANT);
  });
  test.afterAll(async () => author?.close());

  test('qlcm.truong.a authors the quiz and saves it once (Idempotency-Key)', async () => {
    test.setTimeout(6 * 60_000);
    const { page } = author;
    const creates: string[] = [];
    page.on('request', (r) => {
      if (r.method() === 'POST' && /\/api\/v1\/cms\/learning\/activities$/.test(new URL(r.url()).pathname)) creates.push(r.headers()['idempotency-key'] ?? '');
    });
    await spaGoto(page, '/content-studio/activities/new');
    const step = page.getByTestId('activity-type-step');
    await expect(step).toBeVisible({ timeout: 60_000 });
    await step.getByRole('button', { name: 'Bài trắc nghiệm' }).click();
    const bar = page.getByRole('region', { name: BAR });
    await expect(bar).toBeVisible({ timeout: 30_000 });
    await page.getByRole('textbox', { name: 'Tiêu đề (Tiếng Việt)' }).fill(title);
    const c = CONTENT.curriculum;
    await pick(page, 'Môn học', re(c.subject));
    await pick(page, 'Khối lớp', re(c.grade));
    await pick(page, 'Chủ đề', re(c.topic));
    await pick(page, 'Mục tiêu học tập (LO)', re(c.objective));
    for (let i = 0; i < CONTENT.quiz.questionCount; i++) await addQuestion(page, CONTENT.quiz.questionType, i);
    await expect(page.getByText(`${CONTENT.quiz.questionCount}/100 câu`)).toBeVisible({ timeout: 30_000 });
    // grade 3: instruction audio or an exemption (F058-AC-09)
    await page.getByRole('textbox', { name: 'Lý do miễn âm thanh' }).fill(CONTENT.audioExemptReason);
    await expect(bar.getByRole('button', { name: /thiếu âm thanh đọc hướng dẫn/ })).toHaveCount(0);
    const created = page.waitForResponse((r) => /\/api\/v1\/cms\/learning\/activities$/.test(new URL(r.url()).pathname) && r.request().method() === 'POST', { timeout: 60_000 });
    await bar.getByRole('button', { name: 'Lưu' }).click();
    const res = await created;
    expect(res.status(), await res.text()).toBe(201);
    await page.waitForURL(/\/content-studio\/activities\/[0-9a-f-]{36}$/, { timeout: 60_000 });
    quizId = new URL(page.url()).pathname.split('/').pop();
    expect(creates).toHaveLength(1);
    expect(creates[0]).toMatch(/^[0-9a-f-]{36}$/);
  });

  test('preview v1 as the student sees it: session 201, no answer key or feedback, no attempt (AC-10, AC-11)', async () => {
    test.setTimeout(3 * 60_000);
    test.skip(!quizId, 'no quiz saved');
    const { page } = author;
    const bodies: string[] = [];
    const listener = async (r: import('@playwright/test').Response) => {
      if (/\/cms\/learning\/preview\/sessions/.test(r.url())) bodies.push(await r.text().catch(() => ''));
    };
    page.on('response', listener);
    await page.getByRole('tab', { name: 'Xem trước' }).last().click();
    const opened = page.waitForResponse((r) => /\/cms\/learning\/preview\/sessions$/.test(new URL(r.url()).pathname), { timeout: 60_000 });
    await page.getByRole('button', { name: /^Xem trước v1$/ }).first().click();
    const res = await opened;
    expect(res.status(), await res.text()).toBe(201);
    await expect.poll(() => bodies.length, { timeout: 30_000 }).toBeGreaterThan(0);
    page.off('response', listener);
    for (const b of bodies) expect(b).not.toMatch(ANSWER_KEYS);
    expect(bodies.join('')).not.toMatch(/"attempt_id"/);
  });

  test('submit; sa.admin approves the tenant task; the author publishes v1 once (AC-12, AC-14)', async ({ browser }) => {
    test.setTimeout(6 * 60_000);
    test.skip(!quizId, 'no quiz saved');
    const { page } = author;
    const bar = page.getByRole('region', { name: BAR });
    await bar.getByRole('button', { name: 'Gửi duyệt' }).click();
    await expect(bar).toContainText('Đang duyệt', { timeout: 60_000 });
    await expect(bar.getByRole('button', { name: 'Duyệt', exact: true })).toHaveCount(0);
    const sa = await openSession(browser, CONTENT.tenant.reviewer);
    try {
      const p = sa.page;
      await spaGoto(p, '/content-studio/reviews');
      await pickTenantFilter(p, TENANT);
      await p.getByRole('button', { name: title, exact: true }).click();
      const task = p.getByTestId('review-task');
      await expect(task).toBeVisible({ timeout: 60_000 });
      await task.getByRole('checkbox').first().check(); // the audio exemption is acknowledged by the reviewer
      const approved = p.waitForResponse((r) => r.url().endsWith(`/content/activity/${quizId}/versions/1:transition`), { timeout: 60_000 });
      await task.getByRole('button', { name: 'Duyệt', exact: true }).click();
      expect((await approved).status()).toBeLessThan(300);
    } finally {
      await sa.close();
    }
    // reload to read the approved version: the author holds two tenants, so the portal may ask for the tenant again
    await page.reload();
    await enterTenant(page, TENANT);
    await spaGoto(page, `/content-studio/activities/${quizId}`);
    await expect(bar).toContainText('Đã duyệt', { timeout: 60_000 });
    const keys: string[] = [];
    page.on('request', (r) => {
      if (r.method() === 'POST' && r.url().endsWith(`/content/activity/${quizId}/versions/1:publish`)) keys.push(r.headers()['idempotency-key'] ?? '');
    });
    await bar.getByRole('button', { name: 'Xuất bản ngay' }).click();
    const dialog = page.getByRole('dialog', { name: /Xuất bản phiên bản v1/ });
    await dialog.getByRole('button', { name: 'Xuất bản ngay' }).dblclick();
    await expect(bar).toContainText('Đã xuất bản', { timeout: 60_000 });
    expect(new Set(keys).size, 'one publish intent (same Idempotency-Key)').toBe(1);
    published = true;
  });

  test('hs.an.3a does the quiz through the game API and receives v1 — no answer key, graded by the server', async ({ baseURL }) => {
    test.setTimeout(4 * 60_000);
    test.skip(!quizId || !published, 'no published quiz');
    const { api, headers } = await studentSession(baseURL!);
    try {
      // getLearningActivity: the render of the published version, v1
      const r = await api.get(`learning/activities/${quizId}`, { headers });
      expect(r.status(), `getLearningActivity: ${r.ok() ? '' : await r.text()}`).toBe(200);
      const renderText = await r.text();
      expect(renderText).not.toMatch(ANSWER_KEYS);
      const render = JSON.parse(renderText) as { activity_id: string; activity_version_id: string; version?: number; activity_type: string };
      expect(render.activity_id).toBe(quizId);
      expect(render.activity_type).toBe('quiz');
      expect(render.version).toBe(1);
      // startActivityAttempt: pins that version (ADR-0043)
      const startKey = uuidv7(); // Idempotency-Key = UUIDv7 (ADR-0089 §4), else 400
      const s = await api.post(`learning/activities/${quizId}/attempts`, { headers: { ...headers, 'Idempotency-Key': startKey }, data: { mode: 'practice' } });
      expect(s.status(), `startActivityAttempt: ${s.ok() ? '' : await s.text()}`).toBe(201);
      const startText = await s.text();
      expect(startText).not.toMatch(ANSWER_KEYS);
      const attempt = JSON.parse(startText) as {
        attempt_id: string;
        activity_version_id: string;
        status: string;
        items?: { position: number; question_version_id: string; type?: string; render_payload?: Record<string, unknown> }[];
      };
      expect(attempt.activity_version_id).toBe(render.activity_version_id);
      expect(attempt.items ?? []).toHaveLength(CONTENT.quiz.questionCount);
      // a raw answer per item (never a score, ADR-0016); the server grades each one. Answered like a child, not a bot:
      // `answer_rate` refuses < 1 s per question (429) and `rapid_guess_min_response_ms` (× 1.5 for grades 1–3) flags
      // fast answers — the same 4 s as `answer_wait_ms` of make seed-attempts (CONFIG_DEFAULTS)
      for (const it of attempt.items ?? []) {
        await new Promise((resolve) => setTimeout(resolve, ANSWER_WAIT_MS));
        const a = await api.post(`learning/activity-attempts/${attempt.attempt_id}/responses`, {
          headers: { ...headers, 'Idempotency-Key': uuidv7() },
          data: { kind: 'question', position: it.position, question_version_id: it.question_version_id, response: trueFalseAnswer(it.render_payload ?? {}) },
        });
        expect(a.status(), `submitActivityResponse ${it.position}: ${a.ok() ? '' : await a.text()}`).toBeLessThan(300);
      }
      const done = await api.post(`learning/activity-attempts/${attempt.attempt_id}:submit`, { headers: { ...headers, 'Idempotency-Key': uuidv7() } });
      expect(done.status(), `submitActivityAttempt: ${done.ok() ? '' : await done.text()}`).toBe(200);
      const submitted = (await done.json()) as { activity_version_id: string; status: string; evaluation?: { max_score?: number } };
      expect(submitted.activity_version_id, 'the attempt stays on v1').toBe(render.activity_version_id);
      expect(submitted.status).not.toBe('in_progress');
    } finally {
      await api.dispose();
    }
  });
});
