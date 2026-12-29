// @F080 T051 @visual — axe (TC-UI-006) and visual regression light/dark (TC-UI-004) of Live dashboard (2 tabs) and Game
// Analytics on the REAL stack (OQ F051-9), as `sa.admin`. Read only: no export. Numbers, times and charts are emptied before the
// shot (support/screens.ts), axe runs on the real ones; baselines __screenshots__/<platform>/f080-*.png. Needs
// EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise (AGENTS R4).
import { screenSuite, type Screen } from '../support/screens';

const LIVE: Screen = {
  name: 'f080-live-dashboard',
  path: '/live-ops/live-dashboard',
  ready: (p) => p.getByTestId('live-as-of'),
  data: ['[data-testid="live-overview"] .ant-card-body', '[data-testid="live-as-of"]'],
};

const SCREENS: Screen[] = [
  // The overview reads its numbers from Prometheus: core-api without EW_PROMETHEUS_URL answers 503 UNAVAILABLE, so this screen
  // runs only when the stack says it has one (EW_E2E_PROMETHEUS=1).
  ...(process.env.EW_E2E_PROMETHEUS === '1' ? [LIVE] : []),
  {
    name: 'f080-event-monitor',
    path: '/live-ops/live-dashboard',
    ready: (p) => p.getByRole('tab', { name: 'Giám sát sự kiện' }),
    open: async (p) => {
      await p.getByRole('tab', { name: 'Giám sát sự kiện' }).click();
      await p.getByRole('tab', { name: 'Giám sát sự kiện', selected: true }).waitFor();
    },
  },
  { name: 'f080-game-analytics', path: '/live-ops/game-analytics', ready: (p) => p.getByTestId('analytics-panels'), data: ['[data-testid="analytics-panels"] .ant-card-body'] },
];

screenSuite('@F080 @visual workspace E: axe and visual regression (real stack)', SCREENS);
