// @shots — full-page PNG of the key portal screens per demo role on the MOCK backend (AGENTS R17, F143 T002), for the
// before/after review of the portal UX pass. Needs EW_MOCK_UI_URL and EW_MOCK_UI_SHOT_DIR (a folder outside the repo).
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

test.describe('@shots mock portal screens', () => {
  test.skip(!process.env.EW_MOCK_UI_URL || !OUT, 'needs EW_MOCK_UI_URL and EW_MOCK_UI_SHOT_DIR');
  for (const s of SHOTS) {
    test(s.name, async ({ page }) => {
      await openMockPortal(page, s.path, s.view);
      fs.mkdirSync(OUT, { recursive: true });
      await page.screenshot({ path: path.join(OUT, `${s.name}.png`), fullPage: true });
    });
  }
});
