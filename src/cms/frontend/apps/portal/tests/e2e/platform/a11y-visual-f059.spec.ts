// @F059 T053 @visual — axe (TC-UI-006) and visual regression light/dark (TC-UI-004) of the workspace D screens of F059 on the
// REAL stack (OQ F051-9), as `sa.admin`: Người dùng, Role (+ editor), Danh mục quyền, UserRole (+ grant dialog), Nhật ký (2
// tabs), Hoạt động đăng nhập game, Feature flag, Tích hợp. Read only: no form is sent. Data regions are emptied
// (support/screens.ts); baselines __screenshots__/<platform>/f059-*.png. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped
// otherwise (AGENTS R4).
import type { Page } from '@playwright/test';
import { screenSuite, type Screen } from '../support/screens';

const table = (p: Page) => p.getByTestId('portal-content').locator('.ant-table-wrapper').first();
const dialogOf = (button: string) => ({
  open: async (p: Page) => {
    await p.getByRole('button', { name: button, exact: true }).click();
    await p.getByRole('dialog').waitFor();
  },
  close: async (p: Page) => {
    await p.getByRole('dialog').getByRole('button', { name: 'Hủy' }).click();
    await p.getByRole('dialog').waitFor({ state: 'hidden' });
  },
  shot: (p: Page) => p.getByRole('dialog'),
});
const access = (t: string) => `/platform-admin/access-control?tab=${t}`;

/** The scope is fixed to "Platform" for a platform role: a DISABLED select, exempt from WCAG 1.4.3 (axe cannot tie the value span to the input). */
const DISABLED_SELECT = '.ant-select-disabled .ant-select-selection-item';

const SCREENS: Screen[] = [
  { name: 'f059-users', path: access('users'), ready: table },
  { name: 'f059-roles', path: access('roles'), ready: table },
  { name: 'f059-role-editor', path: access('roles'), ready: table, ...dialogOf('Tạo role'), data: ['.ant-modal .ant-tree'] },
  { name: 'f059-permissions', path: access('permissions'), ready: table, data: ['[data-testid="portal-content"] .ant-collapse'] },
  { name: 'f059-user-roles', path: access('user-roles'), ready: table },
  { name: 'f059-grant-dialog', path: access('user-roles'), ready: table, ...dialogOf('Gán role'), axeExclude: [DISABLED_SELECT] },
  { name: 'f059-audit', path: '/platform-admin/audit-logs?tab=system', ready: table },
  { name: 'f059-audit-permissions', path: '/platform-admin/audit-logs?tab=permissions', ready: table },
  { name: 'f059-login-events', path: '/platform-admin/student-activity', ready: table },
  { name: 'f059-feature-flags', path: '/platform-admin/feature-toggles', ready: table },
  { name: 'f059-integrations', path: '/platform-admin/integrations', ready: (p) => p.getByRole('heading', { level: 1 }), data: ['[data-testid="portal-content"] .ant-card-body'] },
];

screenSuite('@F059 @visual workspace D: axe and visual regression (real stack)', SCREENS);
