// @F053 T060 — axe (WCAG 2.0/2.1 A + AA, serious/critical fail — support/a11y.ts) on the full Question Editor and the
// curriculum tree of the REAL stack (OQ F051-9, TC-UI-006), light and dark, as `cm.noidung`: a new question (with its
// blocker list), the "Như học sinh thấy" tab, the formula dialog, and "Chương trình học" with the tree. Nothing is
// saved. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test } from '@playwright/test';
import { axeViolations, describeFindings } from '../support/a11y';
import { applyAppearance } from '../support/appearance';
import { e2eReady } from '../support/auth';
import { spaGoto } from '../support/nav';
import { F053, openNewQuestion, textIn } from '../support/questionEditor';
import { openSession, type Session } from '../support/session';

test.describe('@F053 accessibility of the question editor and the curriculum tree (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let s: Session;
  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, F053.accounts.author);
    await s.page.setViewportSize({ width: 1440, height: 900 });
  });
  test.afterAll(async () => {
    if (s) await applyAppearance(s.page, 'light').catch(() => undefined);
    await s?.close();
  });

  for (const theme of ['light', 'dark'] as const) {
    test(`question editor ${theme}: editor, student view, formula dialog — 0 serious/critical`, async () => {
      test.setTimeout(3 * 60_000);
      const { page } = s;
      await openNewQuestion(page);
      await applyAppearance(page, theme);
      await textIn(page, 'Đề bài').fill(`${F053.namePrefix} kiểm tra trợ năng`);
      const editor = await axeViolations(page);
      expect(editor, `editor: ${describeFindings(editor)}`).toEqual([]);

      await page.getByRole('tab', { name: 'Như học sinh thấy' }).click();
      await expect(page.getByRole('tabpanel', { name: 'Như học sinh thấy' })).toBeVisible();
      const preview = await axeViolations(page);
      expect(preview, `student view: ${describeFindings(preview)}`).toEqual([]);
      await page.getByRole('tab', { name: 'Thông tin câu hỏi' }).click();

      await page.getByRole('group', { name: 'Đề bài', exact: true }).getByRole('button', { name: '∑ Công thức' }).first().click();
      const dialog = page.getByRole('dialog', { name: 'Chèn công thức' });
      await expect(dialog).toBeVisible();
      await dialog.getByRole('textbox', { name: 'Mã LaTeX của Công thức' }).fill(F053.formulas.math[0]!.latex);
      await expect(dialog.getByLabel('Xem trước công thức').locator('[role="img"]').first()).toBeVisible({ timeout: 30_000 });
      // the zoom-in of the modal has ended (a fading button would be measured at partial opacity)
      await expect(page.locator('.ant-modal.ant-zoom-appear, .ant-modal.ant-zoom-enter')).toHaveCount(0);
      // "Chèn" turns from disabled to primary once the preview renders (a short colour transition): poll until settled
      let inDialog: Awaited<ReturnType<typeof axeViolations>> = [];
      await expect
        .poll(async () => (inDialog = await axeViolations(page, '.ant-modal-wrap:not([style*="display: none"])')).length, { timeout: 10_000 })
        .toBe(0)
        .catch(() => undefined);
      expect(inDialog, `formula dialog: ${describeFindings(inDialog)}`).toEqual([]);
      await dialog.getByRole('button', { name: 'Hủy' }).click();
      await expect(dialog).toBeHidden();
    });

    test(`curriculum tree ${theme}: 0 serious/critical`, async () => {
      test.setTimeout(3 * 60_000);
      const { page } = s;
      await spaGoto(page, '/content-studio/curriculum');
      await applyAppearance(page, theme);
      await expect(page.getByRole('tree', { name: 'Cây chương trình' })).toBeVisible({ timeout: 60_000 });
      await page.getByRole('tree', { name: 'Cây chương trình' }).getByRole('treeitem', { name: /— / }).first().click();
      // the LO form of a published version is read only: the values of its DISABLED selects are inactive controls
      // (exempt from WCAG 1.4.3), which axe cannot tie to the disabled input — see support/a11y.ts
      await expect(page.locator('.ant-select-disabled').first()).toBeVisible({ timeout: 30_000 });
      const found = await axeViolations(page, 'body', ['.ant-select-disabled .ant-select-selection-item']);
      expect(found, describeFindings(found)).toEqual([]);
    });
  }
});
