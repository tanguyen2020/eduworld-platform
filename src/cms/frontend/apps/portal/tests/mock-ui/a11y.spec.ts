// @a11y F143-AC-22 (T025): axe WCAG 2.0/2.1 A + AA on the SaaS shell — the home of the 5 workspaces, a list screen on
// the page template and the "Tìm nhanh" dialog — light and dark, against the in-browser MOCK backend (AGENTS R17).
// A serious/critical violation fails; findings carry rule ids and CSS targets only (AGENTS R14). Needs EW_MOCK_UI_URL.
// F144-AC-12 (T019): one screen per workspace A, B, D, E on the page template (header, toolbar, empty state) + a menu
// without a screen.
import { expect, test, type Page } from '@playwright/test';
import { axeViolations, describeFindings } from '../e2e/support/a11y';
import { openMockPortal, type MockView } from './support/mockPortal';

interface Screen {
  name: string;
  path: string;
  as: string;
  /** Opens a part of the shell before axe runs. */
  open?: (page: Page) => Promise<void>;
}

const SCREENS: Screen[] = [
  { name: 'school-home', path: '/school-lms', as: 'ad.truong.a' },
  { name: 'school-students', path: '/school-lms/students', as: 'ad.truong.a' },
  { name: 'content-home', path: '/content-studio', as: 'cm.noidung' },
  { name: 'platform-home', path: '/platform-admin', as: 'sa.admin' },
  { name: 'gameops-home', path: '/game-ops', as: 'sa.admin' },
  { name: 'liveops-home', path: '/live-ops', as: 'sa.admin' },
  { name: 'f144-a-quests', path: '/game-ops/quests', as: 'sa.admin' },
  { name: 'f144-a-players', path: '/game-ops/players', as: 'sa.admin' },
  { name: 'f144-b-activities', path: '/content-studio/activities', as: 'cm.noidung' },
  { name: 'f144-b-media', path: '/content-studio/media', as: 'cm.noidung' },
  { name: 'f144-d-audit-logs', path: '/platform-admin/audit-logs', as: 'sa.admin' },
  { name: 'f144-d-trash', path: '/platform-admin/trash', as: 'sa.admin' },
  { name: 'f144-e-sanctions', path: '/live-ops/sanctions', as: 'sa.admin' },
  { name: 'f144-e-cases', path: '/live-ops/moderation-cases', as: 'sa.admin' },
  {
    name: 'quick-search',
    path: '/school-lms',
    as: 'ad.truong.a',
    open: async (page) => {
      await page.keyboard.press('Control+k');
      await expect(page.getByRole('dialog')).toBeVisible();
      await page.keyboard.type('bai tap');
      await page.waitForTimeout(400); // modal motion: axe must read the final colours
    },
  },
];

const LOOKS: NonNullable<MockView['theme']>[] = ['light', 'dark'];

test.describe('@a11y F143 shell — axe (MOCK)', () => {
  test.skip(!process.env.EW_MOCK_UI_URL, 'needs EW_MOCK_UI_URL');
  for (const s of SCREENS) {
    for (const theme of LOOKS) {
      test(`${s.name} ${theme}`, async ({ page }) => {
        await openMockPortal(page, s.path, { as: s.as, theme });
        await expect(page.getByTestId('portal-shell')).toBeVisible({ timeout: 30_000 });
        if (s.open) await s.open(page);
        const found = await axeViolations(page);
        expect(found, describeFindings(found)).toEqual([]);
      });
    }
  }
});
