// MOCK (dev screenshots only, AGENTS R17): boots the REAL portal in a browser against the in-memory MOCK backend of
// mock-backend.ts (+ the school/LMS/dashboard MOCK data), so screens can be reviewed and screenshotted without a stack
// or a Keycloak login (F143 T002). Never imported by application code and not part of the production build (Vite builds
// index.html → src/main.tsx only): the Playwright suite tests/mock-ui swaps the entry script of the dev server page for
// this file. The demo account comes from sessionStorage `ew.mock.as` (set by the suite), default `ad.truong.a`.
// F144: a platform account also gets the MOCK of workspaces A (game-ops-mock), D (platform-backend, and
// platform-access-backend for roles, UserRoles, integrations and SIS), the moderation screens of D/E (chat-safety-mock)
// and a few KPIs for the Live dashboard of E (liveopsOverview below: liveops-mock imports vitest and cannot run here),
// so their screens show tables, filters and empty states instead of errors.
import { Result } from 'antd';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { App } from '../app/App';
import { readPreferences } from '../app/preferences';
import { createPortalRuntime } from '../app/runtime';
import { createI18n } from '../i18n';
import { TEST_CONFIG } from '../shared/api/test-utils';
import { installChatSafetyMock } from './chat-safety-mock';
import { installDashboardMock } from './dashboard-mock';
import { GameOpsMock } from './game-ops-mock';
import { installLmsMock } from './lms-mock';
import { ACCOUNTS, MockPortalBackend } from './mock-backend';
import { withAccessMock } from './platform-access-backend';
import { withFeatureFlagMock, withPlatformMock } from './platform-backend';
import { installSchoolLmsMock } from './school-lms-mock';
import '../app/tailwind.css';

const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } });

/** MOCK: a few platform-wide KPIs of getLiveOpsOverview (codes of DESIGN_SYSTEM §4.3, values made up). */
const liveopsOverview = () => ({
  as_of: new Date().toISOString(),
  kpis: [
    { code: 'ccu', value: 1234, unit: 'count', status: 'normal' },
    { code: 'reports_pending', value: 12, unit: 'count', status: 'warning' },
    { code: 'http_5xx_rate', value: 0.004, unit: 'ratio', status: 'normal' },
  ],
});

/** MOCK: unknown GET lists answer an empty page (an empty state), unknown writes keep the 404 of the MOCK. */
const emptyPage = () =>
  new Response(JSON.stringify({ items: [], data: [], page: { has_more: false, next_cursor: null, limit: 20 } }), { status: 200, headers: { 'Content-Type': 'application/json' } });

async function start() {
  const root = createRoot(document.getElementById('root')!);
  const preferences = readPreferences();
  const i18n = await createI18n(preferences.locale);
  document.documentElement.lang = preferences.locale;
  document.title = i18n.t('app.title');
  const as = window.sessionStorage.getItem('ew.mock.as') ?? 'ad.truong.a';
  if (!ACCOUNTS[as]) {
    root.render(<Result status="error" title={`MOCK: unknown account ${as}`} />);
    return;
  }
  const backend = new MockPortalBackend().withSession(as);
  installSchoolLmsMock(backend);
  installLmsMock(backend);
  installDashboardMock(backend);
  if (ACCOUNTS[as]!.platform) {
    withFeatureFlagMock(backend, withPlatformMock(backend));
    withAccessMock(backend); // roles, UserRoles, integrations, SIS connections (F059)
    installChatSafetyMock(backend);
    backend.overrides.push((rec) => (rec.method === 'GET' && rec.path === '/admin/liveops/overview' ? json(liveopsOverview()) : undefined));
    new GameOpsMock(backend);
  }
  const fallback = async (input: RequestInfo | URL, init?: RequestInit) => {
    const res = await backend.fetch(input, init);
    const method = (input instanceof Request ? input.method : init?.method) ?? 'GET';
    if (res.status === 404 && method === 'GET') return emptyPage();
    return res;
  };
  const runtime = createPortalRuntime(TEST_CONFIG, i18n, { fetch: fallback, readCsrf: () => backend.csrf });
  root.render(
    <StrictMode>
      <App config={TEST_CONFIG} i18n={i18n} preferences={preferences} runtime={runtime} />
    </StrictMode>,
  );
}

void start();
