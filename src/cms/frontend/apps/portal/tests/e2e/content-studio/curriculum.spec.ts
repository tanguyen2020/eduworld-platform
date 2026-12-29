// @F053 T049 — curriculum tree on the REAL stack (OQ F051-9):
//   AC-26 `cm.noidung` opens "Chương trình học": the tree Môn → Khối → Chủ đề → LO comes from listCmsSubjects,
//         listCmsCurricula, listCmsTopics and listCmsObjectives; a published version is read only (no drag, no add);
//   AC-29 `qlcm.truong.a` (th-demo-a) sees the platform curriculum "Từ EduWorld", read only, and can create the
//         tenant's own curriculum ("Tạo chương trình riêng", X-Tenant-Id of th-demo-a); the server refuses
//         transitionCurriculumVersion on the platform curriculum to this account with 403;
//   AC-27 on the own draft, a topic dragged onto another sends updateTopic (`parent_topic_id`) with If-Match;
//   AC-28 a prerequisite that closes a cycle is refused by the server and shown on the field;
//   AC-30 (partly) the workflow buttons call the curriculum workflow API: author `qlcm.truong.a` submits, the author
//         cannot approve (four eyes, 422 INVALID_STATE_TRANSITION), `sa.admin` with TH Demo A as target approves via
//         the API, the author is offered "Xuất bản" (not pressed: the "missing yccd" list applies only to GDPT2018);
//   tenant isolation: `ad.truong.b` (pgd-demo) does not see the th-demo-a curriculum and the server answers 404/403.
// The create dialog requires the subject and grade(s) (fix of the T049 finding, spec Clarifications 2026-12-10): the
// draft is created with one subject × grade pair (Toán, khối 3) saved by updateCurriculumVersionDraft. The author sees
// "Duyệt" disabled with the four-eyes reason (UI mirror of the server rule). The curriculum is named
// `E2E_F053_<STAMP>` / `e2e-f053-<stamp>` and soft-deleted at the end. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD;
// skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Page } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, problemCode, type DirectApi } from '../support/directApi';
import { openOptions, spaGoto } from '../support/nav';
import { F053 } from '../support/questionEditor';
import { enterTenant, openSession, type Session } from '../support/session';

const PAGE = '/content-studio/curriculum';
const TREE = 'Cây chương trình';
const STAMP = Date.now().toString(36).toUpperCase();
const CODE = `E2E_F053_${STAMP}`;
const NAME = `${F053.namePrefix}-${STAMP.toLowerCase()} Chương trình riêng`;

interface Curriculum {
  curriculum_id: string;
  code: string;
  owner_scope?: string;
}

async function pickCurriculum(page: Page, label: RegExp): Promise<void> {
  await page.getByRole('combobox', { name: 'Chương trình', exact: true }).click({ force: true });
  await page.getByRole('combobox', { name: 'Chương trình', exact: true }).fill(label.source.slice(0, 20));
  await openOptions(page).filter({ hasText: label }).first().click();
}

const treeItem = (page: Page, name: RegExp) => page.getByRole('tree', { name: TREE }).getByRole('treeitem', { name });

test.describe('@F053 curriculum tree (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let manager: Session;
  let api: DirectApi;
  let own: Curriculum | undefined;
  let platform: Curriculum | undefined;

  test.afterAll(async () => {
    if (own && api?.ready()) {
      const del = await api.call('DELETE', `/cms/learning/curricula/${own.curriculum_id}`);
      let status = del.status();
      if (status === 428 || status === 412) {
        const etag = (await api.call('GET', `/cms/learning/curricula/${own.curriculum_id}`)).headers()['etag'];
        status = (await api.call('DELETE', `/cms/learning/curricula/${own.curriculum_id}`, { headers: etag ? { 'if-match': etag } : {} })).status();
      }
      test.info().annotations.push({ type: 'cleanup', description: `soft-delete curriculum ${CODE}: ${status}` });
    }
    await manager?.close();
  });

  test('AC-26: cm.noidung sees Môn → Khối → Chủ đề → LO from the four list operations; published = read only', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    const s = await openSession(browser, F053.accounts.author);
    try {
      const { page } = s;
      const ops = ['subjects', 'curricula', 'topics', 'objectives'].map((op) =>
        page.waitForResponse((r) => new RegExp(`/api/v1/cms/learning/${op}(\\?|$)`).test(r.url()) && r.request().method() === 'GET', { timeout: 60_000 }),
      );
      await spaGoto(page, PAGE);
      for (const r of await Promise.all(ops)) expect(r.status(), r.url().replace(/\?.*/, '')).toBe(200);
      await expect(page.getByRole('tree', { name: TREE })).toBeVisible({ timeout: 60_000 });
      await expect(treeItem(page, /^caret-down Toán$/).first()).toBeVisible();
      await expect(treeItem(page, /Khối 3$/).first()).toBeVisible();
      await expect(treeItem(page, /MATH\.G3\.T01 /).first()).toBeVisible();
      await expect(treeItem(page, /^MATH\.G3\.NUM\.MUL_TABLE\.2 — /).first()).toBeVisible();
      // published version: nothing to edit
      await expect(page.getByText('Đã phát hành').first()).toBeVisible();
      await expect(page.getByRole('button', { name: 'Thêm chủ đề' })).toHaveCount(0);
      await expect(page.getByRole('tree', { name: TREE }).locator('[draggable="true"]')).toHaveCount(0);
    } finally {
      await s.close();
    }
  });

  test('AC-29: qlcm.truong.a — platform curriculum "Từ EduWorld" read only; own curriculum created; server 403 on platform transition', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    manager = await openSession(browser, F053.accounts.tenantManager);
    api = directApi(manager.page);
    const { page } = manager;
    await enterTenant(page, /TH Demo A/);
    const listed = page.waitForResponse((r) => /\/api\/v1\/cms\/learning\/curricula(\?|$)/.test(r.url()), { timeout: 60_000 });
    await spaGoto(page, PAGE);
    const all = ((await (await listed).json()) as { data: Curriculum[] }).data;
    platform = all.find((c) => c.owner_scope === 'platform');
    expect(platform, 'a platform curriculum is assigned to th-demo-a').toBeTruthy();
    // the screen may open on a tenant curriculum (th-demo-a keeps own ones): pick the platform one
    await pickCurriculum(page, new RegExp(platform!.code));
    await expect(page.getByText('Từ EduWorld').first()).toBeVisible({ timeout: 60_000 });
    await expect(page.getByRole('button', { name: 'Thêm chủ đề' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'Gửi duyệt', exact: true })).toHaveCount(0);

    const transition = await api.call('POST', `/cms/learning/curricula/${platform!.curriculum_id}/versions/1:transition`, { idempotent: true, headers: { 'if-match': 'W/"1"' }, body: { action: 'submit_review' } });
    expect(transition.status(), 'transitionCurriculumVersion on the platform curriculum').toBe(403);
    expect(await problemCode(transition)).toMatch(/PERMISSION_DENIED|FORBIDDEN/);

    await page.getByRole('button', { name: 'Tạo chương trình riêng' }).click();
    const dialog = page.getByRole('dialog', { name: 'Tạo chương trình riêng' });
    await dialog.getByLabel('Mã chương trình').or(dialog.getByRole('textbox').first()).first().fill(CODE);
    await dialog.getByRole('textbox').nth(1).fill(NAME);
    // subject and grade are required (no POST without them)
    await dialog.getByRole('button', { name: 'Tạo', exact: true }).click();
    await expect(dialog.getByText('Trường này bắt buộc.').first()).toBeVisible({ timeout: 15_000 });
    await dialog.getByRole('combobox', { name: 'Môn học' }).click({ force: true });
    await openOptions(page).filter({ hasText: /^Toán/ }).first().click();
    await dialog.getByRole('combobox', { name: 'Khối lớp' }).click({ force: true });
    await openOptions(page).filter({ hasText: /^Khối 3$/ }).first().click();
    await page.keyboard.press('Escape');
    const pairs = page.waitForResponse((r) => /\/api\/v1\/cms\/learning\/curricula\/[^/]+\/versions\/1$/.test(r.url()) && r.request().method() === 'PATCH', { timeout: 60_000 });
    const created = page.waitForResponse((r) => /\/api\/v1\/cms\/learning\/curricula$/.test(r.url()) && r.request().method() === 'POST', { timeout: 60_000 });
    await dialog.getByRole('button', { name: 'Tạo', exact: true }).click();
    const res = await created;
    expect(res.status(), 'createCurriculum').toBe(201);
    expect(res.request().headers()['x-tenant-id'], 'created in the session tenant').toBe(api.tenant());
    own = (await res.json()) as Curriculum;
    const saved = await pairs;
    expect(saved.status(), `updateCurriculumVersionDraft (subject × grade) ${saved.status() < 300 ? '' : await saved.text()}`).toBeLessThan(300);
    expect(saved.request().postDataJSON()).toMatchObject({ subject_grades: [{ grade_level: 3 }] });
    await expect(page.getByRole('combobox', { name: 'Chương trình', exact: true }).locator('xpath=ancestor::div[contains(concat(" ", @class, " "), " ant-select ")][1]')).toContainText(CODE, { timeout: 30_000 });
  });

  test('AC-27/28/30: own draft — topics, drag with If-Match, prerequisite cycle refused, four-eyes workflow', async ({ browser }) => {
    test.setTimeout(6 * 60_000);
    const { page } = manager;
    // the draft holds the subject × grade pair chosen in the create dialog (AC-29 test)
    const v = await api.call('GET', `/cms/learning/curricula/${own!.curriculum_id}/versions/1`);
    expect(v.status()).toBe(200);
    expect(((await v.json()) as { subject_grades?: { grade_level: number }[] }).subject_grades?.map((x) => x.grade_level)).toEqual([3]);
    // reload the screen on the own curriculum
    await spaGoto(page, '/content-studio');
    await spaGoto(page, PAGE);
    await pickCurriculum(page, new RegExp(CODE));
    await expect(treeItem(page, /Khối 3$/).first()).toBeVisible({ timeout: 60_000 });

    const addTopic = async (code: string, name: string) => {
      await treeItem(page, /Khối 3$/).first().click();
      await page.getByRole('button', { name: 'Thêm chủ đề' }).click();
      const d = page.getByRole('dialog', { name: 'Thêm chủ đề' });
      await d.getByRole('textbox').first().fill(code);
      await d.getByRole('textbox').nth(1).fill(name);
      const c = page.waitForResponse((r) => /\/api\/v1\/cms\/learning\/topics$/.test(r.url()) && r.request().method() === 'POST', { timeout: 60_000 });
      await d.getByRole('button', { name: 'Tạo', exact: true }).click();
      expect((await c).status(), `createTopic ${code}`).toBe(201);
      await expect(treeItem(page, new RegExp(`${code} `)).first()).toBeVisible({ timeout: 30_000 });
    };
    await addTopic(`${CODE}.T01`, `${F053.namePrefix} Chủ đề một`);
    await addTopic(`${CODE}.T02`, `${F053.namePrefix} Chủ đề hai`);

    // AC-27: drag T01 below T02 → updateTopic with If-Match
    const moved = page.waitForResponse((r) => /\/api\/v1\/cms\/learning\/topics\/[^/?]+$/.test(r.url()) && r.request().method() === 'PATCH', { timeout: 60_000 });
    // HTML5 drag of the antd tree: press on T01, move over the lower half of T02 in small steps (dragenter/dragover)
    // at the same indent (rc-tree reads a move to the right as nesting) → T01 goes after T02 (sort_order 2). Above the
    // first topic would read as "end of the grade", i.e. no move.
    const from = (await treeItem(page, new RegExp(`${CODE}\\.T01 `)).first().locator('.ant-tree-node-content-wrapper').boundingBox())!;
    const to = (await treeItem(page, new RegExp(`${CODE}\\.T02 `)).first().locator('.ant-tree-node-content-wrapper').boundingBox())!;
    await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2);
    await page.mouse.down();
    await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2 + 4, { steps: 4 });
    await page.mouse.move(from.x + from.width / 2, to.y + to.height * 0.8, { steps: 12 });
    await page.mouse.move(from.x + from.width / 2, to.y + to.height * 0.85, { steps: 2 });
    await page.mouse.up();
    const m = await moved;
    expect(m.request().headers()['if-match'], 'updateTopic If-Match').toBeTruthy();
    expect(m.status(), 'updateTopic').toBeLessThan(300);
    expect(JSON.stringify(m.request().postDataJSON())).toMatch(/parent_topic_id|position|sort_order/);

    // AC-28: LO A, LO B (prerequisite A), then A with prerequisite B → cycle refused on the field
    const loForm = page.getByRole('form', { name: 'Mục tiêu học tập' });
    const addLo = async (code: string, prereq?: string) => {
      await treeItem(page, new RegExp(`${CODE}\\.T01 `)).first().click();
      await loForm.getByLabel('Mã LO').fill(code);
      await loForm.getByLabel('Mô tả').fill(`${F053.namePrefix} mục tiêu ${code}`);
      if (prereq) {
        await loForm.getByRole('combobox', { name: /LO tiên quyết/ }).click({ force: true });
        await openOptions(page).filter({ hasText: prereq }).first().click();
        await page.keyboard.press('Escape');
      }
      const c = page.waitForResponse((r) => /\/api\/v1\/cms\/learning\/objectives$/.test(r.url()) && r.request().method() === 'POST', { timeout: 60_000 });
      await loForm.getByRole('button', { name: 'Thêm LO' }).click();
      const cr0 = await c;
      expect(cr0.status(), `createObjective ${code} ${cr0.status() === 201 ? '' : `${await cr0.text()} <= ${cr0.request().postData() ?? ''}`}`).toBe(201);
      await expect(treeItem(page, new RegExp(`^${code.replace(/\./g, '\\.')} — `)).first()).toBeVisible({ timeout: 30_000 });
    };
    const loA = `MATH.G3.TEST.${CODE}_A`; // <SUBJECT>.G<grade>.<STRAND>.<SKILL> (CURRICULUM_MODEL §4)
    const loB = `MATH.G3.TEST.${CODE}_B`;
    await addLo(loA);
    await addLo(loB, loA);
    await treeItem(page, new RegExp(`^${loA.replace(/\./g, '\\.')} — `)).first().click();
    await loForm.getByRole('combobox', { name: /LO tiên quyết/ }).click({ force: true });
    await openOptions(page).filter({ hasText: loB }).first().click();
    await page.keyboard.press('Escape');
    const cycle = page.waitForResponse((r) => /\/api\/v1\/cms\/learning\/objectives\/[^/?]+$/.test(r.url()) && r.request().method() === 'PATCH', { timeout: 60_000 });
    await loForm.getByRole('button', { name: 'Lưu' }).click();
    const cr = await cycle;
    expect(cr.status(), 'prerequisite cycle refused').toBe(422);
    await expect(loForm.getByText(/LO tiên quyết tạo thành vòng lặp/)).toBeVisible({ timeout: 30_000 });

    // AC-30 (partly): workflow buttons call the curriculum workflow API. The author submits; the
    // reviewer must differ from the author (INVALID_STATE_TRANSITION otherwise, checked below). The dev seed gives
    // ad.truong.a the dev-only role dev_curriculum_approver (curriculum.publish) for a UI approval, but a stack seeded
    // before 2026-12-10 lacks it, so System Admin approves through the API
    // with TH Demo A as the one target tenant (AGENTS R20); the author then presses "Xuất bản" in the UI.
    const step = async (pg: Page, name: string): Promise<number | null> => {
      const b = pg.getByRole('button', { name, exact: true }).first();
      if (!(await b.waitFor({ state: 'visible', timeout: 15_000 }).then(() => true).catch(() => false))) return null;
      const answered = pg.waitForResponse((r) => /\/curricula\/[^/]+\/versions\/1:(transition|publish)$/.test(r.url()), { timeout: 60_000 });
      await b.click();
      const r = await answered;
      test.info().annotations.push({ type: `curriculum ${name}`, description: String(r.status()) });
      if (r.status() !== 422) expect(r.status(), `${name} answered ${r.status() < 300 ? '' : await r.text()}`).toBeLessThan(300);
      return r.status();
    };
    expect(await step(page, 'Gửi duyệt'), 'submit by the author').toBe(200);
    // four eyes in the UI: the author's "Duyệt" is disabled and says why (the server stays the authority, below)
    await expect(page.getByTestId('curriculum-approve').getByRole('button', { name: 'Duyệt', exact: true })).toBeDisabled({ timeout: 30_000 });
    await expect(page.getByText(/Bạn là tác giả của phiên bản này/).first()).toBeVisible();
    const tenantA = api.tenant();
    expect(tenantA, 'X-Tenant-Id of th-demo-a').toBeTruthy();
    const versionEtag = async (a: DirectApi, tenant?: string | null) => (await a.call('GET', `/cms/learning/curricula/${own!.curriculum_id}/versions/1`, tenant === undefined ? {} : { tenant })).headers()['etag'] ?? '';
    // four eyes: the author cannot approve its own version
    const self = await api.call('POST', `/cms/learning/curricula/${own!.curriculum_id}/versions/1:transition`, { idempotent: true, headers: { 'if-match': await versionEtag(api) }, body: { action: 'approve' } });
    expect(self.status(), 'author approves its own version').toBe(422);
    expect(await problemCode(self)).toBe('INVALID_STATE_TRANSITION');
    const reviewer = await openSession(browser, 'sa.admin');
    try {
      const rapi = directApi(reviewer.page);
      await spaGoto(reviewer.page, '/content-studio');
      await expect.poll(() => rapi.ready(), { timeout: 30_000 }).toBe(true);
      const approved = await rapi.call('POST', `/cms/learning/curricula/${own!.curriculum_id}/versions/1:transition`, { tenant: tenantA, idempotent: true, headers: { 'if-match': await versionEtag(rapi, tenantA) }, body: { action: 'approve' } });
      expect(approved.status(), `approve by System Admin (target th-demo-a) ${approved.status() < 300 ? '' : await approved.text()}`).toBeLessThan(300);
    } finally {
      await reviewer.close();
    }
    // the approved version offers "Xuất bản" to the author. It is NOT pressed: yccd_ref is required only for the
    // GDPT2018 curriculum (curriculum.MissingYccd), so this tenant curriculum would publish and become a current
    // curriculum of th-demo-a for every other test; the "missing yccd" list needs a GDPT2018 draft (shared platform
    // data) — left open in tasks.md T049.
    await spaGoto(page, '/content-studio');
    await spaGoto(page, PAGE);
    await pickCurriculum(page, new RegExp(CODE));
    await expect(page.getByRole('button', { name: 'Xuất bản', exact: true }).first()).toBeVisible({ timeout: 30_000 });
    await expect(page.getByTestId('missing-yccd')).toHaveCount(0);
  });

  test('tenant isolation: ad.truong.b (pgd-demo) does not see the th-demo-a curriculum', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    const s = await openSession(browser, F053.accounts.otherTenant);
    try {
      const { page } = s;
      const other = directApi(page);
      await expect(page.getByRole('navigation', { name: 'Menu điều hướng' }).first()).toBeVisible({ timeout: 60_000 });
      await expect.poll(() => other.ready(), { timeout: 30_000 }).toBe(true);
      const read = await other.call('GET', `/cms/learning/curricula/${own!.curriculum_id}`);
      expect([403, 404], 'server read of the th-demo-a curriculum from pgd-demo').toContain(read.status());
      const list = await other.call('GET', '/cms/learning/curricula?limit=100');
      if (list.status() === 200) expect(JSON.stringify(await list.json())).not.toContain(CODE);
      await spaGoto(page, PAGE);
      const forbidden = page.getByText('Không có quyền truy cập', { exact: true });
      const tree = page.getByRole('heading', { name: 'Chương trình học', level: 1 });
      await expect(forbidden.or(tree).first()).toBeVisible({ timeout: 60_000 });
      await expect(page.getByText(CODE)).toHaveCount(0);
    } finally {
      await s.close();
    }
  });
});
