// @F066 T051 — quickstart scenarios 19 and 20 (portal part, specs/066-audio-simulation-lessons/quickstart.md §2) on the
// REAL stack:
//   19 (F066-AC-25): `qlcm.truong.a` (TH Demo A) builds an `audio_lesson` in the Activity Builder — audio and WebVTT
//      transcript from the media library (the synthetic clip of `make seed-media`, 45 s, tenant media of th-demo-a),
//      segments, a Question Bank question at a time, max plays, speed, transcript display; field errors of the early
//      checks (segment past the audio, overlapping segments, question time outside the audio) → createCmsActivity 201
//      once (Idempotency-Key) → a config broken in flight (overlapping segments) → 422 ACTIVITY_CONFIG_INVALID of the
//      server shown with its field → saved again 200.
//   20 (F066-AC-26): the same author configures a `simulation`: templates from listSimulationTemplates, the parameter
//      form generated from `parameter_schema` (one field per property, no script/code field), goal metrics from the
//      template metrics, steps, a conclusion question, seed policy, max runs → createCmsActivity 201. `ad.truong.a`
//      (school_admin, no `learning_content.activity.write`) has no create button, the simulation editor is read only,
//      and the same create request sent with its session → 403 PERMISSION_DENIED.
// The seeded media are tenant media of th-demo-a (seed/content/media_g3.dev.json: platform media cannot be assigned to
// a tenant yet), so the author is the tenant content manager `qlcm.truong.a` (`cm.noidung` of the quickstart table only
// sees platform media). Every run adds two "[E2E] …" drafts to th-demo-a (no delete, ADR-0028). Needs EW_E2E_PORTAL_URL,
// EW_E2E_PASSWORD; skipped otherwise (OQ F051-9). No secret is written anywhere (AGENTS R4).
import { expect, test, type Locator, type Page, type Request } from '@playwright/test';
import { randomBytes } from 'node:crypto';
import { e2eReady } from '../support/auth';
import { openOptions, spaGoto } from '../support/nav';
import { enterTenant, openSession, type Session } from '../support/session';

const BAR = 'Trạng thái và thao tác';
const AUDIO_FILE = 'devseed-g3-audio-dem-so.ogg';
const TRANSCRIPT_FILE = 'devseed-g3-audio-dem-so.vi.vtt';
const AUDIO_QUESTION = 'ban nho dem den so may';
const SIM_QUESTION = 'mo phong vat 2 kg';
const CREATE = /\/api\/v1\/cms\/learning\/activities$/;
const ONE = /\/api\/v1\/cms\/learning\/activities\/[0-9a-f-]{36}$/;
const TEMPLATES = /\/api\/v1\/cms\/learning\/simulation-templates(\?|$)/;

/** A UUIDv7 (the gateway refuses another Idempotency-Key format): 48-bit ms time, version 7, variant 10. */
function uuidv7(): string {
  const b = randomBytes(16);
  b.writeUIntBE(Date.now(), 0, 6);
  b[6] = (b[6]! & 0x0f) | 0x70;
  b[8] = (b[8]! & 0x3f) | 0x80;
  const h = b.toString('hex');
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
}

/** Ids and trace ids of the run (no secret) as test annotations: `--reporter=json` keeps them for the quickstart evidence. */
function evidence(description: string): void {
  test.info().annotations.push({ type: 'evidence', description });
}

/** Picks the option matching `option` of an antd select found by its accessible name. */
async function pick(page: Page, label: string, option: RegExp, scope: Page | Locator = page): Promise<void> {
  await scope.getByRole('combobox', { name: label, exact: true }).locator('xpath=ancestor::div[contains(@class,"ant-select")][1]').click();
  await openOptions(page).filter({ hasText: option }).first().click();
  await page.keyboard.press('Escape');
}

/** "Chọn từ thư viện" number `nth` inside `scope`: search the library by file name and pick the file. */
async function pickMedia(page: Page, scope: Locator, nth: number, filename: string): Promise<void> {
  await scope.getByRole('button', { name: 'Chọn từ thư viện' }).nth(nth).click();
  const dialog = page.getByRole('dialog', { name: 'Thư viện phương tiện' });
  await expect(dialog).toBeVisible();
  const search = dialog.getByLabel('Tìm theo tên tệp');
  await search.fill(filename);
  await search.press('Enter');
  const item = dialog.locator('.ant-list-item').filter({ hasText: filename }).first();
  await expect(item, `missing seed data: ${filename} of make seed-media`).toBeVisible({ timeout: 30_000 });
  await item.getByRole('button', { name: 'Chọn' }).click();
  await expect(dialog).toBeHidden();
}

/** "+ Chọn câu hỏi đã xuất bản" inside `scope`: the seeded question found by keyword, of the given type. */
async function pickQuestion(page: Page, scope: Locator, keyword: string, type: string): Promise<void> {
  await scope.getByRole('button', { name: '+ Chọn câu hỏi đã xuất bản' }).click();
  const picker = page.getByRole('dialog', { name: 'Chọn câu hỏi đã xuất bản' });
  const search = picker.getByLabel('Tìm theo từ khóa (không cần dấu)');
  await search.fill(keyword);
  await search.press('Enter');
  const q = picker.locator('.ant-list-item').filter({ hasText: `· ${type}` });
  await expect(q.first(), `missing seed data: "${keyword}" of make seed-media`).toBeVisible({ timeout: 30_000 });
  await q.first().getByRole('button', { name: 'Thêm' }).click();
  await expect(picker).toBeHidden();
}

/** General information: Toán, grade 3, one LO, audio exemption (grade 1–3 instructions). */
async function fillMeta(page: Page, title: string): Promise<void> {
  await page.getByRole('textbox', { name: 'Tiêu đề (Tiếng Việt)' }).fill(title);
  await pick(page, 'Môn học', /^Toán/);
  await pick(page, 'Khối lớp', /3/);
  await pick(page, 'Chủ đề', /MATH\.G3\.T01/);
  await pick(page, 'Mục tiêu học tập (LO)', /MATH\.G3\.NUM\.MUL_TABLE/);
  await page.getByRole('textbox', { name: 'Lý do miễn âm thanh' }).fill('Dữ liệu kiểm thử E2E: chưa thu giọng đọc hướng dẫn');
}

/** Opens the builder of `type` (the portal may still land on the workspace home after the tenant pick). */
async function openBuilder(page: Page, typeLabel: string): Promise<void> {
  const card = page.getByTestId('activity-type-step').getByRole('button', { name: typeLabel, exact: true });
  await expect(async () => {
    await spaGoto(page, '/content-studio/activities/new');
    await expect(card).toBeVisible({ timeout: 10_000 });
  }).toPass({ timeout: 90_000 });
  await card.click();
}

test.describe('@F066 quickstart 19–20 — Activity Builder bài nghe và mô phỏng trên stack thật', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  const run = Date.now().toString(36);
  let author: Session;
  /** Body of the simulation create request of the author, sent again with the session of `ad.truong.a`. */
  let simulationBody: string | undefined;

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    author = await openSession(browser, 'qlcm.truong.a');
    await enterTenant(author.page, /TH Demo A/);
  });
  test.afterAll(async () => author?.close());

  test('19: audio lesson — media library, segments, timed question, rules, field errors → saved; server 422 on the field', async () => {
    test.setTimeout(6 * 60_000);
    const { page } = author;
    const creates: string[] = [];
    const onRequest = (r: Request) => {
      if (r.method() === 'POST' && CREATE.test(new URL(r.url()).pathname)) creates.push(r.headers()['idempotency-key'] ?? '');
    };
    page.on('request', onRequest);
    await openBuilder(page, 'Bài nghe');
    const editor = page.getByTestId('audio-lesson-editor');
    await expect(editor).toBeVisible({ timeout: 30_000 });
    await fillMeta(page, `[E2E] Bài nghe F066 ${run}`);
    // audio + transcript from the media library; the duration comes from the asset (read only)
    const media = editor.locator('.ant-card').filter({ hasText: 'Âm thanh và transcript' }).first();
    await pickMedia(page, media, 0, AUDIO_FILE);
    await expect(page.getByTestId('audio-duration')).toContainText('45');
    await pickMedia(page, media, 1, TRANSCRIPT_FILE);
    await expect(page.getByTestId('transcript-issue')).toHaveCount(0);
    // segments: 0–30 s, then a second one past the 45 s audio → field error; overlapping → field error; fixed
    await editor.getByRole('button', { name: '+ Thêm đoạn' }).click();
    await editor.getByRole('button', { name: '+ Thêm đoạn' }).click();
    const segs = page.getByTestId('audio-segments');
    await segs.getByRole('textbox', { name: 'Tiêu đề đoạn 1' }).fill('Đếm 1–5');
    await segs.getByRole('textbox', { name: 'Tiêu đề đoạn 2' }).fill('Đếm 6–10');
    await expect(segs.getByText('Đoạn 2 vượt quá thời lượng âm thanh.')).toBeVisible();
    await segs.getByRole('spinbutton', { name: 'Kết thúc đoạn 2 (giây)' }).fill('45');
    await segs.getByRole('spinbutton', { name: 'Bắt đầu đoạn 2 (giây)' }).fill('20');
    await expect(segs.getByText('Đoạn 2 chồng lấn với đoạn 1.')).toBeVisible();
    await segs.getByRole('spinbutton', { name: 'Bắt đầu đoạn 2 (giây)' }).fill('30');
    await expect(segs.getByText(/Đoạn 2 (chồng lấn|vượt quá)/)).toHaveCount(0);
    // an auto-graded Question Bank question asked at a time inside the audio
    const questions = editor.locator('.ant-card').filter({ has: page.getByTestId('audio-questions') });
    await pickQuestion(page, questions, AUDIO_QUESTION, 'single_choice');
    await expect(page.getByTestId('audio-questions').locator('.ant-list-item')).toHaveCount(1);
    await questions.getByRole('checkbox', { name: 'Hỏi tại mốc thời gian' }).check();
    const at = questions.getByRole('spinbutton', { name: 'Mốc của câu 1 (giây)' });
    await at.fill('60');
    await expect(questions.getByText('Mốc của câu 1 nằm ngoài thời lượng âm thanh.')).toBeVisible();
    await at.fill('20');
    await expect(questions.getByText('Mốc của câu 1 nằm ngoài thời lượng âm thanh.')).toHaveCount(0);
    // listening rules: 2 plays, no speed change, transcript always
    await editor.getByRole('spinbutton', { name: 'Số lần nghe tối đa' }).fill('2');
    await editor.getByRole('switch', { name: 'Cho phép đổi tốc độ' }).click();
    await pick(page, 'Hiện transcript', /^Luôn hiện$/, editor);
    // save → createCmsActivity 201 once, with an Idempotency-Key
    const bar = page.getByRole('region', { name: BAR });
    const created = page.waitForResponse((r) => CREATE.test(new URL(r.url()).pathname) && r.request().method() === 'POST', { timeout: 60_000 });
    await bar.getByRole('button', { name: 'Lưu' }).click();
    const res = await created;
    expect(res.status(), await res.text()).toBe(201);
    const created201 = (await res.json()) as { data?: unknown };
    const saved = (created201.data ?? created201) as { config?: { content?: { segments?: unknown[]; questions?: { at_ms?: number }[] }; interaction?: Record<string, unknown> } };
    expect(saved.config?.content?.segments).toHaveLength(2);
    expect(saved.config?.content?.questions?.[0]?.at_ms).toBe(20_000);
    expect(saved.config?.interaction).toMatchObject({ max_plays: 2, allow_speed_change: false, show_transcript: 'always' });
    await page.waitForURL(/\/content-studio\/activities\/[0-9a-f-]{36}$/, { timeout: 60_000 });
    page.off('request', onRequest);
    evidence(`evidence 19: audio draft ${new URL(page.url()).pathname.split('/').pop()}`);
    expect(creates).toHaveLength(1);
    expect(creates[0]).toMatch(/.{8,}/);
    // a config broken in flight (overlapping segments) → the server answers 422 ACTIVITY_CONFIG_INVALID on the field
    await page.route(ONE, async (r) => {
      if (r.request().method() !== 'PATCH') return r.continue();
      const body = JSON.parse(r.request().postData() ?? '{}') as { config?: { content?: { segments?: { start_ms: number }[] } } };
      const s = body.config?.content?.segments;
      if (s?.[1]) s[1].start_ms = 10_000;
      return r.continue({ postData: JSON.stringify(body) });
    });
    try {
      const patched = page.waitForResponse((r) => ONE.test(r.url()) && r.request().method() === 'PATCH', { timeout: 60_000 });
      await page.getByRole('textbox', { name: 'Mô tả (Tiếng Việt)' }).fill('Mô tả kiểm thử 422');
      await bar.getByRole('button', { name: 'Lưu' }).click();
      const bad = await patched;
      expect(bad.status()).toBe(422);
      const problem = (await bad.json()) as { code?: string; trace_id?: string; errors?: { field?: string }[] };
      expect(problem.code).toBe('ACTIVITY_CONFIG_INVALID');
      evidence(`evidence 19: 422 ${problem.code} ${problem.errors?.map((e) => e.field).join(',')} trace ${problem.trace_id}`);
      await expect(bar).toContainText('/config/content/segments', { timeout: 30_000 });
    } finally {
      await page.unroute(ONE);
    }
    const ok = page.waitForResponse((r) => ONE.test(r.url()) && r.request().method() === 'PATCH', { timeout: 60_000 });
    await page.getByRole('textbox', { name: 'Mô tả (Tiếng Việt)' }).fill('Mô tả kiểm thử');
    await bar.getByRole('button', { name: 'Lưu' }).click();
    expect((await ok).status()).toBe(200);
    await expect(bar).not.toContainText('/config/content/segments');
  });

  test('20: simulation — templates, parameter form from parameter_schema (no script field), goal metrics → saved', async () => {
    test.setTimeout(6 * 60_000);
    const { page } = author;
    const listed = page.waitForResponse((r) => TEMPLATES.test(r.url()) && r.request().method() === 'GET', { timeout: 60_000 });
    await openBuilder(page, 'Mô phỏng');
    const editor = page.getByTestId('simulation-editor');
    await expect(editor).toBeVisible({ timeout: 30_000 });
    const tplRes = await listed;
    expect(tplRes.status()).toBe(200);
    type Tpl = { template_code: string; template_version: number; parameter_schema?: { properties?: Record<string, { title?: string }> }; metrics?: { metric: string }[] };
    const templates = ((await tplRes.json()) as { data: Tpl[] }).data;
    const lever = templates.find((x) => x.template_code === 'physics.lever');
    expect(lever, 'template physics.lever of listSimulationTemplates').toBeTruthy();
    await fillMeta(page, `[E2E] Mô phỏng F066 ${run}`);
    await pick(page, 'Template mô phỏng', /physics\.lever/, editor);
    // one field per parameter_schema property, nothing to type code into
    const params = page.getByTestId('simulation-parameters');
    await expect(params).toBeVisible();
    const props = Object.entries(lever!.parameter_schema?.properties ?? {});
    expect(props.length).toBeGreaterThan(0);
    await expect(params.locator('.ant-form-item')).toHaveCount(props.length);
    for (const [name, s] of props) await expect(params.getByText(s.title ?? name, { exact: true })).toBeVisible();
    await expect(editor.locator('textarea')).toHaveCount(0);
    await expect(editor.getByRole('textbox', { name: /script|code|mã nguồn/i })).toHaveCount(0);
    await expect(editor.getByText('Mô phỏng chỉ dùng template đóng gói sẵn; không có ô nhập script hay mã.')).toBeVisible();
    // a goal: the metric list is the template metrics
    await editor.getByRole('button', { name: '+ Thêm mục tiêu' }).click();
    await editor.getByRole('textbox', { name: 'Mô tả mục tiêu 1' }).fill('Cân bằng đòn bẩy');
    await editor.getByRole('combobox', { name: 'Đại lượng của mục tiêu 1', exact: true }).locator('xpath=ancestor::div[contains(@class,"ant-select")][1]').click();
    const offered = (await openOptions(page).allTextContents()).map((x) => x.split(' (')[0]);
    expect(offered.sort()).toEqual((lever!.metrics ?? []).map((m) => m.metric).sort());
    await openOptions(page).first().click();
    await page.keyboard.press('Escape');
    // a step, a conclusion question, seed policy and runs
    await editor.getByRole('button', { name: '+ Thêm bước' }).click();
    await editor.getByRole('textbox', { name: 'Hướng dẫn bước 1' }).fill('Đặt vật 2 kg ở nấc 2 bên trái');
    const conclusion = editor.locator('.ant-card').filter({ hasText: 'Câu hỏi kết luận' });
    await pickQuestion(page, conclusion, SIM_QUESTION, 'single_choice');
    await pick(page, 'Cách sinh số ngẫu nhiên', /^Cố định$/, editor);
    await editor.getByRole('spinbutton', { name: 'Số lần chạy tối đa' }).fill('3');
    // save with the required parameters empty → the server checks them with the template rules: 422
    // ACTIVITY_CONFIG_INVALID on /config/content/parameters, shown under the parameter form
    const bar = page.getByRole('region', { name: BAR });
    const refused = page.waitForResponse((r) => CREATE.test(new URL(r.url()).pathname) && r.request().method() === 'POST', { timeout: 60_000 });
    await bar.getByRole('button', { name: 'Lưu' }).click();
    const bad = await refused;
    expect(bad.status()).toBe(422);
    const problem = (await bad.json()) as { code?: string; trace_id?: string; errors?: { field?: string }[] };
    expect(problem.code).toBe('ACTIVITY_CONFIG_INVALID');
    expect(problem.errors?.map((e) => e.field)).toContain('/config/content/parameters');
    evidence(`evidence 20: 422 ${problem.code} /config/content/parameters trace ${problem.trace_id}`);
    await expect(params.locator('.ant-typography-danger')).toBeVisible({ timeout: 30_000 });
    // the required parameters filled through the generated form → createCmsActivity 201
    const values: Record<string, string> = { arm_length_m: '2', slots_per_side: '4', mass_1_kg: '2', mass_2_kg: '1' };
    for (const [name, s] of props) if (values[name]) await params.getByRole('spinbutton', { name: s.title ?? name, exact: true }).fill(values[name]);
    const created = page.waitForResponse((r) => CREATE.test(new URL(r.url()).pathname) && r.request().method() === 'POST', { timeout: 60_000 });
    await bar.getByRole('button', { name: 'Lưu' }).click();
    const res = await created;
    expect(res.status(), await res.text()).toBe(201);
    simulationBody = res.request().postData() ?? undefined;
    const body = (await res.json()) as { data?: unknown };
    const saved = (body.data ?? body) as { config?: { content?: { template_code?: string; seed_policy?: string; goals?: unknown[] }; interaction?: { max_runs?: number } } };
    expect(saved.config?.content).toMatchObject({ template_code: 'physics.lever', seed_policy: 'fixed' });
    expect(saved.config?.content?.goals).toHaveLength(1);
    expect(saved.config?.interaction?.max_runs).toBe(3);
    await page.waitForURL(/\/content-studio\/activities\/[0-9a-f-]{36}$/, { timeout: 60_000 });
    evidence(`evidence 20: simulation draft ${new URL(page.url()).pathname.split('/').pop()}`);
  });

  test('20: ad.truong.a without learning_content.activity.write — no create button, read-only editor, API 403', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    const s = await openSession(browser, 'ad.truong.a');
    try {
      const { page } = s;
      const seen = page.waitForRequest((r) => /\/api\/v1\/cms\/learning\/activities(\?|$)/.test(r.url()) && r.method() === 'GET', { timeout: 60_000 });
      await spaGoto(page, '/content-studio/activities');
      const listReq = await seen;
      await expect(page.getByText('Bạn chỉ có quyền xem hoạt động học tập.')).toBeVisible({ timeout: 60_000 });
      await expect(page.getByRole('button', { name: 'Tạo hoạt động' })).toHaveCount(0);
      // the simulation editor opened by URL stays read only: no goal/step buttons, the template select disabled, no "Lưu"
      await spaGoto(page, '/content-studio/activities/new?type=simulation');
      const editor = page.getByTestId('simulation-editor');
      await expect(editor).toBeVisible({ timeout: 60_000 });
      await expect(editor.getByRole('button', { name: '+ Thêm mục tiêu' })).toHaveCount(0);
      await expect(editor.getByRole('button', { name: '+ Thêm bước' })).toHaveCount(0);
      await expect(editor.getByRole('combobox', { name: 'Template mô phỏng', exact: true })).toBeDisabled();
      const save = page.getByRole('region', { name: BAR }).getByRole('button', { name: 'Lưu' });
      if (await save.count()) await expect(save).toBeDisabled();
      // the server refuses the same create request sent with this session (R7: authorization in Go, not only the UI)
      test.skip(!simulationBody, 'no simulation body captured from scenario 20');
      const headers: Record<string, string> = {};
      for (const [k, v] of Object.entries(listReq.headers())) if (k === 'authorization' || k.startsWith('x-')) headers[k] = v;
      const url = new URL(listReq.url());
      const denied = await page.request.post(`${url.origin}${url.pathname}`, {
        headers: { ...headers, 'content-type': 'application/json', 'idempotency-key': uuidv7() },
        data: simulationBody,
      });
      expect(denied.status(), await denied.text()).toBe(403);
      const refusal = (await denied.json()) as { code?: string; trace_id?: string };
      expect(refusal.code).toBe('PERMISSION_DENIED');
      evidence(`evidence 20: ad.truong.a createCmsActivity 403 ${refusal.code} trace ${refusal.trace_id}`);
    } finally {
      await s.close();
    }
  });
});
