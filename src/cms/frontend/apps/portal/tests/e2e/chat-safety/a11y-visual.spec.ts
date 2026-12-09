// @F122 T047 @visual — TC-UI-006 (axe WCAG 2.0/2.1 A + AA, a serious/critical violation fails) and TC-UI-004 (visual
// regression) of the main F122 portal screens, in light and dark, plus the phone layout of the school notifications
// (F122-AC-20). The screens run against the MOCK backend of the Vitest suites (src/test/mock-backend.ts +
// src/test/chat-safety-mock.ts, AGENTS R17: in-memory fixtures, NOT a backend, no authorization), answered through
// page.route on a same-origin prefix: no Keycloak, no gateway, no sign-in of a real account. The runtime config
// (/config.json) is routed to that prefix too. The mocked clock and the fixed mock data make the screenshots stable;
// only the SLA countdown cells are masked. Baselines: __screenshots__/<platform>/f122-*.png; after a reviewed change:
//   EW_E2E_PORTAL_URL=http://localhost:8063 npx playwright test -c apps/portal/tests/e2e/playwright.config.ts \
//     --grep @F122-mock [--update-snapshots]
// Needs only EW_E2E_PORTAL_URL (a dev or preview portal on any free port — no gateway CORS is involved); skipped otherwise. Optional EW_E2E_SCREENSHOT_DIR (outside the
// repo): a copy of every screenshot for review.
import { expect, test, type Locator, type Page, type Route } from '@playwright/test';
import path from 'node:path';
import { CSRF_COOKIE } from '../../../src/auth/csrf';
import { ACCOUNTS, MockPortalBackend } from '../../../src/test/mock-backend';
import { CS, installChatSafetyMock, SAFETY_ACCOUNTS, chatSafetyState } from '../../../src/test/chat-safety-mock';
import { TEST_CONFIG } from '../../../src/test/test-config';
import { axeViolations, describeFindings } from '../support/a11y';
import { spaGoto } from '../support/nav';

const PORTAL = process.env.EW_E2E_PORTAL_URL ?? '';
const SHOTS = process.env.EW_E2E_SCREENSHOT_DIR ?? '';
/** Same-origin prefixes of the MOCK gateways (the dev server has no route there: only page.route answers). */
const PUB = '/__mock__/public/api/v1';
const INT = '/__mock__/internal/api/v1';
/** Fixed instant of the browser clock and of the MOCK data (SLA, ages, "last 30 days"). */
const NOW = new Date('2026-11-24T03:00:00Z').getTime();
/** Request headers the Fetch API of Node refuses or that only the browser sets. */
const DROP = new Set(['host', 'connection', 'content-length', 'origin', 'referer', 'cookie', 'accept-encoding']);

type Look = 'light' | 'dark';
const LOOKS: readonly Look[] = ['light', 'dark'];

interface Screen {
  name: string;
  account: string;
  url: string;
  /** Visible when the screen finished loading its data. */
  ready: (page: Page) => Locator;
  /** Optional step after load (open a detail, pick a tab). */
  open?: (page: Page) => Promise<void>;
  /** Region axe runs on and the screenshot is taken of (default: the page). */
  region?: (page: Page) => Locator;
  /** Time-dependent cells the screenshot masks. */
  mask?: (page: Page) => Locator[];
  width?: number;
}

const SCREENS: Screen[] = [
  {
    name: 'f122-moderation-cases',
    account: 'sm.antoan',
    url: '/live-ops/moderation-cases',
    ready: (p) => p.getByRole('heading', { level: 1 }),
  },
  {
    name: 'f122-case-detail',
    account: 'sm.antoan',
    url: `/live-ops/moderation-cases/${CS.caseA}`,
    ready: (p) => p.getByTestId(`evidence-${CS.msg1}`),
  },
  {
    name: 'f122-sanctions',
    account: 'sm.antoan',
    url: '/live-ops/sanctions',
    ready: (p) => p.getByRole('heading', { level: 1 }),
  },
  {
    name: 'f122-tenant-terms',
    account: 'sm.antoan',
    url: '/live-ops/tenant-terms',
    ready: (p) => p.getByRole('heading', { level: 1 }),
  },
  {
    name: 'f122-catalogue',
    account: 'sa.admin',
    url: '/platform-admin/chat-safety',
    ready: (p) => p.getByRole('heading', { level: 1 }),
  },
  {
    name: 'f122-moderation-switches',
    account: 'sa.admin',
    url: '/platform-admin/moderation-switches',
    ready: (p) => p.getByRole('heading', { level: 1 }),
  },
  {
    name: 'f122-school-notifications',
    account: 'ad.truong.a',
    url: '/school-lms/safety-notifications',
    ready: (p) => p.getByRole('heading', { level: 1 }),
  },
  {
    name: 'f122-school-notifications-phone',
    account: 'ad.truong.a',
    url: '/school-lms/safety-notifications',
    ready: (p) => p.getByTestId('responsive-cards'),
    width: 390,
  },
  {
    name: 'f122-school-notification-detail-phone',
    account: 'ad.truong.a',
    url: '/school-lms/safety-notifications',
    ready: (p) => p.getByTestId('responsive-cards'),
    open: async (p) => {
      await p.getByTestId('responsive-cards').getByRole('link').first().click();
      await expect(p.getByTestId('notification-detail')).toBeVisible({ timeout: 15_000 });
    },
    width: 390,
  },
  {
    name: 'f122-school-chat-policy',
    account: 'ad.truong.a',
    url: '/school-lms/chat-safety',
    ready: (p) => p.getByRole('heading', { level: 1 }),
  },
  {
    name: 'f122-school-clubs',
    account: 'ad.truong.a',
    url: '/school-lms/clubs',
    ready: (p) => p.getByRole('heading', { level: 1 }),
  },
];

/** MOCK backend of one page, answered on the same-origin prefixes; the state is built at the fixed instant. */
async function mockPortal(page: Page): Promise<MockPortalBackend> {
  const backend = new MockPortalBackend();
  const realNow = Date.now;
  Date.now = () => NOW;
  try {
    installChatSafetyMock(backend, chatSafetyState());
  } finally {
    Date.now = realNow;
  }
  const origin = new URL(PORTAL).origin;
  await page.clock.setFixedTime(NOW);
  await page.route(`${origin}/config.json`, (r) =>
    r.fulfill({ json: { ...TEST_CONFIG, apiBaseUrl: `${origin}${PUB}`, apiInternalBaseUrl: `${origin}${INT}`, gamePreviewUrl: undefined } }),
  );
  const answer = async (route: Route) => {
    const req = route.request();
    const u = new URL(req.url());
    const internal = u.pathname.startsWith(INT);
    const target = `${internal ? TEST_CONFIG.apiInternalBaseUrl : TEST_CONFIG.apiBaseUrl}${u.pathname.slice((internal ? INT : PUB).length)}${u.search}`;
    const headers = Object.fromEntries(Object.entries(await req.allHeaders()).filter(([k]) => !DROP.has(k) && !k.startsWith(':') && !k.startsWith('sec-')));
    const body = req.method() === 'GET' || req.method() === 'HEAD' ? undefined : (req.postDataBuffer() ?? undefined);
    const res = await backend.fetch(new Request(target, { method: req.method(), headers, body }));
    const out = Object.fromEntries(res.headers.entries());
    // the real gateway sets the readable CSRF cookie with the session (ADR-0091 §4); without it the portal shows its
    // "cookies blocked" toast for 4.5 s, which a screenshot catches or not depending on the load time (flaky baseline)
    if (res.ok && /\/auth\/portal\/(login|token:refresh)$/.test(u.pathname) && backend.csrf) out['set-cookie'] = `${CSRF_COOKIE}=${backend.csrf}; Path=/; Secure; SameSite=Strict`;
    await route.fulfill({ status: res.status, headers: out, body: Buffer.from(await res.arrayBuffer()) });
  };
  await page.route((u) => u.origin === origin && (u.pathname.startsWith(PUB) || u.pathname.startsWith(INT)), answer);
  return backend;
}

/** Signs in on the portal form with the MOCK account (fixture password of mock-backend.ts, not a credential). */
async function signInMock(page: Page, username: string): Promise<void> {
  const account = ACCOUNTS[username] ?? SAFETY_ACCOUNTS[username];
  if (!account) throw new Error(`no MOCK account ${username}`);
  await page.goto('/login');
  await page.getByLabel('Username or email', { exact: true }).fill(username);
  await page.getByLabel('Password', { exact: true }).fill(account.password);
  await page.getByRole('button', { name: 'Sign in', exact: true }).click();
  // the phone layout keeps the navigation in a drawer: the sign-in is done when the portal leaves /login
  await page.waitForURL((u) => !u.pathname.startsWith('/login'), { timeout: 30_000 });
  await page.getByRole('heading', { level: 1 }).first().waitFor({ timeout: 30_000 });
}

async function setTheme(page: Page, look: Look): Promise<void> {
  const want = look === 'dark' ? 'Chuyển sang giao diện sáng' : 'Chuyển sang giao diện tối';
  const flip = page.getByRole('button', { name: look === 'dark' ? 'Chuyển sang giao diện tối' : 'Chuyển sang giao diện sáng' });
  if (await flip.isVisible().catch(() => false)) await flip.click();
  await page.getByRole('button', { name: want }).waitFor({ timeout: 10_000 });
  await page.mouse.move(0, 0);
}

/** Waits out skeletons, spinners, fonts and the antd motions (a half-faded panel reads as low contrast to axe). */
async function settle(page: Page): Promise<void> {
  await page.waitForFunction(() => !document.querySelector('.ant-skeleton-active, .ant-spin-spinning'), undefined, { timeout: 30_000 }).catch(() => undefined);
  await expect(page.locator('[class*="-motion-"]')).toHaveCount(0, { timeout: 10_000 }).catch(() => undefined);
  await page.evaluate(() => document.fonts.ready);
  // colour transitions of the theme switch (menu tile, buttons): axe must read the final colours, not a mid-frame
  await page
    .waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running' || a.effect?.getTiming().iterations === Infinity), undefined, {
      timeout: 10_000,
    })
    .catch(() => undefined);
  await page.waitForTimeout(300);
}

/** axe of the page; a finding lists the rule, its targets and their attributes (never the text of the page — R14). */
async function expectNoAxe(page: Page, label: string): Promise<void> {
  const found = await axeViolations(page);
  const attrs = await page.evaluate(
    (targets) =>
      targets.map((t) => {
        const el = document.querySelector(t);
        if (!el) return `${t}: -`;
        const a = [...el.attributes].filter((x) => x.name !== 'class' && x.name !== 'style').map((x) => `${x.name}="${x.value}"`);
        const cs = getComputedStyle(el);
        return `${t}: <${el.tagName.toLowerCase()} ${a.join(' ')}> color=${cs.color} bg=${cs.backgroundColor}`;
      }),
    found.flatMap((f) => f.targets),
  );
  expect.soft(found, [label, describeFindings(found), ...attrs].join('\n')).toEqual([]);
}

test.describe('@F122-mock @visual An toàn chat — axe và visual regression (TC-UI-004, TC-UI-006, MOCK)', () => {
  test.skip(!PORTAL, 'no portal (EW_E2E_PORTAL_URL)');

  // one sign-in per screen; the MOCK accounts know no ad.truong.a principal beyond the fixture
  for (const screen of SCREENS) {
    test(screen.name, async ({ page }) => {
      test.setTimeout(2 * 60_000);
      if (SAFETY_ACCOUNTS[screen.account]) Object.assign(ACCOUNTS, { [screen.account]: SAFETY_ACCOUNTS[screen.account] });
      await page.setViewportSize(screen.width ? { width: screen.width, height: 844 } : { width: 1440, height: 900 });
      await mockPortal(page);
      await signInMock(page, screen.account);
      await spaGoto(page, screen.url);
      await expect(screen.ready(page)).toBeVisible({ timeout: 30_000 });
      if (screen.open) await screen.open(page);
      for (const look of LOOKS) {
        await setTheme(page, look);
        await settle(page);
        await expectNoAxe(page, `${screen.name} ${look}`);
        if (SHOTS) await page.screenshot({ path: path.join(SHOTS, `${screen.name}--${look}.png`), fullPage: true });
        await expect.soft(page).toHaveScreenshot(`${screen.name}--${look}.png`, { mask: screen.mask?.(page) ?? [] });
      }
    });
  }
});

