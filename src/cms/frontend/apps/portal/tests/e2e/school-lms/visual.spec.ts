// @F081 T032 @visual — visual regression light/dark (TC-UI-004) and axe (TC-UI-006) of "Sự kiện trường" on the REAL stack
// (OQ F051-9), as `ad.truong.a`: the list and the progress of an event of this run (created before, cancelled after —
// support/schoolEvents.ts). Data regions are emptied (support/screens.ts); baselines __screenshots__/<platform>/f081-*.png.
// Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise (AGENTS R4).
import { test } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi } from '../support/directApi';
import { spaGoto } from '../support/nav';
import { waitReady } from '../support/platformAdmin';
import { cancelRunEvent, createRunEvent, type RunEvent } from '../support/schoolEvents';
import { screenSuite, type Screen } from '../support/screens';
import { openSession } from '../support/session';

const BASE = '/school-lms/school-events';
let event: RunEvent | undefined;

test.beforeAll(async ({ browser }) => {
  if (!e2eReady) return;
  test.setTimeout(3 * 60_000);
  const s = await openSession(browser, 'ad.truong.a');
  try {
    const api = directApi(s.page);
    await spaGoto(s.page, BASE);
    await waitReady(api);
    event = await createRunEvent(api);
  } finally {
    await s.close();
  }
});
test.afterAll(async ({ browser }) => {
  if (!event) return;
  const s = await openSession(browser, 'ad.truong.a');
  try {
    const api = directApi(s.page);
    await spaGoto(s.page, BASE);
    await waitReady(api);
    await cancelRunEvent(api, event.event_id);
  } finally {
    await s.close();
  }
});

const SCREENS: Screen[] = [
  { name: 'f081-event-list', path: BASE, ready: (p) => p.getByText(event!.name).first() },
  {
    name: 'f081-event-progress',
    path: BASE,
    ready: (p) => p.getByText(event!.name).first(),
    open: async (p) => {
      await p.getByRole('link', { name: event!.name }).click();
      await p.getByTestId('event-progress').waitFor({ timeout: 60_000 });
    },
    // the name of the run, its dates and the time of the read; the progress layout itself stays
    data: ['[data-testid="portal-content"] h1', '[data-testid="portal-content"] .ant-descriptions', '[data-testid="event-progress"] .ant-statistic + .ant-flex'],
  },
];

screenSuite('@F081 @visual Sự kiện trường: axe and visual regression (real stack)', SCREENS, 'ad.truong.a');
