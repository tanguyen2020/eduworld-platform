// F050-AC-02 (ADR-0027 §3/§7): a portal workspace never imports another workspace's code (one lazy chunk each).
import { RuleTester } from 'eslint';
import tseslint from 'typescript-eslint';
import { describe, it, expect } from 'vitest';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import rule, { isShared, workspaceOf } from './no-cross-workspace-import.js';

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const WS = path.join(ROOT, 'apps/portal/src/workspaces');
const REPORTS = path.join(WS, 'platform-admin/reports/PlatformReportsPage.tsx');
const SHELL = path.join(ROOT, 'apps/portal/src/app/router.tsx');
const SHARED = path.join(ROOT, 'apps/portal/src/shared/authz/groupPermissions.test.ts');
const tester = new RuleTester({ languageOptions: { parser: tseslint.parser } });

tester.run('ew/no-cross-workspace-import', rule, {
  valid: [
    { code: 'import { PageTitle } from "../ui";', filename: REPORTS },
    { code: 'import { useTenantDirectory } from "../api/tenants";', filename: REPORTS },
    { code: 'import { useWidgetError } from "../../../shared/dashboard/errors";', filename: REPORTS },
    { code: 'import { ExportButton } from "@eduworld/ops-ui/dashboard";', filename: REPORTS },
    { code: 'import { registerPlatformI18n } from "../../i18n/platform";', filename: path.join(WS, 'platform-admin/index.tsx') },
    // the shell loads each workspace lazily: outside apps/portal/src/workspaces the rule does not apply
    { code: 'const m = import("../workspaces/school-lms");', filename: SHELL },
    // the shared layer may import other shared code and packages
    { code: 'import { ApiError } from "../api/middleware/problem";', filename: SHARED },
    { code: 'import { filterPermissions } from "./groupPermissions";', filename: SHARED },
    { code: 'import { SearchSelect } from "@eduworld/ops-ui";', filename: SHARED },
  ],
  invalid: [
    { code: 'import { useWidgetError } from "../../school-lms/dashboard/DashboardUi";', filename: REPORTS, errors: [{ messageId: 'crossWorkspace', data: { from: 'platform-admin', to: 'school-lms', source: '../../school-lms/dashboard/DashboardUi' } }] },
    { code: 'import type { Subject } from "../../school-lms/dashboard/api/dashboardApi";', filename: REPORTS, errors: [{ messageId: 'crossWorkspace' }] },
    { code: 'export { x } from "../../game-ops/shared/errors";', filename: path.join(WS, 'live-ops/shared/ui.tsx'), errors: [{ messageId: 'crossWorkspace' }] },
    { code: 'export * from "../../../content-studio/regrade/RegradeDialog";', filename: path.join(WS, 'school-lms/lms/exams/x.ts'), errors: [{ messageId: 'crossWorkspace' }] },
    { code: 'const m = import("../../school-lms");', filename: REPORTS, errors: [{ messageId: 'crossWorkspace' }] },
    { code: 'vi.mock("../../platform-admin/i18n");', filename: path.join(WS, 'game-ops/chat-assets/x.test.tsx'), errors: [{ messageId: 'crossWorkspace' }] },
    // shared/ never depends on a workspace, tests included (the old groupPermissions.test.ts imported platform-admin)
    {
      code: 'import { grantableRoles } from "../../workspaces/platform-admin/user-roles/grantableRoles";',
      filename: SHARED,
      errors: [{ messageId: 'sharedImportsWorkspace', data: { to: 'platform-admin', source: '../../workspaces/platform-admin/user-roles/grantableRoles' } }],
    },
    { code: 'export { x } from "../../workspaces/school-lms/common/api";', filename: path.join(ROOT, 'apps/portal/src/shared/api/x.ts'), errors: [{ messageId: 'sharedImportsWorkspace' }] },
    { code: 'vi.mock("../../workspaces/game-ops/api/gameConfigs");', filename: path.join(ROOT, 'apps/portal/src/shared/regrade/x.test.tsx'), errors: [{ messageId: 'sharedImportsWorkspace' }] },
  ],
});

describe('workspaceOf', () => {
  it('names the workspace folder of a path (POSIX and Windows separators), null outside the workspaces', () => {
    expect(workspaceOf('/r/src/cms/frontend/apps/portal/src/workspaces/school-lms/index.tsx')).toBe('school-lms');
    expect(workspaceOf('D:\\r\\src\\cms\\frontend\\apps\\portal\\src\\workspaces\\game-ops\\shared\\errors.tsx')).toBe('game-ops');
    expect(workspaceOf('/r/src/cms/frontend/apps/portal/src/workspaces/school-lms')).toBe('school-lms');
    expect(workspaceOf('/r/src/cms/frontend/apps/portal/src/shared/dashboard/errors.tsx')).toBeNull();
  });
  it('isShared: true inside apps/portal/src/shared/ (POSIX and Windows separators) only', () => {
    expect(isShared('/r/src/cms/frontend/apps/portal/src/shared/dashboard/errors.tsx')).toBe(true);
    expect(isShared('D:\\r\\src\\cms\\frontend\\apps\\portal\\src\\shared\\authz\\groupPermissions.ts')).toBe(true);
    expect(isShared('/r/src/cms/frontend/apps/portal/src/workspaces/school-lms/shared/x.ts')).toBe(false);
    expect(isShared('/r/src/cms/frontend/apps/portal/src/app/router.tsx')).toBe(false);
  });
});
