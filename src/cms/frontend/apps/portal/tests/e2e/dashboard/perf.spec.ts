// @F056 T047 — TC-DASH-010: load time of the School Learning Dashboard overview on 2 years of data. PENDING: it needs a
// stack whose learning database holds the 2-year dataset (50,000 students × 730 days) and a staff account of one of its
// schools. The local compose stack has no such data and must not receive it (LOCAL_DEVELOPMENT §5.2, F056 spec Q T047:
// "datagen perf/staging"); the synthetic generator of F043 T029 (src/backend/modules/learning/tests/perf/analytics) only
// fills a throwaway PostgreSQL without Keycloak/core-api, so the API side of the target is measured there and this page
// test runs on staging/perf. Skipped unless EW_E2E_PORTAL_URL, EW_E2E_PASSWORD and EW_E2E_PERF_USER (school staff of a
// school of that dataset) are set; EW_E2E_PERF_RUNS (default 20) opens.
//
// Measured per open: navigation to /school-lms/school-dashboard until every skeleton/spinner is gone (whole page) and the
// duration of its getSchoolDashboard response. Targets: page p95 < 1.5 s (`school_dashboard_refresh` of CONFIG_DEFAULTS:
// "trang chủ p95 < 1,5 s") and API p95 ≤ 2 s (`dashboard_query_p95_target`, NFR-PERF-017). Read only; no secret or student
// name is written (AGENTS R4, R14).
import { expect, test, type Page, type Response } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { spaGoto } from '../support/nav';
import { openSession, type Session } from '../support/session';

const PERF_USER = process.env.EW_E2E_PERF_USER ?? '';
const RUNS = Number(process.env.EW_E2E_PERF_RUNS ?? '20') || 20;
const PAGE_P95_MS = 1500;
const API_P95_MS = 2000;

const SCHOOL_DASHBOARD = (r: Response) => /\/api\/v1\/lms\/dashboards\/school(\?|$)/.test(r.url()) && r.request().method() === 'GET';

function p95(xs: number[]): number {
  const s = [...xs].sort((a, b) => a - b);
  const v = s[Math.max(0, Math.ceil(0.95 * s.length) - 1)];
  if (v === undefined) throw new Error('p95 of an empty sample'); // never 0: an empty sample must not pass the target
  return v;
}

async function settle(page: Page): Promise<void> {
  await page.waitForFunction(() => !document.querySelector('.ant-skeleton-active, .ant-spin-spinning'), undefined, { timeout: 30_000 });
}

test.describe('@F056 Dashboard — overview load time on 2 years of data (TC-DASH-010)', () => {
  test.skip(!e2eReady || !PERF_USER, 'needs a stack holding the 2-year dataset and EW_E2E_PERF_USER (staging/perf, F056 T047 pending)');

  let s: Session;
  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, PERF_USER);
  });
  test.afterAll(async () => s?.close());

  test(`overview opened ${RUNS} times: page p95 < ${PAGE_P95_MS} ms, API p95 ≤ ${API_P95_MS} ms`, async () => {
    test.setTimeout(RUNS * 60_000);
    const { page } = s;
    const pageMs: number[] = [];
    const apiMs: number[] = [];
    for (let i = 0; i < RUNS; i++) {
      await spaGoto(page, '/'); // leave the overview so that the next open mounts it again
      const res = page.waitForResponse(SCHOOL_DASHBOARD, { timeout: 30_000 });
      const start = Date.now();
      await spaGoto(page, '/school-lms/school-dashboard');
      const r = await res;
      expect(r.status(), 'getSchoolDashboard answers 200').toBe(200);
      await settle(page);
      pageMs.push(Date.now() - start);
      const timing = r.request().timing();
      apiMs.push(timing.responseEnd > 0 ? timing.responseEnd - timing.requestStart : Date.now() - start);
    }
    test.info().annotations.push({ type: 'page p95 ms', description: String(p95(pageMs)) }, { type: 'api p95 ms', description: String(p95(apiMs)) });
    expect(p95(pageMs), `page load p95 (ms) of ${pageMs.join(', ')}`).toBeLessThan(PAGE_P95_MS);
    expect(p95(apiMs), `getSchoolDashboard p95 (ms) of ${apiMs.join(', ')}`).toBeLessThanOrEqual(API_P95_MS);
  });
});
