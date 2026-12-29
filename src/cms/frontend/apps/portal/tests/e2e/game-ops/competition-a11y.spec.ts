// @F108 T020 — F108-AC-12 (TC-UI-003, TC-UI-006) of the "Thi đấu" screens on the REAL stack (OQ F051-9), as `sa.admin`:
//   axe (WCAG 2.0/2.1 A + AA, serious/critical fail — support/a11y.ts) on the list and the editor of a published config of
//     every group, light and dark;
//   i18n: in English no raw translation key and no Vietnamese label of the shell of the screen is left;
//   phone: the editor is view only ("cần màn hình lớn hơn"), no write button.
// The hardcoded-style part (TC-UI-003) is `pnpm lint` (ESLint + stylelint). Read only: no draft is created. Needs
// EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise. No secret is written anywhere (AGENTS R4).
import { expect, test, type Page } from '@playwright/test';
import { axeViolations, describeFindings } from '../support/a11y';
import { applyAppearance } from '../support/appearance';
import { e2eReady } from '../support/auth';
import { spaGoto } from '../support/nav';
import { settle } from '../support/screens';
import { openSession, type Session } from '../support/session';

const TYPES = ['matchmaking-configs', 'ranking-rules', 'seasons', 'tournament-templates', 'leaderboard-definitions'];
const DESKTOP = { width: 1440, height: 900 };

async function openList(page: Page, type: string): Promise<void> {
  await spaGoto(page, `/game-ops/competition/${type}`);
  await expect(page.getByTestId('config-list').locator('.ant-table-wrapper')).toBeVisible({ timeout: 60_000 });
  await settle(page);
}
/** The editor of a published config is read only: the values of its DISABLED selects are exempt from WCAG 1.4.3 (support/a11y.ts). */
const DISABLED_SELECT = '.ant-select-disabled .ant-select-selection-item';

test.describe('@F108 Thi đấu: accessibility and i18n (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

  let s: Session;
  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, 'sa.admin');
    await s.page.setViewportSize(DESKTOP);
  });
  test.afterAll(async () => {
    if (!s) return;
    await s.page.setViewportSize(DESKTOP);
    await applyAppearance(s.page, 'light').catch(() => undefined);
    await s.close();
  });

  for (const theme of ['light', 'dark'] as const) {
    for (const type of TYPES) {
      test(`axe ${type} list and editor — ${theme}`, async () => {
        test.setTimeout(2 * 60_000);
        const { page } = s;
        await applyAppearance(page, theme);
        await openList(page, type);
        const list = await axeViolations(page);
        expect.soft(list, `list\n${describeFindings(list)}`).toEqual([]);
        const row = page.getByTestId('config-list').locator('tr.ant-table-row').first();
        if ((await row.count()) === 0) {
          test.info().annotations.push({ type: 'no config', description: `${type}: empty on this stack, editor not checked` });
          return;
        }
        await row.click();
        await page.waitForURL((u) => new RegExp(`/${type}/[^/]+/v/\\d+$`).test(u.pathname), { timeout: 30_000 });
        await expect(page.getByRole('heading', { level: 1 })).toBeVisible({ timeout: 60_000 });
        await settle(page);
        const editor = await axeViolations(page, 'body', [DISABLED_SELECT]);
        expect(editor, `editor\n${describeFindings(editor)}`).toEqual([]);
      });
    }
  }

  test('AC-12: English list without raw keys or Vietnamese labels; phone editor is view only', async () => {
    test.setTimeout(3 * 60_000);
    const { page } = s;
    await applyAppearance(page, 'light');
    await openList(page, 'ranking-rules');
    await page.getByRole('button', { name: /^Ngôn ngữ VI/ }).click();
    try {
      await expect(page.getByRole('navigation', { name: 'Navigation menu' }).first()).toBeVisible({ timeout: 15_000 });
      for (const g of ['Matchmaking', 'Ranking', 'Seasons', 'Templates', 'Leaderboards']) await expect(page.getByTestId('competition-groups').getByText(g, { exact: true })).toBeVisible();
      const main = page.getByRole('main');
      const text = await main.innerText();
      expect(text.match(/\bgameOps\.[\w.]+/g) ?? [], 'raw translation keys').toEqual([]);
      const chrome = await main.locator('h1, h1 ~ *, th, .ant-segmented, .ant-tabs-tab, button').allInnerTexts();
      expect(chrome.filter((x) => /[ăâđêôơưạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹ]/i.test(x)), 'Vietnamese labels in English').toEqual([]);
    } finally {
      await page.getByRole('button', { name: /^Language EN/ }).click();
      await expect(page.getByRole('navigation', { name: NAV_VI }).first()).toBeVisible({ timeout: 15_000 });
    }

    const row = page.getByTestId('config-list').locator('tr.ant-table-row').first();
    await expect(row).toBeVisible();
    await row.click();
    await page.waitForURL((u) => /\/ranking-rules\/[^/]+\/v\/\d+$/.test(u.pathname), { timeout: 30_000 });
    await page.setViewportSize({ width: 390, height: 844 });
    await expect(page.getByText(/màn hình lớn hơn/).first()).toBeVisible({ timeout: 15_000 });
    for (const name of [/^Lưu/, /^Gửi duyệt/, /^Xuất bản/, /^Tạo bản nháp/, /^Rollback|^Quay lại phiên bản/]) await expect(page.getByRole('main').getByRole('button', { name }), String(name)).toHaveCount(0);
    await page.setViewportSize(DESKTOP);
  });
});

const NAV_VI = 'Menu điều hướng';
