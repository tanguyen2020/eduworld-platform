// @F108 T031 — the life of a competition configuration on the REAL stack (OQ F051-9), F108-AC-10 (also AC-05, AC-07):
//   `tc.thidau` (competition_admin) writes a challenge template of this run and sends it for review; as its author he has no
//     "Duyệt" and the server refuses his publish with 403 PERMISSION_DENIED (F108-AC-02);
//   `sa.admin` approves it and publishes it "Có hiệu lực ngay" (one Idempotency-Key, If-Match); a published version has no save;
//   `tc.thidau` makes a draft from v1, changes it, sends it; `sa.admin` approves and publishes v2, compares v1 → v2, rolls back to
//     v1 with a reason and takes the template off with a reason; the release history lists the four releases.
// The template (`e2e_f108_<stamp>`) is assigned to no tenant, so no school ever sees it, and ends unpublished, also after a failure
// (configurations are never deleted, AGENTS R21). The nested payload of v1 is posted by the author's session, the rest is done on
// the screens. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Page, type Response } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, problemCode, type DirectApi } from '../support/directApi';
import { spaGoto } from '../support/nav';
import { waitReady } from '../support/platformAdmin';
import { statusBar } from '../support/questionEditor';
import { openSession, type Session } from '../support/session';

const TYPE = 'challenge-templates';
const CODE = `e2e_f108_${Date.now().toString(36)}`;
const PAYLOAD = {
  schema_version: 1,
  code: CODE,
  kind: 'grade_challenge',
  format: 'tournament',
  name: `Giải thử ${CODE}`,
  description: 'Mẫu của lượt kiểm thử E2E F108.',
  grade_levels: [4],
  mode: 'battle_1v1',
  tournament: { format: 'single_elim', participant_type: 'individual', team_size: null, max_entries: 8, min_entries: 4, seeding_policy: 'random', auto_confirm: false, round_gap_minutes: 5, bracket_reset: false },
  schedule: { min_lead_minutes: 30, max_lead_days: 60, max_duration_minutes: 480 },
  allowed_params: ['subject_id'],
  reward_rule_refs: [{ rule_id: 'champion', rank_min: 1, rank_max: 1, points: 10, reward_ref: { badge_code: 'badge.tournament_champion' } }],
  reward_summary: 'Huy hiệu vô địch.',
};

test.describe('@F108 competition configuration: review, publish, compare, rollback (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  let author: Session;
  let admin: Session;
  let authorApi: DirectApi;
  let adminApi: DirectApi;
  let id: string | undefined;

  const read = async () => {
    const r = await adminApi.call('GET', `/game-admin/${TYPE}/${id}/versions?limit=20`, { internal: true, tenant: null });
    expect(r.status(), 'listGameConfigVersions').toBe(200);
    return (await r.json()) as { current_version?: number | null };
  };

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    author = await openSession(browser, 'tc.thidau');
    admin = await openSession(browser, 'sa.admin');
    authorApi = directApi(author.page);
    adminApi = directApi(admin.page);
    for (const [s, api] of [[author, authorApi], [admin, adminApi]] as const) {
      await spaGoto(s.page, '/game-ops/competition');
      await waitReady(api);
    }
  });
  test.afterAll(async () => {
    try {
      if (id && adminApi?.ready() && (await read()).current_version) {
        const r = await adminApi.call('POST', `/game-admin/${TYPE}/${id}:unpublish`, { internal: true, tenant: null, idempotent: true, body: { reason: 'e2e-f108 cleanup' } });
        expect(r.status(), 'cleanup: unpublish').toBeLessThan(300);
      }
    } finally {
      await author?.close();
      await admin?.close();
    }
  });

  test('AC-10: draft → review → publish → v2 → compare → rollback → unpublish', async () => {
    test.setTimeout(8 * 60_000);
    const url = (v: number) => `/game-ops/competition/${TYPE}/${id}/v/${v}`;
    const answer = (page: Page, tail: RegExp) => page.waitForResponse((r) => r.url().includes(`/game-admin/${TYPE}`) && tail.test(r.url()) && r.request().method() !== 'GET');
    const ok = async (r: Response, what: string) => expect(r.status(), `${what} ${r.status() < 300 ? '' : `${await problemCode(r)}`}`).toBeLessThan(300);
    const act = async (page: Page, button: string | RegExp, tail: RegExp, what: string) => {
      const answered = answer(page, tail);
      await statusBar(page).getByRole('button', { name: button, exact: typeof button === 'string' }).click();
      const r = await answered;
      await ok(r, what);
      expect(r.request().headers()['idempotency-key'], `${what}: Idempotency-Key`).toBeTruthy();
      return r;
    };
    const review = async (version: number) => {
      const { page } = admin;
      await spaGoto(page, url(version));
      await expect(statusBar(page).getByText('Đang duyệt', { exact: false })).toBeVisible({ timeout: 60_000 });
      await act(page, 'Duyệt', /:transition$/, `approve v${version}`);
      await statusBar(page).getByRole('button', { name: 'Xuất bản ngay', exact: true }).click({ timeout: 30_000 });
      const dialog = page.getByRole('dialog', { name: `Xuất bản v${version}` });
      await expect(dialog.getByRole('radio', { name: 'Có hiệu lực ngay' })).toBeChecked();
      await dialog.getByRole('textbox', { name: 'Ghi chú thay đổi' }).fill(`${CODE} v${version}`);
      const published = answer(page, /:publish$/);
      await dialog.getByRole('button', { name: 'Xuất bản ngay' }).click();
      const r = await published;
      await ok(r, `publish v${version}`);
      expect(r.request().headers()['idempotency-key'], 'publish: Idempotency-Key').toBeTruthy();
      expect(r.request().headers()['if-match'], 'publish: If-Match').toBeTruthy();
      await expect(dialog).toBeHidden({ timeout: 30_000 });
      await expect(statusBar(page).getByText(`v${version}`, { exact: false }).first()).toBeVisible({ timeout: 30_000 });
      await expect(statusBar(page).getByRole('button', { name: 'Lưu', exact: true }), 'a published version is read only').toHaveCount(0);
      expect((await read()).current_version, 'current version').toBe(version);
    };

    // v1: written and sent by the competition admin
    const created = await authorApi.call('POST', `/game-admin/${TYPE}`, { internal: true, tenant: null, idempotent: true, body: { title: CODE, payload: PAYLOAD } });
    expect(created.status(), `createGameConfig ${created.status() < 300 ? '' : await created.text()}`).toBe(201);
    id = ((await created.json()) as { config_id: string }).config_id;
    const { page } = author;
    await spaGoto(page, url(1));
    await expect(page.locator(`#gf-${TYPE}-description`)).toHaveValue(PAYLOAD.description, { timeout: 60_000 });
    const submitted = await act(page, 'Gửi duyệt', /:transition$/, 'submit v1');
    await expect(statusBar(page).getByRole('button', { name: 'Duyệt', exact: true }), 'the author does not review').toHaveCount(0);
    const refused = await authorApi.call('POST', `/game-admin/${TYPE}/${id}/versions/1:publish`, { internal: true, tenant: null, idempotent: true, headers: { 'if-match': (await submitted.allHeaders()).etag ?? '"1"' }, body: {} });
    expect(refused.status(), 'publish without game.content.publish').toBe(403);
    expect(await problemCode(refused)).toBe('PERMISSION_DENIED');
    await review(1);

    // v2: a new draft from the published version, one field changed
    await spaGoto(page, '/game-ops/competition');
    await spaGoto(page, url(1));
    await statusBar(page).getByRole('button', { name: 'Tạo bản nháp từ v1' }).click({ timeout: 60_000 });
    await page.waitForURL((u) => u.pathname === url(2), { timeout: 30_000 });
    const description = page.locator(`#gf-${TYPE}-description`);
    await expect(description).toBeEnabled({ timeout: 30_000 });
    const text = `${PAYLOAD.description} Bản 2.`;
    const saved = page.waitForResponse((r) => r.request().method() === 'PATCH' && r.url().endsWith(`${id}/versions/2`));
    await description.fill(text);
    await ok(await saved, 'updateGameConfigDraft');
    await act(page, 'Gửi duyệt', /:transition$/, 'submit v2');
    await review(2);

    // compare, rollback, history, unpublish
    const op = admin.page;
    await op.getByRole('tab', { name: 'Phiên bản' }).click();
    const panel = op.getByTestId('versions-panel');
    await expect(panel.getByText('Người chơi đang nhận v2.')).toBeVisible({ timeout: 30_000 });
    for (const v of [1, 2]) await panel.getByRole('checkbox', { name: `Chọn v${v}` }).check();
    await panel.getByRole('button', { name: 'So sánh 2 phiên bản' }).click();
    await expect(op.getByTestId('version-diff')).toContainText('Bản 2.', { timeout: 30_000 });
    await panel.getByRole('button', { name: 'Rollback về v1' }).click();
    const confirm = async (title: string, tail: RegExp, reason: string) => {
      const dialog = op.getByRole('dialog', { name: title });
      await dialog.locator('.ant-modal-footer .ant-btn-primary').click();
      await expect(dialog.locator('.ant-form-item-explain-error').first(), 'the reason is mandatory').toBeVisible();
      await dialog.getByRole('textbox').fill(reason);
      const answered = answer(op, tail);
      await dialog.locator('.ant-modal-footer .ant-btn-primary').click();
      await ok(await answered, title);
      await expect(dialog).toBeHidden({ timeout: 30_000 });
    };
    await confirm('Rollback v2 → v1', /:rollback$/, `${CODE}: về bản 1`);
    await expect(panel.getByText('Người chơi đang nhận v1.')).toBeVisible({ timeout: 30_000 });
    expect((await read()).current_version).toBe(1);
    await panel.getByRole('button', { name: 'Gỡ xuất bản' }).click();
    await confirm('Gỡ xuất bản', /:unpublish$/, `${CODE}: hết kiểm thử`);
    await expect(panel.getByText('Chưa xuất bản (hoặc đã gỡ).')).toBeVisible({ timeout: 30_000 });
    expect((await read()).current_version ?? null, 'nothing published any more').toBeNull();
    await op.getByRole('tab', { name: 'Lịch sử phát hành' }).click();
    const releases = op.getByTestId('release-timeline').locator('[data-release]');
    await expect(releases).toHaveCount(4, { timeout: 30_000 });
    await expect(op.getByTestId('release-timeline')).toContainText(`${CODE}: về bản 1`);
  });
});
