// @F079 T039 @visual — axe (TC-UI-006) and visual regression light/dark (TC-UI-004) of workspace A on the REAL stack
// (OQ F051-9), as `sa.admin`: a list, the quest builder (new), the editor of a published quest, the Event Builder (new) and the
// event calendar. Read only: nothing is saved (a new config is only stored by "Tạo"). Data regions are emptied
// (support/screens.ts); baselines __screenshots__/<platform>/f079-*.png. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped
// otherwise (AGENTS R4).
import type { Page } from '@playwright/test';
import { screenSuite, type Screen } from '../support/screens';

const list = (p: Page) => p.getByTestId('config-list').locator('.ant-table-wrapper');
/** The editor of a published config is read only: the values of its DISABLED selects are exempt from WCAG 1.4.3 (support/a11y.ts). */
const DISABLED_SELECT = '.ant-select-disabled .ant-select-selection-item';

const SCREENS: Screen[] = [
  { name: 'f079-quest-list', path: '/game-ops/quests/quests', ready: list },
  { name: 'f079-quest-builder', path: '/game-ops/quests/quests/new', ready: (p) => p.getByTestId('create-config') },
  {
    name: 'f079-quest-editor',
    path: '/game-ops/quests/quests',
    ready: list,
    open: async (p) => {
      await p.getByTestId('config-list').locator('tr.ant-table-row').first().click();
      await p.waitForURL((u) => /\/quests\/quests\/[^/]+\/v\/\d+$/.test(u.pathname), { timeout: 30_000 });
      await p.locator('#game-config-title').waitFor({ timeout: 60_000 });
    },
    axeExclude: [DISABLED_SELECT],
    data: ['[data-testid="portal-content"] h1', '[data-testid="portal-content"] .ant-tabs-content-holder', '[data-testid="portal-content"] aside'],
  },
  { name: 'f079-event-builder', path: '/game-ops/events/events/new', ready: (p) => p.getByTestId('portal-content').locator('.ant-steps') },
  { name: 'f079-event-calendar', path: '/game-ops/events/calendar', ready: (p) => p.getByRole('heading', { level: 1 }), data: ['[data-testid="portal-content"] .ant-picker-calendar', '[data-testid="portal-content"] .ant-card-body'] },
];

screenSuite('@F079 @visual workspace A: axe and visual regression (real stack)', SCREENS);
