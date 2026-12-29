// @F081 T014, T029 — "Sự kiện trường" on the REAL stack (OQ F051-9) with an event of this run in TH Demo A
// (support/schoolEvents.ts, cancelled at the end):
//   F081-AC-09 (TC-TEN-003) `qlcm.truong.a` (no lms.school_event.write): no menu, the URL → 403 page and no API call, the server
//     refuses the list; `ad.truong.b` (pgd-demo) opens the event of TH Demo A → "Không tìm thấy" without its name, the same
//     answer as for an unknown id;
//   F081-AC-19 a refused read shows the message of its `code` and the trace_id; on a phone the list, detail and progress are view
//     only and the create/edit form asks for a larger screen; axe without serious findings (TC-UI-006).
// Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { randomUUID } from 'node:crypto';
import { expect, test } from '@playwright/test';
import { axeViolations, describeFindings } from '../support/a11y';
import { e2eReady } from '../support/auth';
import { directApi, problemCode, type DirectApi } from '../support/directApi';
import { expectGated } from '../support/gate';
import { spaGoto } from '../support/nav';
import { waitReady } from '../support/platformAdmin';
import { cancelRunEvent, createRunEvent, type RunEvent } from '../support/schoolEvents';
import { settle } from '../support/screens';
import { openSession, type Session } from '../support/session';

const BASE = '/school-lms/school-events';
const EVENTS = /\/api\/v1\/lms\/school-events(\?|$)/;
const DESKTOP = { width: 1440, height: 900 };

test.describe('@F081 Sự kiện trường (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let owner: Session;
  let api: DirectApi;
  let event: RunEvent | undefined;

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    owner = await openSession(browser, 'ad.truong.a');
    api = directApi(owner.page);
    await spaGoto(owner.page, BASE);
    await waitReady(api);
    event = await createRunEvent(api);
  });
  test.afterAll(async () => {
    try {
      if (event) await cancelRunEvent(api, event.event_id);
    } finally {
      await owner?.close();
    }
  });

  test('AC-09: qlcm.truong.a has no menu, the URL answers 403, the server refuses the list', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    await expectGated(browser, {
      username: 'qlcm.truong.a',
      tenant: /TH Demo A/,
      paths: [BASE, `${BASE}/${event!.event_id}`],
      chunk: /^$/, // workspace C is his own workspace: its chunk may load
      api: /\/lms\/school-events/,
      menu: BASE,
      direct: [{ path: '/lms/school-events', internal: false }],
    });
  });

  test('AC-09: ad.truong.b opens the event of another tenant → "Không tìm thấy", nothing about the event', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    const s = await openSession(browser, 'ad.truong.b');
    try {
      const { page } = s;
      const other = directApi(page);
      await spaGoto(page, BASE);
      await waitReady(other);
      for (const id of [event!.event_id, randomUUID()]) {
        await spaGoto(page, `${BASE}/${id}`);
        await expect(page.getByTestId('school-lms-not-found')).toBeVisible({ timeout: 60_000 });
        await expect(page.getByText(event!.name)).toHaveCount(0);
      }
      const [foreign, unknown] = [await other.call('GET', `/lms/school-events/${event!.event_id}`), await other.call('GET', `/lms/school-events/${randomUUID()}`)];
      expect(foreign.status()).toBe(404);
      expect([foreign.status(), await problemCode(foreign)], 'same answer as for an unknown event').toEqual([unknown.status(), await problemCode(unknown)]);
      const direct = await other.call('GET', `/lms/school-events/${event!.event_id}/progress`);
      expect(direct.status(), 'progress of another tenant').toBe(404);
    } finally {
      await s.close();
    }
  });

  test('AC-19: a refused read shows its message and the trace_id', async () => {
    test.setTimeout(2 * 60_000);
    const { page } = owner;
    // a real Problem of the server: the list is asked for with a page cursor the server cannot read
    await page.route(EVENTS, (r) => {
      const u = new URL(r.request().url());
      u.searchParams.set('cursor', 'e2e-not-a-cursor');
      return r.continue({ url: u.toString() });
    });
    try {
      const refused = page.waitForResponse((r) => EVENTS.test(r.url()) && r.request().method() === 'GET', { timeout: 60_000 });
      await page.goto(BASE);
      const res = await refused;
      expect(res.status()).toBeGreaterThanOrEqual(400);
      const problem = (await res.json()) as { code: string; trace_id: string };
      expect(problem.trace_id, 'trace_id of the Problem').toBeTruthy();
      const alert = page.getByTestId('portal-content').getByRole('alert').filter({ hasText: problem.trace_id });
      await expect(alert).toBeVisible({ timeout: 60_000 });
      await expect(alert).not.toContainText(/error\.|undefined/);
    } finally {
      await page.unroute(EVENTS);
      await page.goto(BASE); // a fresh page: the refused answer is no longer cached
    }
  });

  test('AC-19: axe on list, detail, form; phone: view only', async () => {
    test.setTimeout(4 * 60_000);
    const { page } = owner;
    const detail = `${BASE}/${event!.event_id}`;
    const screens = [
      { path: BASE, ready: () => page.getByText(event!.name).first() },
      { path: detail, ready: () => page.getByTestId('event-progress') },
      { path: `${BASE}/new`, ready: () => page.getByRole('heading', { name: 'Chọn mẫu sự kiện' }) },
      { path: `${detail}/edit`, ready: () => page.getByLabel('Tên sự kiện (tiếng Việt)') },
    ];
    for (const s of screens) {
      await spaGoto(page, s.path);
      await expect(s.ready(), s.path).toBeVisible({ timeout: 60_000 });
      await settle(page);
      const v = await axeViolations(page);
      expect.soft(v, `${s.path}\n${describeFindings(v)}`).toEqual([]);
    }
    await page.setViewportSize({ width: 390, height: 844 });
    try {
      for (const s of screens.slice(0, 2)) {
        await spaGoto(page, s.path);
        await expect(s.ready(), `phone ${s.path}`).toBeVisible({ timeout: 60_000 });
        await settle(page);
        const v = await axeViolations(page);
        expect.soft(v, `phone ${s.path}\n${describeFindings(v)}`).toEqual([]);
      }
      for (const s of screens.slice(2)) {
        await spaGoto(page, s.path);
        await expect(page.getByText('Tác vụ này cần màn hình lớn hơn').first(), `phone ${s.path}`).toBeVisible({ timeout: 30_000 });
        await expect(page.getByTestId('portal-content').locator('form')).toHaveCount(0);
      }
    } finally {
      await page.setViewportSize(DESKTOP);
    }
  });
});
