// @F142 T043 — quickstart scenario 26 (F142-AC-28, F142-AC-29, F142-AC-30; TC-UI-006) on the REAL stack: sa.admin opens
// "Vi phạm thi đấu" (/game-ops/integrity), filters the queue (status, mode, topbar tenant filter — searchable, every page
// loaded), opens the review left open by the live run, proposes a void through the form (10–1000 counter, one
// Idempotency-Key per click) and sees no approve button on its own proposal; sa.admin2 approves it on the UI and sees the
// effect states; ad.truong.a (school admin) opening the URL gets the 403 page without the game-ops chunk or any
// /game-admin call. axe (WCAG 2.0/2.1 A + AA, serious/critical) on the page, the review drawer and the void drawer.
// Voiding is IRREVERSIBLE, so the suite runs only on the review of a match made for it — a ranked match of the synthetic
// bots `lb.f142.*` of tenant common (R17), opened by the F142 T047 live run:
//   EW_E2E_F142_REVIEW_ID — the open review (manual) of that match
//   EW_E2E_F142_TENANT    — name of its tenant in the topbar filter (e.g. "EduWorld chung" or "common")
//   EW_E2E_F142_PENDING=1 — optional: sa.admin already proposed the void of that review (a rerun after the form step
//                           passed once). The queue is then filtered on "Đã đề xuất vô hiệu", the form is skipped (a second
//                           proposal answers 409 MATCH_VOID_EXISTS) and the pending proposal is found by its review_id.
// plus EW_E2E_PORTAL_URL, EW_E2E_PASSWORD and a dev portal with EW_PORTAL_DEV_INTERNAL_GATEWAY (workspace A is behind the
// internal gateway). Optional EW_E2E_SCREENSHOT_DIR (outside the repo): screenshots of the queue and of the void effects.
// No secret is written anywhere (AGENTS R4).
import { expect, test, type Page, type Response } from '@playwright/test';
import path from 'node:path';
import { axeViolations, describeFindings } from '../support/a11y';
import { e2eReady } from '../support/auth';
import { openOptions, openSelect, pickTenantFilter, spaGoto } from '../support/nav';
import { apiPath, recordNetwork, type NetworkLog } from '../support/network';
import { openSession, type Session } from '../support/session';

const REVIEW_ID = process.env.EW_E2E_F142_REVIEW_ID ?? '';
const TENANT = process.env.EW_E2E_F142_TENANT ?? '';
const SHOTS = process.env.EW_E2E_SCREENSHOT_DIR ?? '';
const PENDING = process.env.EW_E2E_F142_PENDING === '1';
/** Optional: an APPROVED void (its void_id or match_id) of the synthetic bots — read-only suite below, no write. */
const APPROVED_VOID_ID = process.env.EW_E2E_F142_APPROVED_VOID_ID ?? '';
const URL_PATH = '/game-ops/integrity';
const TITLE = 'Vi phạm thi đấu';
const FORBIDDEN = 'Không có quyền truy cập';
/** Modules of workspace A on the Vite dev server, or its build chunk (check-chunks.mjs). */
const GAME_OPS_CHUNK = /\/src\/workspaces\/game-ops\/|\/assets\/workspace-game-ops-[^/]*\.js$/;
const REVIEWS = /\/game-admin\/integrity-reviews(\?|$)/;
const VOIDS = /\/game-admin\/match-voids(\?|$)/;

const shot = async (page: Page, name: string) => {
  if (SHOTS)
    await page.screenshot({
      path: path.join(SHOTS, `f142-${name}.png`),
      fullPage: true,
    });
};

async function expectNoAxe(page: Page, selector: string) {
  const found = await axeViolations(page, selector);
  // colours of the flagged nodes (no text of the page) so a contrast finding can be checked against the admin tokens
  const colours = await page.evaluate(
    (targets) =>
      targets.map((t) => {
        const el = document.querySelector(t);
        const btn = el?.closest('button');
        const cs = el ? getComputedStyle(el) : null;
        return `${t}: color=${cs?.color} button-bg=${btn ? getComputedStyle(btn).backgroundColor : '-'} disabled=${btn?.disabled ?? '-'}`;
      }),
    found.flatMap((f) => f.targets),
  );
  expect(found, `${describeFindings(found)}\n${colours.join('\n')}`).toEqual([]);
}

/**
 * Waits until the antd drawers stopped moving: a drawer slides and fades in (motion 0.3 s), and axe measuring a
 * half-transparent panel reports the grey labels (the secondary text token) as low contrast against the page behind.
 */
async function settledDrawer(page: Page) {
  await expect(page.locator('.ant-drawer-content-wrapper[class*="-motion-"], .ant-drawer-mask[class*="-motion-"]')).toHaveCount(0, { timeout: 10_000 });
  await page.waitForTimeout(300);
}

const isList = (re: RegExp) => (r: Response) => r.request().method() === 'GET' && re.test(new URL(r.url()).pathname + new URL(r.url()).search);

/** Picks `label` in the antd select named `name` (SearchSelect: typing filters the options). */
async function choose(page: Page, name: string, label: string) {
  await openSelect(page, name);
  await openOptions(page).filter({ hasText: label }).first().click();
}

/** Index of `id` (field `key`) in the rows of a list answer, -1 when absent. */
async function indexIn(r: Response, key: string, id: string): Promise<number> {
  const body = (await r.json()) as { data: Record<string, unknown>[] };
  return body.data.findIndex((x) => x[key] === id);
}

test.describe('@F142 Vi phạm thi đấu trên portal (quickstart #26)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.skip(!REVIEW_ID || !TENANT, 'EW_E2E_F142_REVIEW_ID / EW_E2E_F142_TENANT not set (review made by the F142 T047 live run)');
  test.describe.configure({ mode: 'serial' });

  let voidId = '';

  test('sa.admin: queue, filters, tenant filter, review drawer, void proposal; no approve on own proposal', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    const s: Session = await openSession(browser, 'sa.admin');
    const { page } = s;
    try {
      const listed = page.waitForResponse(isList(REVIEWS), { timeout: 30_000 });
      await spaGoto(page, URL_PATH);
      await expect(page.getByRole('heading', { level: 1, name: TITLE })).toBeVisible({ timeout: 30_000 });
      expect((await listed).status()).toBe(200);
      await expect(page.getByTestId('integrity-reviews')).toBeVisible();
      await expectNoAxe(page, '[data-testid="integrity-page"]');

      // filters: mode, then the topbar tenant filter (searchable, every tenant page loaded — pagination rule)
      const byMode = page.waitForResponse((r) => isList(REVIEWS)(r) && r.url().includes('mode=battle_1v1'));
      await choose(page, 'Chế độ', 'Đấu 1-1');
      expect((await byMode).status()).toBe(200);
      if (PENDING) {
        const byStatus = page.waitForResponse((r) => isList(REVIEWS)(r) && r.url().includes('status=void_requested'));
        await choose(page, 'Trạng thái', 'Đã đề xuất vô hiệu');
        expect((await byStatus).status()).toBe(200);
      }
      const byTenant = page.waitForResponse((r) => isList(REVIEWS)(r) && r.url().includes('tenant_ids='));
      await pickTenantFilter(page, new RegExp(TENANT, 'i'));
      const scoped = await byTenant;
      expect(scoped.status()).toBe(200);
      const at = await indexIn(scoped, 'review_id', REVIEW_ID);
      expect(at, `review ${REVIEW_ID} in the open queue of ${TENANT}`).toBeGreaterThanOrEqual(0);
      // "Tải thêm" is shown only when the server says has_more (cursor pages)
      const more = page.getByRole('button', { name: 'Tải thêm' });
      if (await more.isVisible()) {
        const next = page.waitForResponse((r) => isList(REVIEWS)(r) && r.url().includes('cursor='));
        await more.click();
        expect((await next).status()).toBe(200);
      }
      await shot(page, 'queue');

      // review drawer: server timeline + signal summaries, nickname only
      const rows = page.getByTestId('integrity-reviews').locator('tbody tr.ant-table-row');
      await rows.nth(at).getByRole('button', { name: 'Mở', exact: true }).click();
      const drawer = page.getByTestId('integrity-review-drawer');
      await expect(drawer.getByText('Chi tiết mục xem xét')).toBeVisible();
      await expect(drawer.getByText('Dòng thời gian trận')).toBeVisible({
        timeout: 15_000,
      });
      await expect(drawer).not.toContainText('Bot F142'); // display name of the synthetic bots never reaches the portal (R16)
      await settledDrawer(page);
      await expectNoAxe(page, '.ant-drawer-content');

      if (PENDING) {
        // the review carries a pending proposal: no second proposal form on it
        await expect(drawer.getByRole('button', { name: 'Đề xuất vô hiệu' })).toHaveCount(0);
      } else {
        // proposal form: counter 10–1000, Gửi disabled below 10, one Idempotency-Key per click
        await drawer.getByRole('button', { name: 'Đề xuất vô hiệu' }).click();
        const dialog = page.getByRole('dialog', {
          name: 'Đề xuất vô hiệu trận',
        });
        await expect(dialog.getByText('0/1000 ký tự (tối thiểu 10)')).toBeVisible();
        const send = dialog.getByRole('button', { name: 'Gửi' });
        await expect(send).toBeDisabled();
        await dialog.getByLabel('Mô tả bằng chứng').fill('ngắn');
        await expect(send).toBeDisabled();
        const noteText = 'E2E F142 T043: đề xuất vô hiệu trận tổng hợp của bot lb.f142 (R17)';
        await dialog.getByLabel('Mô tả bằng chứng').fill(noteText);
        await expect(dialog.getByText(`${noteText.length}/1000 ký tự (tối thiểu 10)`)).toBeVisible();
        await expect(send).toBeEnabled();
        // antd buttons animate their colours (motion duration 0.2 s) when they turn from disabled to enabled: axe reads the
        // final colours only after that transition, not a grey-to-primary mid-frame
        await page.waitForTimeout(500);
        await expectNoAxe(page, '.ant-modal-content');
        const created = page.waitForResponse((r) => r.request().method() === 'POST' && VOIDS.test(new URL(r.url()).pathname));
        await send.click();
        const res = await created;
        expect(res.status()).toBe(202);
        expect(res.request().headers()['idempotency-key']).toMatch(/^[0-9a-f-]{36}$/);
        expect(res.request().headers()['x-tenant-id']).toMatch(/^[0-9a-f-]{36}$/);
        voidId = ((await res.json()) as { void_id: string }).void_id;
      }
      if (await drawer.isVisible()) await drawer.getByRole('button', { name: /close|Đóng/i }).first().click();

      // tab "Đề xuất vô hiệu": own proposal → info notice, no approve/reject button (four-eyes on the UI)
      const voids = page.waitForResponse(isList(VOIDS));
      await page.getByRole('tab', { name: 'Đề xuất vô hiệu' }).click();
      const vlist = await voids;
      if (!voidId) {
        const body = (await vlist.json()) as { data: { void_id: string; review_id?: string | null }[] };
        voidId = body.data.find((x) => x.review_id === REVIEW_ID)?.void_id ?? '';
      }
      const vat = await indexIn(vlist, 'void_id', voidId);
      expect(vat, `pending proposal of review ${REVIEW_ID}`).toBeGreaterThanOrEqual(0);
      await page.getByTestId('integrity-voids').locator('tbody tr.ant-table-row').nth(vat).getByRole('button', { name: 'Mở', exact: true }).click();
      const vd = page.getByTestId('integrity-void-drawer');
      await expect(vd.getByTestId('integrity-own-request')).toBeVisible({
        timeout: 15_000,
      });
      await expect(vd.getByRole('button', { name: 'Duyệt vô hiệu' })).toHaveCount(0);
      await expect(vd.getByRole('button', { name: 'Từ chối' })).toHaveCount(0);
      await settledDrawer(page);
      await expectNoAxe(page, '.ant-drawer-content');
    } finally {
      await s.close();
    }
  });

  test('sa.admin2: approves on the UI and sees the effect states', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    test.skip(!voidId, 'no proposal from the previous test');
    const s: Session = await openSession(browser, 'sa.admin2');
    const { page } = s;
    try {
      const voids = page.waitForResponse(isList(VOIDS), { timeout: 30_000 });
      await spaGoto(page, URL_PATH);
      await expect(page.getByRole('heading', { level: 1, name: TITLE })).toBeVisible({ timeout: 30_000 });
      await page.getByRole('tab', { name: 'Đề xuất vô hiệu' }).click();
      const vat = await indexIn(await voids, 'void_id', voidId);
      expect(vat, `void ${voidId} pending`).toBeGreaterThanOrEqual(0);
      await page.getByTestId('integrity-voids').locator('tbody tr.ant-table-row').nth(vat).getByRole('button', { name: 'Mở', exact: true }).click();
      const vd = page.getByTestId('integrity-void-drawer');
      await expect(vd.getByText('Chưa có hệ quả (chưa duyệt).')).toBeVisible({
        timeout: 15_000,
      });
      await vd.getByRole('button', { name: 'Duyệt vô hiệu' }).click();
      const approved = page.waitForResponse(
        (r) => r.request().method() === 'POST' && new URL(r.url()).pathname.endsWith(`/game-admin/match-voids/${voidId}:approve`),
      );
      await page.locator('.ant-modal-confirm').getByRole('button', { name: 'Duyệt vô hiệu' }).click();
      const res = await approved;
      expect(res.status()).toBe(200);
      expect(((await res.json()) as { status: string }).status).toBe('approved');
      // effects: compensation entries, event, rating recompute rows (reloaded until the asynchronous parts are done)
      await expect(vd.getByTestId('integrity-void-effects')).toBeVisible({
        timeout: 30_000,
      });
      await expect(vd.getByText('Đã phát sự kiện: Có')).toBeVisible();
      await expect(async () => {
        await page.getByRole('tab', { name: 'Mục xem xét' }).click();
        await page.getByRole('tab', { name: 'Đề xuất vô hiệu' }).click();
        await expect(vd.getByText('Xong').first()).toBeVisible({
          timeout: 2_000,
        });
      })
        .toPass({ timeout: 90_000 })
        .catch(() => undefined);
      await expect(vd.getByTestId('integrity-void-effects')).toBeVisible();
      await settledDrawer(page);
      await expectNoAxe(page, '.ant-drawer-content');
      await shot(page, 'void-effects');
    } finally {
      await s.close();
    }
  });

  test('ad.truong.a: 403 page, no game-ops chunk, no /game-admin call', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    let net: NetworkLog | undefined;
    const s: Session = await openSession(browser, 'ad.truong.a', (c) => {
      net = recordNetwork(c);
    });
    const { page } = s;
    try {
      await expect(page.getByRole('link', { name: TITLE })).toHaveCount(0);
      await spaGoto(page, URL_PATH);
      await expect(page.locator('.ant-result-403')).toBeVisible({
        timeout: 30_000,
      });
      await expect(page.getByText(FORBIDDEN)).toBeVisible();
      await page.waitForLoadState('networkidle', { timeout: 15_000 }).catch(() => undefined);
      const chunk = (net?.all() ?? []).filter((r) => GAME_OPS_CHUNK.test(r.path));
      expect(
        chunk.map((r) => r.path),
        'game-ops chunk requested',
      ).toEqual([]);
      const calls = (net?.api() ?? []).filter((r) => apiPath(r).startsWith('/game-admin/'));
      expect(
        calls.map((r) => `${r.method} ${apiPath(r)}`),
        'game-admin API called',
      ).toEqual([]);
    } finally {
      await s.close();
    }
  });
});

// Read-only (no write, repeatable): the queue and the void list name the tenant (listTenants, never an id chip) and the
// rating recomputes of an approved void name each player by the in-game nickname of the server (never a raw id or a
// real name, R16). Runs only with EW_E2E_F142_APPROVED_VOID_ID (an approved void of tenant EW_E2E_F142_TENANT).
test.describe('@F142 Vi phạm thi đấu — tên tenant và nickname (chỉ đọc)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.skip(!APPROVED_VOID_ID || !TENANT, 'EW_E2E_F142_APPROVED_VOID_ID / EW_E2E_F142_TENANT not set');

  test('sa.admin: Tenant column shows the tenant name; recompute rows show nicknames', async ({ browser }) => {
    test.setTimeout(4 * 60_000);
    const s: Session = await openSession(browser, 'sa.admin');
    const { page } = s;
    const rawId = /^(…)?[0-9a-f]{8}$/;
    try {
      await spaGoto(page, URL_PATH);
      await expect(page.getByRole('heading', { level: 1, name: TITLE })).toBeVisible({ timeout: 30_000 });
      const byStatus = page.waitForResponse((r) => isList(REVIEWS)(r) && r.url().includes('status=voided'));
      await choose(page, 'Trạng thái', 'Đã vô hiệu');
      expect((await byStatus).status()).toBe(200);
      const byTenant = page.waitForResponse((r) => isList(REVIEWS)(r) && r.url().includes('tenant_ids='));
      await pickTenantFilter(page, new RegExp(TENANT, 'i'));
      expect((await byTenant).status()).toBe(200);
      const reviews = page.getByTestId('integrity-reviews');
      const reviewRows = reviews.locator('tbody tr.ant-table-row');
      await expect(reviewRows.first()).toBeVisible({ timeout: 30_000 });
      await expect(reviewRows.first()).toContainText(new RegExp(TENANT, 'i'), { timeout: 30_000 });
      await expect(reviews.locator('code')).toHaveCount(0);
      // close the topbar tenant filter (a multi-select stays open after the pick) before the screenshot
      await page.keyboard.press('Escape');
      await expect(page.locator('.ant-select-dropdown:not(.ant-select-dropdown-hidden)')).toHaveCount(0);
      await shot(page, 'queue-names');

      const voids = page.waitForResponse((r) => isList(VOIDS)(r) && r.url().includes('status=approved'));
      await page.getByRole('tab', { name: 'Đề xuất vô hiệu' }).click();
      const status = page.getByRole('combobox', { name: 'Trạng thái', exact: true });
      await status.last().click({ force: true });
      await openOptions(page).filter({ hasText: 'Đã duyệt' }).first().click();
      const vlist = await voids;
      // the id names the void or its match (both are printed by the live run)
      const listed = ((await vlist.json()) as { data: { void_id: string; match_id: string }[] }).data;
      const vat = listed.findIndex((x) => x.void_id === APPROVED_VOID_ID || x.match_id === APPROVED_VOID_ID);
      expect(vat, `approved void ${APPROVED_VOID_ID} in ${listed.map((x) => `${x.void_id}/${x.match_id}`).join(', ')}`).toBeGreaterThanOrEqual(0);
      const vtable = page.getByTestId('integrity-voids');
      await expect(vtable.locator('tbody tr.ant-table-row').nth(vat)).toContainText(new RegExp(TENANT, 'i'));
      await expect(vtable.locator('code')).toHaveCount(0);
      await vtable.locator('tbody tr.ant-table-row').nth(vat).getByRole('button', { name: 'Mở', exact: true }).click();
      const effects = page.getByTestId('integrity-void-drawer').getByTestId('integrity-void-effects');
      await expect(effects).toBeVisible({ timeout: 30_000 });
      const players = await effects.locator('tbody tr.ant-table-row td:first-child').allTextContents();
      expect(players.length, 'recompute rows').toBeGreaterThan(0);
      expect(players.filter((p) => rawId.test(p.trim())), `raw ids among ${players.join(', ')}`).toEqual([]);
      await expect(effects).not.toContainText('Bot F142'); // display name of the synthetic bots never reaches the portal (R16)
      await settledDrawer(page);
      await expectNoAxe(page, '.ant-drawer-content');
      await shot(page, 'void-names');
    } finally {
      await s.close();
    }
  });
});
