// @F053 @F058 — SECURITY_ARCHITECTURE §13.3 on the REAL stack served by `vite preview` (CSP without 'unsafe-eval'):
// the content editors still validate in the browser with the precompiled ajv validators (scripts/gen-validators.mjs)
// and nothing evaluates code at runtime, as `qlcm.truong.a` (tenant th-demo-a):
//   1. the question editor (/content-studio/question-bank/new) checks a fresh single-choice draft with the question
//      schema — the blocker list shows the schema error "Trường answer_key.correct_option_id: Trường này bắt buộc."
//      (validateQuestionDraft, F053-AC-14);
//   2. the Activity Builder (/content-studio/activities/new?type=quiz) checks the config of a new quiz with the quiz
//      schema — the blocker list shows "/config/content/question_source/questions: Cần ít nhất 1 mục." (validateConfig,
//      F058-AC-02).
// Every test asserts no Content-Security-Policy violation and no uncaught page error (an EvalError of a runtime schema
// compilation would be both). Nothing is saved (the new editors are left without saving). Needs EW_E2E_PORTAL_URL,
// EW_E2E_PASSWORD; skipped otherwise (OQ F051-9). No secret is written anywhere (AGENTS R4).
import { expect, test, type Page } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { spaGoto } from '../support/nav';
import { enterTenant, openSession, type Session } from '../support/session';

/** CSP violations reported by Chromium on the console (directive only) and uncaught page errors (message only). */
function watchProblems(page: Page): { csp: string[]; errors: string[] } {
  const found = { csp: [] as string[], errors: [] as string[] };
  page.on('console', (m) => {
    const d = /violates the following Content Security Policy directive: "([^"]+)"/.exec(m.text());
    if (d) found.csp.push(d[1]!);
  });
  page.on('pageerror', (e) => found.errors.push(e.message.slice(0, 200)));
  return found;
}

test.describe('@F053 @F058 content editors validate under the portal CSP (no unsafe-eval)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let s: Session;
  let problems: { csp: string[]; errors: string[] };

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, 'qlcm.truong.a');
    problems = watchProblems(s.page);
    const policy = await s.page.evaluate(async () => (await fetch('/', { cache: 'no-store' })).headers.get('content-security-policy'));
    test.info().annotations.push({ type: 'csp', description: policy ?? 'no CSP header (vite dev server)' });
    await enterTenant(s.page, /TH Demo A/);
  });
  test.afterAll(async () => s?.close());

  test('question editor: the schema error of a fresh draft is listed, no CSP violation', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = s;
    await spaGoto(page, '/content-studio/question-bank/new');
    const blockers = page.getByRole('list', { name: 'Chưa thể gửi duyệt hoặc xuất bản, còn thiếu:' });
    await expect(blockers).toBeVisible({ timeout: 60_000 });
    await expect(blockers.getByText('Trường answer_key.correct_option_id: Trường này bắt buộc.')).toBeVisible();
    expect(problems.csp, 'no Content-Security-Policy violation').toEqual([]);
    expect(problems.errors, 'no uncaught page error').toEqual([]);
  });

  test('Activity Builder: the schema error of a new quiz config is listed, no CSP violation', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = s;
    await spaGoto(page, '/content-studio/activities/new?type=quiz');
    const blockers = page.getByRole('list', { name: 'Chưa thể gửi duyệt hoặc xuất bản, còn thiếu:' });
    await expect(blockers).toBeVisible({ timeout: 60_000 });
    await expect(blockers.getByText('/config/content/question_source/questions: Cần ít nhất 1 mục.')).toBeVisible();
    expect(problems.csp, 'no Content-Security-Policy violation').toEqual([]);
    expect(problems.errors, 'no uncaught page error').toEqual([]);
  });
});
