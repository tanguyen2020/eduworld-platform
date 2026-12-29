// @F057 T046 @visual — axe (TC-UI-006) and visual regression light/dark (TC-UI-004) of the workspace D screens of F057 on the
// REAL stack (OQ F051-9), as `sa.admin`: Tenant (+ create form), Gán cho tenant, Clone, Danh mục (4 tabs), Cấu hình hệ thống,
// Thùng rác. Read only: no form is sent. Data regions are emptied (support/screens.ts); baselines
// __screenshots__/<platform>/f057-*.png. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise (AGENTS R4).
import type { Page } from '@playwright/test';
import { screenSuite, type Screen } from '../support/screens';

const heading = (p: Page) => p.getByRole('heading', { level: 1 });
const tab = (name: string) => async (p: Page) => {
  await p.getByRole('tab', { name, exact: true }).click();
  await p.getByRole('tab', { name, exact: true, selected: true }).waitFor();
};
const table = (p: Page) => p.getByTestId('portal-content').locator('.ant-table-wrapper').first();

const SCREENS: Screen[] = [
  { name: 'f057-tenants', path: '/platform-admin/tenants', ready: table },
  {
    name: 'f057-tenant-form',
    path: '/platform-admin/tenants',
    ready: table,
    open: async (p) => {
      await p.getByRole('button', { name: 'Tạo tenant' }).first().click();
      await p.getByRole('dialog').waitFor();
    },
    close: async (p) => {
      await p.getByRole('dialog').getByRole('button', { name: 'Hủy' }).click();
      await p.getByRole('dialog').waitFor({ state: 'hidden' });
    },
    shot: (p) => p.getByRole('dialog'),
  },
  { name: 'f057-assign', path: '/platform-admin/tenant-data', ready: heading, open: tab('Gán cho tenant') },
  { name: 'f057-clone', path: '/platform-admin/tenant-data', ready: heading, open: tab('Clone giữa tenant') },
  { name: 'f057-countries', path: '/platform-admin/catalog', ready: heading, open: tab('Quốc gia') },
  { name: 'f057-provinces', path: '/platform-admin/catalog', ready: heading, open: tab('Tỉnh/thành') },
  { name: 'f057-schools', path: '/platform-admin/catalog', ready: heading, open: tab('Danh mục trường') },
  { name: 'f057-school-import', path: '/platform-admin/catalog', ready: heading, open: tab('Nhập trường từ CSV') },
  { name: 'f057-system-settings', path: '/platform-admin/system-settings', ready: heading, data: ['[data-testid="portal-content"] .ant-card-body'] },
  { name: 'f057-trash', path: '/platform-admin/trash', ready: table },
];

screenSuite('@F057 @visual workspace D: axe and visual regression (real stack)', SCREENS);
