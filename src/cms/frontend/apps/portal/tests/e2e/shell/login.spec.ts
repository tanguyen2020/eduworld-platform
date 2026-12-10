// @F051 T015 — sign-in through the portal's own /login page on the REAL stack (OQ F051-9), one password sign-in per
// account (each fresh context signs in once and leaves its storage state for the later suites, support/session.ts):
//   AC-01 /login is drawn by the portal (English form, no code field, no language picker), the browser never talks
//         to Keycloak, no tenant in any URL;
//   AC-02 no access token in localStorage/sessionStorage, the refresh cookie is HttpOnly (JavaScript cannot read it);
//   AC-03 routing after sign-in: `ad.truong.a` (one tenant) straight in, `qlcm.truong.a` (two tenants) on the tenant
//         picker, `sa.admin` and `cm.noidung` (platform roles) in the platform scope (no X-Tenant-Id);
//   AC-05 picking a tenant keeps the same access token (no portalLogin/refresh), X-Tenant-Id on every tenant-scoped
//         request and getMyPermissions of that tenant;
//   AC-04 a student (`hs.an.3a`) gets 403 PORTAL_ACCESS_STAFF_ONLY and the student message, no workspace.
// The student sub-case runs only with EW_E2E_STUDENT_LOGIN=1 and outside 14:30–23:30 UTC (the realm refuses student
// logins then; one password login per student and 15 minutes). Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped
// otherwise. No password, token or cookie value is ever printed or written (AGENTS R4, R14).
import { expect, test, type Browser, type BrowserContext, type Request } from '@playwright/test';
import { e2eReady, statePath, submitLogin } from '../support/auth';
import { TENANT_PICKER } from '../support/session';

const NAV = 'Menu điều hướng';
const LOGIN_API = /\/api\/v1\/auth\/portal\/login$/;
const REFRESH_API = /\/api\/v1\/auth\/portal\/token:refresh$/;
const TENANTS_API = /\/api\/v1\/me\/tenants(\?|$)/;
const PERMISSIONS_API = /\/api\/v1\/me\/permissions(\?|$)/;
/** A JSON Web Token (header.payload.signature, base64url). */
const JWT = /eyJ[\w-]{8,}\.[\w-]{8,}\.[\w-]{8,}/;

interface Seen {
  url: string;
  method: string;
  tenant: string | null;
  /** Authorization header present (its value is compared, never kept or printed). */
  auth: string | null;
  postKeys: string[];
}

function track(context: BrowserContext): Seen[] {
  const seen: Seen[] = [];
  context.on('request', (r: Request) => {
    let postKeys: string[] = [];
    if (LOGIN_API.test(r.url())) {
      try {
        postKeys = Object.keys((r.postDataJSON() as Record<string, unknown>) ?? {}).sort();
      } catch {
        postKeys = ['<not json>'];
      }
    }
    const h = r.headers();
    seen.push({ url: r.url(), method: r.method(), tenant: h['x-tenant-id'] ?? null, auth: h['authorization'] ?? null, postKeys });
  });
  return seen;
}

/** True when no browser storage of the page holds a token and the refresh cookie is not readable by scripts. */
async function storageHasNoToken(context: BrowserContext): Promise<void> {
  const page = context.pages()[0]!;
  const dump = await page.evaluate(() => {
    const values: string[] = [];
    for (const s of [window.localStorage, window.sessionStorage]) for (let i = 0; i < s.length; i++) values.push(`${s.key(i)}=${s.getItem(s.key(i)!)}`);
    return { values, cookie: document.cookie };
  });
  expect(dump.values.some((v) => JWT.test(v)), 'a token in localStorage/sessionStorage').toBe(false);
  expect(JWT.test(dump.cookie), 'a token in document.cookie').toBe(false);
  expect(/ew_portal_rt/.test(dump.cookie), 'refresh cookie readable by JavaScript').toBe(false);
  const refresh = (await context.cookies()).filter((c) => /ew_portal_rt/.test(c.name));
  expect(refresh.length, 'refresh cookie set by the backend').toBeGreaterThan(0);
  expect(refresh.every((c) => c.httpOnly), 'refresh cookie HttpOnly').toBe(true);
}

/** Fresh context (no storage state) on /login; returns it with its request log. */
async function freshLogin(browser: Browser): Promise<{ context: BrowserContext; seen: Seen[] }> {
  const context = await browser.newContext();
  const seen = track(context);
  const page = await context.newPage();
  await page.goto('/');
  await page.waitForURL((u) => u.pathname.startsWith('/login'), { timeout: 60_000 });
  await expect(page.getByLabel('Username or email', { exact: true })).toBeVisible({ timeout: 30_000 });
  return { context, seen };
}

/** Keeps the signed-in state for the later suites (one password sign-in per account and run). */
async function keep(context: BrowserContext, username: string): Promise<void> {
  await context.storageState({ path: statePath(username) });
  await context.close();
}

const noKeycloak = (seen: Seen[]) => seen.filter((r) => /\/realms\/|openid-connect|:8180\//.test(r.url)).map((r) => new URL(r.url).host);
const loginKeys = ['device_id', 'locale', 'password', 'username'];

test.describe('@F051 sign-in on the portal /login page (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  test('AC-01: /login is the portal form in English, no code field, no language picker, no Keycloak request', async ({ browser }) => {
    const { context, seen } = await freshLogin(browser);
    const page = context.pages()[0]!;
    expect(new URL(page.url()).pathname).toBe('/login');
    await expect(page.getByLabel('Password', { exact: true })).toHaveAttribute('type', 'password');
    await expect(page.getByRole('link', { name: 'Forgot password?' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Sign in', exact: true })).toBeVisible();
    // no 6-digit code (ADR-0094), no language picker (owner 2026-11-23), no tenant/school step before sign-in
    await expect(page.getByLabel(/code|mã/i)).toHaveCount(0);
    await expect(page.getByRole('combobox')).toHaveCount(0);
    expect(noKeycloak(seen), 'requests to Keycloak').toEqual([]);
    await context.close();
  });

  const tenantStaff: { user: string; expect: 'tenant' | 'picker' | 'platform' }[] = [
    { user: 'ad.truong.a', expect: 'tenant' },
    { user: 'qlcm.truong.a', expect: 'picker' },
    { user: 'sa.admin', expect: 'platform' },
    { user: 'cm.noidung', expect: 'platform' },
  ];

  for (const c of tenantStaff) {
    test(`AC-01/02/03${c.expect === 'picker' ? '/05' : ''}: ${c.user} signs in → ${c.expect}`, async ({ browser }) => {
      test.setTimeout(3 * 60_000);
      const { context, seen } = await freshLogin(browser);
      const page = context.pages()[0]!;
      const tenantsRes = page.waitForResponse((r) => TENANTS_API.test(r.url()), { timeout: 60_000 });
      const loginRes = page.waitForResponse((r) => LOGIN_API.test(r.url()), { timeout: 60_000 });
      await submitLogin(page, c.user);
      expect((await loginRes).status(), 'portalLogin').toBe(200);
      const tenants = (await (await tenantsRes).json()) as { has_platform_role: boolean; items: { tenant_id: string; code: string; name: string }[] };

      const logins = seen.filter((r) => LOGIN_API.test(r.url));
      expect(logins, 'one portalLogin request').toHaveLength(1);
      expect(logins[0]!.postKeys, 'portalLogin body fields (no otp)').toEqual(loginKeys);
      expect(logins[0]!.auth, 'portalLogin without Authorization').toBeNull();
      expect(logins[0]!.tenant, 'portalLogin without X-Tenant-Id').toBeNull();
      const listMine = seen.find((r) => TENANTS_API.test(r.url))!;
      expect(listMine.tenant, 'listMyTenants without X-Tenant-Id').toBeNull();

      if (c.expect === 'platform') {
        expect(tenants.has_platform_role).toBe(true);
        await expect(page.getByRole('navigation', { name: NAV }).first()).toBeVisible({ timeout: 60_000 });
        await expect.poll(() => seen.filter((r) => PERMISSIONS_API.test(r.url)).length, { timeout: 30_000 }).toBeGreaterThan(0);
        const perms = seen.filter((r) => PERMISSIONS_API.test(r.url));
        expect(perms.length).toBeGreaterThan(0);
        expect(perms.every((r) => r.tenant === null), 'platform scope: getMyPermissions without X-Tenant-Id').toBe(true);
      } else if (c.expect === 'tenant') {
        expect(tenants.has_platform_role).toBe(false);
        expect(tenants.items).toHaveLength(1);
        await expect(page.getByRole('navigation', { name: NAV }).first()).toBeVisible({ timeout: 60_000 });
        await expect(page.getByRole('heading', { name: TENANT_PICKER })).toHaveCount(0);
        await expect.poll(() => seen.filter((r) => PERMISSIONS_API.test(r.url)).length, { timeout: 30_000 }).toBeGreaterThan(0);
        const perms = seen.filter((r) => PERMISSIONS_API.test(r.url));
        expect(perms.every((r) => r.tenant === tenants.items[0]!.tenant_id), 'getMyPermissions with X-Tenant-Id of the only tenant').toBe(true);
      } else {
        expect(tenants.has_platform_role).toBe(false);
        expect(tenants.items.length).toBeGreaterThan(1);
        await expect(page.getByRole('heading', { name: TENANT_PICKER })).toBeVisible({ timeout: 60_000 });
        const target = tenants.items.find((t) => t.code === 'th-demo-a') ?? tenants.items[0]!;
        for (const t of tenants.items) await expect(page.getByRole('radio', { name: new RegExp(t.name) })).toBeVisible();
        const tokenBefore = listMine.auth;
        const mark = seen.length;
        await page.getByRole('radio', { name: new RegExp(target.name) }).click();
        await page.getByRole('button', { name: 'Vào' }).click();
        await expect(page.getByRole('navigation', { name: NAV }).first()).toBeVisible({ timeout: 60_000 });
        await expect.poll(() => seen.slice(mark).filter((r) => PERMISSIONS_API.test(r.url)).length, { timeout: 30_000 }).toBeGreaterThan(0);
        // the shell loads the screen data of the tenant: let its first requests go out
        await page.waitForLoadState('networkidle', { timeout: 30_000 }).catch(() => undefined);
        const after = seen.slice(mark).filter((r) => /\/api\/v1\//.test(r.url));
        expect(after.filter((r) => LOGIN_API.test(r.url) || REFRESH_API.test(r.url)), 'no new token after picking a tenant (AC-05)').toEqual([]);
        const scoped = after.filter((r) => !/\/api\/v1\/(auth\/|me\/tenants)/.test(r.url));
        expect(scoped.length).toBeGreaterThan(0);
        expect(
          scoped.filter((r) => r.tenant !== target.tenant_id).map((r) => `${r.method} ${new URL(r.url).pathname}`),
          'every tenant-scoped request carries X-Tenant-Id of the picked tenant (AC-05, AC-06)',
        ).toEqual([]);
        expect(
          scoped.every((r) => r.auth === tokenBefore),
          'same access token before and after picking the tenant',
        ).toBe(true);
      }
      // no tenant in any portal URL (AC-01): the path never carries the tenant code
      for (const t of tenants.items) expect(new URL(page.url()).pathname).not.toContain(t.code);
      expect(noKeycloak(seen), 'requests to Keycloak').toEqual([]);
      await storageHasNoToken(context);
      await keep(context, c.user);
    });
  }

  test('AC-04: a student is refused with the student message and no workspace', async ({ browser }) => {
    const now = new Date();
    const minutes = now.getUTCHours() * 60 + now.getUTCMinutes();
    test.skip(process.env.EW_E2E_STUDENT_LOGIN !== '1', 'student password login not enabled for this run (EW_E2E_STUDENT_LOGIN=1)');
    test.skip(minutes >= 14 * 60 + 30 && minutes < 23 * 60 + 30, 'the realm refuses student logins 14:30–23:30 UTC');
    const { context, seen } = await freshLogin(browser);
    const page = context.pages()[0]!;
    const loginRes = page.waitForResponse((r) => LOGIN_API.test(r.url()), { timeout: 60_000 });
    await submitLogin(page, process.env.EW_E2E_STUDENT ?? 'hs.an.3a');
    const res = await loginRes;
    expect(res.status()).toBe(403);
    expect(((await res.json()) as { code?: string }).code).toBe('PORTAL_ACCESS_STAFF_ONLY');
    const alert = page.getByRole('alert').filter({ hasText: 'Student accounts cannot use the admin portal' });
    await expect(alert).toBeVisible({ timeout: 30_000 });
    await expect(alert).toContainText('Please sign in inside the game.');
    expect(new URL(page.url()).pathname).toBe('/login');
    await expect(page.getByRole('navigation', { name: NAV })).toHaveCount(0);
    expect(seen.filter((r) => PERMISSIONS_API.test(r.url) || TENANTS_API.test(r.url)), 'no workspace loaded').toEqual([]);
    expect(noKeycloak(seen), 'requests to Keycloak').toEqual([]);
    await context.close();
  });
});
