// Sign-in helper of the Playwright E2E suites (real stack, OQ F051-9). The portal form has only username + password
// for every account, platform staff included (owner 2026-11-21, ADR-0094: no 6-digit code). Every credential comes
// from the environment (AGENTS R3, R4).
import type { Page } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

export const e2eReady = !!process.env.EW_E2E_PORTAL_URL && !!process.env.EW_E2E_PASSWORD;

const HERE = path.dirname(fileURLToPath(import.meta.url));
/** Folder of the storage states (src/cms/frontend/test-results is git-ignored); EW_E2E_STATE_DIR overrides it. */
export const STATE_DIR = process.env.EW_E2E_STATE_DIR ?? path.resolve(HERE, '../../../../../test-results/e2e-auth');

const fileName = (username: string) => username.replace(/[^a-z0-9._-]/gi, '_');
/** Storage state of an account: only the cookies the backend set, never the password (AGENTS R4). */
export const statePath = (username: string) => path.join(STATE_DIR, `${fileName(username)}.json`);
const loginMark = (username: string) => path.join(STATE_DIR, `${fileName(username)}.last-login`);

/** Minutes since the last password sign-in of the account recorded in the state folder, or null when none. */
export function minutesSinceLogin(username: string): number | null {
  try {
    const at = Number(fs.readFileSync(loginMark(username), 'utf8'));
    return Number.isFinite(at) ? (Date.now() - at) / 60_000 : null;
  } catch {
    return null;
  }
}

/**
 * The shared stack allows only a few password sign-ins per account and quarter of an hour (and refuses students in
 * the evening, UTC): with EW_E2E_LOGIN_GAP_MIN set, a second password sign-in of the same account within that many
 * minutes fails at once with a clear message instead of spending the account's budget.
 */
export function assertLoginBudget(username: string): void {
  const gap = Number(process.env.EW_E2E_LOGIN_GAP_MIN ?? 0);
  const since = minutesSinceLogin(username);
  if (gap > 0 && since !== null && since < gap) {
    throw new Error(`${username} signed in with its password ${since.toFixed(1)} min ago (EW_E2E_LOGIN_GAP_MIN=${gap}): wait before signing in again`);
  }
}

/** Fills and sends the /login form with the demo password of the environment (no wait for the outcome). */
export async function submitLogin(page: Page, username: string): Promise<void> {
  assertLoginBudget(username);
  // the /login page is always English (owner 2026-11-23, ADMIN_PORTAL §1.3b — `loginLocale.tsx`)
  if (!new URL(page.url()).pathname.startsWith('/login')) await page.goto('/login');
  await page.getByLabel('Username or email', { exact: true }).fill(username);
  await page.getByLabel('Password', { exact: true }).fill(process.env.EW_E2E_PASSWORD ?? '');
  await page.getByRole('button', { name: 'Sign in', exact: true }).click();
  fs.mkdirSync(STATE_DIR, { recursive: true });
  fs.writeFileSync(loginMark(username), String(Date.now()));
}

/** Opens /login, signs in with the demo password of the environment and waits for the outcome. */
export async function signIn(page: Page, username: string): Promise<void> {
  await page.goto('/login');
  await submitLogin(page, username);
  // the sign-in is finished when the portal leaves /login or shows its answer (error, student message)
  await Promise.race([
    page.waitForURL((u) => !u.pathname.startsWith('/login'), { timeout: 30_000 }),
    page.getByRole('alert').first().waitFor({ timeout: 30_000 }),
  ]);
}
