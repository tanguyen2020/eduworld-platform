// @F053 T035 — formulas of the question editor on the REAL stack (OQ F051-9), as `cm.noidung` with the sample set
// Toán/Lý/Hóa of fixtures/content/formulas.json (platform content named `e2e-f053-<stamp>`, soft-deleted at the end):
//   AC-16 "∑ Công thức" opens the visual input (MathLive `math-field`, virtual keyboard tabs Toán/Lý/Hóa) with the
//         LaTeX source next to it; "Chèn" puts `\( … \)` (inline) into the field;
//   AC-17 the save sends one `math_assets` entry per formula: monochrome SVG (`currentColor`) + speech text; a
//         forbidden command / a syntax error is refused in the dialog (red, "Chèn" blocked);
//   AC-18 LaTeX the editor refuses, forced into the save request in flight, is refused by the server (422
//         MATH_RENDER_FAILED / VALIDATION_FAILED): the formula is marked red and "Gửi duyệt" stays locked;
//   AC-19 the "Như học sinh thấy" preview renders every formula with MathJax (role img + speech label) in the theme
//         colours; @visual baselines of the sample set, light and dark (f053-formula-set--light/dark); compact density
//         and a 200 % page zoom keep every formula rendered (no zero-size or clipped formula).
// Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Page } from '@playwright/test';
import { applyAppearance } from '../support/appearance';
import { e2eReady } from '../support/auth';
import { directApi, problemCode, type DirectApi } from '../support/directApi';
import {
  CREATE_QUESTION,
  F053,
  UPDATE_DRAFT,
  fillMeta,
  openNewQuestion,
  runName,
  saveNewQuestion,
  softDeleteQuestion,
  statusBar,
  textIn,
  type Formula,
} from '../support/questionEditor';
import { openSession, type Session } from '../support/session';

const ALL: Formula[] = [...F053.formulas.math, ...F053.formulas.physics, ...F053.formulas.chemistry];
const wrap = (f: Formula) => (f.display ? `\\[${f.latex}\\]` : `\\(${f.latex}\\)`);

async function openFormulaDialog(page: Page) {
  await page.getByRole('group', { name: 'Đề bài', exact: true }).getByRole('button', { name: '∑ Công thức' }).first().click();
  const dialog = page.getByRole('dialog', { name: 'Chèn công thức' });
  await expect(dialog).toBeVisible();
  return dialog;
}

test.describe('@F053 formulas: visual input, math_assets, server check, preview (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let s: Session;
  let api: DirectApi;
  let questionId: string | undefined;
  const title = runName('Bộ công thức mẫu');

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, F053.accounts.author);
    api = directApi(s.page);
  });
  test.afterAll(async () => {
    if (questionId && api?.ready()) test.info().annotations.push({ type: 'cleanup', description: `soft-delete ${questionId}: ${await softDeleteQuestion(api, questionId, null)}` });
    if (s) await applyAppearance(s.page, 'light').catch(() => undefined);
    await s?.close();
  });

  test('AC-16/17: visual input with Toán/Lý/Hóa keyboard; forbidden and broken LaTeX refused; "Chèn" inserts \\( \\)', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = s;
    await openNewQuestion(page);
    const dialog = await openFormulaDialog(page);
    const field = dialog.locator('math-field');
    await expect(field, 'MathLive visual input').toBeVisible({ timeout: 30_000 });
    await field.click();
    const layouts = await page.evaluate(() => {
      const kb = (window as unknown as { mathVirtualKeyboard?: { layouts?: unknown } }).mathVirtualKeyboard;
      const list = Array.isArray(kb?.layouts) ? (kb!.layouts as { label?: string }[]) : [];
      return list.map((l) => (typeof l === 'object' && l ? (l.label ?? '') : String(l)));
    });
    expect(layouts, 'virtual keyboard tabs').toEqual(expect.arrayContaining(['Toán', 'Lý', 'Hóa']));
    const source = dialog.getByRole('textbox', { name: 'Mã LaTeX của Công thức' });

    await source.fill(F053.invalid.forbidden.latex);
    await expect(dialog.getByRole('alert')).toContainText('không được phép trong công thức');
    await expect(source).toHaveAttribute('aria-invalid', 'true');
    await source.fill(F053.invalid.syntax.latex);
    await expect(dialog.getByRole('alert')).toBeVisible();
    await expect(dialog.getByLabel('Xem trước công thức')).toHaveCount(0);

    await source.fill(ALL[0]!.latex);
    await expect(dialog.getByRole('alert')).toHaveCount(0);
    await expect(dialog.getByLabel('Xem trước công thức').locator('[role="img"]').first()).toBeVisible({ timeout: 30_000 });
    await dialog.getByRole('button', { name: 'Chèn', exact: true }).click();
    await expect(dialog).toBeHidden();
    await expect(textIn(page, 'Đề bài')).toHaveValue(new RegExp(`\\\\\\(${ALL[0]!.latex.replace(/[\\{}()[\]^$.|?*+]/g, '\\$&')}\\\\\\)`));
  });

  test('AC-17: the save sends math_assets (SVG currentColor + speech) for every formula of the sample set', async () => {
    test.setTimeout(4 * 60_000);
    const { page } = s;
    const stem = `${title}: ${ALL.map(wrap).join(' ; ')}`;
    expect(stem.length).toBeLessThanOrEqual(F053.limits.stem);
    await textIn(page, 'Đề bài').fill(stem);
    for (const [i, f] of ALL.slice(0, 4).entries()) await textIn(page, `Phương án ${i + 1}`).fill(`Phương án ${wrap(f)}`);
    await page.getByRole('radio', { name: 'Đáp án đúng' }).first().check();
    await fillMeta(page, { grade: 4 }); // the metadata createQuestion requires (a topic of the current curriculum)
    const req = page.waitForRequest((r) => CREATE_QUESTION.test(r.url()) && r.method() === 'POST', { timeout: 60_000 });
    const { id } = await saveNewQuestion(page);
    questionId = id;
    const body = JSON.stringify((await req).postDataJSON());
    const assets = ((await req).postDataJSON() as { math_assets?: { latex?: string; svg?: string; speech_text?: string }[] }).math_assets ?? [];
    expect(assets.length, 'one math asset per distinct formula').toBeGreaterThanOrEqual(ALL.length);
    for (const a of assets) {
      expect(a.svg ?? '', 'monochrome SVG').toContain('currentColor');
      expect(a.speech_text ?? '', 'speech text').not.toBe('');
    }
    for (const f of ALL) expect(body, `asset for ${f.id}`).toContain(JSON.stringify(f.latex).slice(1, -1));
  });

  test('AC-18: LaTeX refused by the server (forced into the save) → formula marked red, submit locked', async () => {
    test.setTimeout(4 * 60_000);
    const { page } = s;
    const target = ALL[0]!.latex;
    let forced = false;
    await page.route(UPDATE_DRAFT, async (route) => {
      const raw = route.request().postData() ?? '';
      if (forced || route.request().method() !== 'PATCH') return route.continue();
      forced = true;
      // every occurrence (text and math_assets) of the fraction becomes a forbidden command
      const evil = JSON.stringify(F053.invalid.forbidden.latex).slice(1, -1);
      return route.continue({ postData: raw.split(JSON.stringify(target).slice(1, -1)).join(evil) });
    });
    const refused = page.waitForResponse((r) => UPDATE_DRAFT.test(r.url()) && r.request().method() === 'PATCH', { timeout: 90_000 });
    await textIn(page, 'Đề bài').fill(`${await textIn(page, 'Đề bài').inputValue()} `);
    const res = await refused;
    await page.unroute(UPDATE_DRAFT);
    expect(res.status(), 'server refuses the forbidden command').toBe(422);
    const code = await problemCode(res);
    expect(['MATH_RENDER_FAILED', 'VALIDATION_FAILED']).toContain(code);
    test.info().annotations.push({ type: 'server code', description: code ?? '' });
    if (code === 'MATH_RENDER_FAILED') await expect(page.getByText('Máy chủ từ chối công thức này; hãy sửa trước khi gửi duyệt.').first()).toBeVisible({ timeout: 30_000 });
    else await expect(page.getByText(/Giá trị không hợp lệ\.|Dữ liệu nhập chưa hợp lệ/).first()).toBeVisible({ timeout: 30_000 });
    await expect(statusBar(page).getByRole('button', { name: 'Gửi duyệt', exact: true })).toBeDisabled();
    // the next save (not forced) goes through again
    const ok = page.waitForResponse((r) => UPDATE_DRAFT.test(r.url()) && r.request().method() === 'PATCH' && r.status() < 300, { timeout: 90_000 });
    await textIn(page, 'Đề bài').fill((await textIn(page, 'Đề bài').inputValue()).trimEnd());
    await ok;
  });

  test('AC-19: preview renders every formula with speech; compact and 200 % zoom keep them rendered', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = s;
    await page.getByRole('tab', { name: 'Như học sinh thấy' }).click();
    const preview = page.getByRole('tabpanel', { name: 'Như học sinh thấy' });
    const formulas = preview.locator('[role="img"][aria-label]');
    await expect.poll(() => formulas.count(), { timeout: 60_000 }).toBeGreaterThanOrEqual(ALL.length);
    const labels = await formulas.evaluateAll((els) => els.map((e) => e.getAttribute('aria-label') ?? ''));
    expect(labels.every((l) => l.trim().length > 0), 'speech label on every formula').toBe(true);
    const sizes = async () => formulas.evaluateAll((els) => els.map((e) => e.getBoundingClientRect()).map((r) => ({ w: r.width, h: r.height })));
    await applyAppearance(page, 'compact');
    expect((await sizes()).every((r) => r.w > 0 && r.h > 0), 'compact: every formula rendered').toBe(true);
    await applyAppearance(page, 'light');
    await page.evaluate(() => ((document.documentElement.style as CSSStyleDeclaration & { zoom: string }).zoom = '2'));
    try {
      const zoomed = await sizes();
      expect(zoomed.every((r) => r.w > 0 && r.h > 0), '200 %: every formula rendered').toBe(true);
      const clipped = await formulas.evaluateAll((els) => els.filter((e) => e.scrollWidth > e.clientWidth + 1 && getComputedStyle(e).overflow === 'hidden').length);
      expect(clipped, '200 %: no clipped formula').toBe(0);
    } finally {
      await page.evaluate(() => ((document.documentElement.style as CSSStyleDeclaration & { zoom: string }).zoom = ''));
    }
  });

  for (const theme of ['light', 'dark'] as const) {
    test(`@visual AC-19 sample formula set ${theme}`, async () => {
      const { page } = s;
      await page.setViewportSize({ width: 1440, height: 900 });
      await applyAppearance(page, theme);
      const preview = page.getByRole('tabpanel', { name: 'Như học sinh thấy' });
      await expect(preview.locator('[role="img"][aria-label]').first()).toBeVisible({ timeout: 30_000 });
      // monochrome formulas follow the theme text colour (currentColor), light and dark alike
      const paints = await preview.locator('[role="img"][aria-label]').evaluateAll((els) => els.map((e) => { const p = e.querySelector('path'); return p ? [getComputedStyle(p).fill, getComputedStyle(e).color] : null; }).filter((x): x is string[] => !!x));
      expect(paints.length, 'rendered formula glyphs').toBeGreaterThan(0);
      for (const [fill, color] of paints) expect(fill, 'glyph fill = text colour').toBe(color);
      // the stem paragraph of the preview: the formulas only (the run stamp of the title is masked)
      const stem = preview.locator('p, div').filter({ has: page.locator('[role="img"][aria-label]') }).first();
      await expect(stem).toHaveScreenshot(`f053-formula-set--${theme}.png`, { mask: [stem.getByText(/e2e-f053-[a-z0-9]+/)] });
    });
  }
});
