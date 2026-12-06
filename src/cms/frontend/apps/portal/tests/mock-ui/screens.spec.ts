// @shots — full-page PNG of the key portal screens per demo role on the MOCK backend (AGENTS R17, F143 T002), for the
// before/after review of the portal UX pass. Needs EW_MOCK_UI_URL and EW_MOCK_UI_SHOT_DIR (a folder outside the repo).
// EW_MOCK_UI_SET=f144 (F144 T002/T021): the screens of workspaces A, B, D, E in light/dark at 1280 px and 390 px, plus a
// contact sheet per screen (<name>.sheet.png: the four looks side by side) for the review.
import { test } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';
import { openMockPortal, type MockView } from './support/mockPortal';

const OUT = process.env.EW_MOCK_UI_SHOT_DIR ?? '';

interface Shot {
  name: string;
  path: string;
  view: MockView;
  /** Tenant to pick on /select-tenant (accounts with several tenants). */
  tenant?: string;
}

const SHOTS: Shot[] = [
  { name: 'school-home', path: '/school-lms', view: { as: 'ad.truong.a' } },
  { name: 'school-dashboard', path: '/school-lms/school-dashboard', view: { as: 'ad.truong.a' } },
  { name: 'school-students', path: '/school-lms/students', view: { as: 'ad.truong.a' } },
  { name: 'school-assignments', path: '/school-lms/assignments', view: { as: 'ad.truong.a' } },
  { name: 'school-settings', path: '/school-lms/settings', view: { as: 'ad.truong.a' } },
  { name: 'school-dashboard-dark', path: '/school-lms/school-dashboard', view: { as: 'ad.truong.a', theme: 'dark' } },
  { name: 'school-dashboard-tablet', path: '/school-lms/school-dashboard', view: { as: 'ad.truong.a', width: 1024, height: 768 } },
  { name: 'school-students-tablet', path: '/school-lms/students', view: { as: 'ad.truong.a', width: 820, height: 1180 } },
  { name: 'content-home', path: '/content-studio', view: { as: 'cm.noidung' } },
  { name: 'content-questions', path: '/content-studio/question-bank', view: { as: 'cm.noidung' } },
  { name: 'platform-home', path: '/platform-admin', view: { as: 'sa.admin' } },
  { name: 'gameops-home', path: '/game-ops', view: { as: 'sa.admin' } },
  { name: 'liveops-home', path: '/live-ops', view: { as: 'sa.admin' } },
  { name: 'tenant-select', path: '/', view: { as: 'qlcm.truong.a' } },
];

const SET = process.env.EW_MOCK_UI_SET ?? '';

/** F144: screens of workspaces A, B, D, E (account, path). */
const F144: { name: string; path: string; as: string }[] = [
  ...['dashboard', 'world', 'quests', 'challenges', 'competition', 'chat-assets', 'integrity', 'media', 'translations', 'players', 'review'].map((m) => ({ name: `a-${m}`, path: `/game-ops/${m}`, as: 'sa.admin' })),
  { name: 'a-events-calendar', path: '/game-ops/events/calendar', as: 'sa.admin' },
  { name: 'a-quest-new', path: '/game-ops/quests/quests/new', as: 'sa.admin' },
  { name: 'a-gifs', path: '/game-ops/chat-assets/gifs', as: 'sa.admin' },
  ...['curriculum', 'lessons', 'activities', 'simulations', 'question-bank', 'regrade', 'media', 'reviews'].map((m) => ({ name: `b-${m}`, path: `/content-studio/${m}`, as: 'cm.noidung' })),
  { name: 'b-question-import', path: '/content-studio/question-bank/import', as: 'cm.noidung' },
  ...['tenants', 'access-control', 'tenant-data', 'catalog', 'chat-safety', 'moderation-switches', 'system-settings', 'feature-toggles', 'student-activity', 'reports', 'efficacy-studies', 'learning-experiments', 'integrations', 'trash', 'audit-logs'].map((m) => ({ name: `d-${m}`, path: `/platform-admin/${m}`, as: 'sa.admin' })),
  ...['live-dashboard', 'game-analytics', 'moderation-cases', 'sanctions', 'tenant-terms', 'oncall'].map((m) => ({ name: `e-${m}`, path: `/live-ops/${m}`, as: 'sa.admin' })),
];

const LOOKS: { suffix: string; theme: 'light' | 'dark'; width: number; height: number }[] = [
  { suffix: 'light', theme: 'light', width: 1280, height: 900 },
  { suffix: 'dark', theme: 'dark', width: 1280, height: 900 },
  { suffix: 'phone-light', theme: 'light', width: 390, height: 844 },
  { suffix: 'phone-dark', theme: 'dark', width: 390, height: 844 },
];

test.describe('@shots F144 screens of workspaces A, B, D, E', () => {
  test.skip(!process.env.EW_MOCK_UI_URL || !OUT || SET !== 'f144', 'needs EW_MOCK_UI_URL, EW_MOCK_UI_SHOT_DIR and EW_MOCK_UI_SET=f144');
  for (const s of F144) {
    test(s.name, async ({ browser }) => {
      test.setTimeout(300_000);
      fs.mkdirSync(OUT, { recursive: true });
      const files: string[] = [];
      for (const look of LOOKS) {
        const context = await browser.newContext({ locale: 'vi-VN', timezoneId: 'Asia/Ho_Chi_Minh' });
        const page = await context.newPage();
        await openMockPortal(page, s.path, { as: s.as, theme: look.theme, width: look.width, height: look.height });
        const file = path.join(OUT, `${s.name}--${look.suffix}.png`);
        await page.screenshot({ path: file });
        files.push(file);
        await context.close();
      }
      // contact sheet: the four looks side by side (review aid only)
      const context = await browser.newContext({ viewport: { width: 3460, height: 900 } });
      const page = await context.newPage();
      const imgs = files.map((f) => `<img src="data:image/png;base64,${fs.readFileSync(f).toString('base64')}" style="height:900px;margin-right:10px">`).join('');
      await page.setContent(`<body style="margin:0;display:flex">${imgs}</body>`);
      await page.screenshot({ path: path.join(OUT, `${s.name}.sheet.png`), fullPage: true });
      await context.close();
    });
  }
});

test.describe('@shots mock portal screens', () => {
  test.skip(!process.env.EW_MOCK_UI_URL || !OUT || SET === 'f144', 'needs EW_MOCK_UI_URL and EW_MOCK_UI_SHOT_DIR');
  for (const s of SHOTS) {
    test(s.name, async ({ page }) => {
      await openMockPortal(page, s.path, s.view);
      fs.mkdirSync(OUT, { recursive: true });
      await page.screenshot({ path: path.join(OUT, `${s.name}.png`), fullPage: true });
    });
  }
});
