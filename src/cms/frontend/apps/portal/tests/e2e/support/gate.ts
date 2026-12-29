// "No permission → 403 page, no workspace chunk, no API call" of the portal on the REAL stack (TC-CMS-AUTHZ-05, TC-CMS-WS-01),
// shared by the suites of the platform workspaces: the URL is typed in (a full load), then the server is asked for the same
// data with the session of the account, because the portal gate is not the security layer (AGENTS R20). Read only.
import { expect, type Browser } from '@playwright/test';
import { directApi, problemCode } from './directApi';
import { recordNetwork, type NetworkLog } from './network';
import { waitReady } from './platformAdmin';
import { enterTenant, openSession } from './session';

const NAV = 'Menu điều hướng';

/** Entry module of a workspace on the Vite dev server, or its chunk in a build (check-chunks.mjs). */
export const workspaceChunk = (workspace: string) => new RegExp(`/src/workspaces/${workspace}/index\\.tsx$|/assets/workspace-${workspace}-[^/]*\\.js$`);

export interface GateCase {
  username: string;
  /** Tenant picked when the account has several. */
  tenant?: RegExp;
  /** URLs without permission. */
  paths: string[];
  /** Modules that must not be downloaded. */
  chunk: RegExp;
  /** Requests the screens would send. */
  api: RegExp;
  /** The same reads sent directly: path → through the internal gateway. */
  direct: { path: string; internal: boolean }[];
  /** Menu links that must not exist (href prefix; `/game-ops/` leaves out "Trang chủ", the home link of the open workspace). */
  menu: string;
}

export async function expectGated(browser: Browser, c: GateCase): Promise<void> {
  let net!: NetworkLog;
  const s = await openSession(browser, c.username, (ctx) => void (net = recordNetwork(ctx)));
  try {
    const { page } = s;
    const api = directApi(page);
    if (c.tenant) await enterTenant(page, c.tenant);
    const nav = page.getByRole('navigation', { name: NAV }).first();
    await expect(nav).toBeVisible({ timeout: 60_000 });
    for (const path of c.paths) {
      await page.goto(path);
      if (c.tenant) await enterTenant(page, c.tenant);
      await expect(page.getByText('Không có quyền truy cập', { exact: true }), path).toBeVisible({ timeout: 60_000 });
      await expect(nav.locator(`a[href^="${c.menu}"]`), `${path}: menu`).toHaveCount(0);
      await page.waitForLoadState('networkidle', { timeout: 10_000 }).catch(() => undefined);
    }
    expect(net.all().filter((r) => c.chunk.test(r.path)).map((r) => r.path), 'chunk loaded').toEqual([]);
    expect(net.api().filter((r) => c.api.test(r.path)).map((r) => r.path), 'API called').toEqual([]);
    await waitReady(api);
    for (const d of c.direct) {
      const r = await api.call('GET', d.path, { internal: d.internal });
      expect(r.status(), `the server refuses ${d.path}`).toBe(403);
      expect(await problemCode(r), d.path).toBe('PERMISSION_DENIED');
    }
  } finally {
    await s.close();
  }
}
