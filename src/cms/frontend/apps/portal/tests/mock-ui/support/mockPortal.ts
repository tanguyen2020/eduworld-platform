// MOCK portal page of the mock-ui suite (AGENTS R17, F143 T002): every document of the dev server is served with the
// MOCK entry (src/test/mock-main.tsx) instead of src/main.tsx; the demo account and the preferences are seeded in
// storage before the page boots. Nothing here talks to a real backend.
import type { Page } from '@playwright/test';

export interface MockView {
  /** Demo account of src/test/mock-backend.ts (ACCOUNTS). */
  as: string;
  theme?: 'light' | 'dark';
  density?: 'default' | 'compact';
  width?: number;
  height?: number;
}

export async function openMockPortal(page: Page, path: string, view: MockView): Promise<void> {
  await page.setViewportSize({ width: view.width ?? 1440, height: view.height ?? 900 });
  // only page URLs (no file extension, not a Vite/module path): module requests stay off the route (speed)
  const isPage = (u: URL) => !/\.[a-z0-9]+$/i.test(u.pathname) && !/^\/(@|src\/|node_modules\/)/.test(u.pathname);
  await page.route(isPage, async (route) => {
    if (route.request().resourceType() !== 'document') return route.fallback();
    const res = await route.fetch();
    const html = (await res.text()).replace('/src/main.tsx', '/src/test/mock-main.tsx');
    return route.fulfill({ response: res, body: html, headers: { ...res.headers(), 'content-type': 'text/html' } });
  });
  await page.addInitScript(
    ([as, prefs]) => {
      window.sessionStorage.setItem('ew.mock.as', as);
      if (!window.localStorage.getItem('ew.portal.prefs')) window.localStorage.setItem('ew.portal.prefs', prefs);
    },
    [view.as, JSON.stringify({ theme: view.theme ?? 'light', density: view.density ?? 'default', densityChosen: view.density === 'compact', locale: 'vi-VN' })] as const,
  );
  await page.goto(path);
  await settle(page);
}

/** Waits for the shell (or a public page), then for spinners and skeletons to go away. */
export async function settle(page: Page): Promise<void> {
  await page.waitForLoadState('networkidle').catch(() => undefined);
  await page.locator('[data-testid="portal-shell"], form, .ant-result').first().waitFor({ timeout: 30_000 }).catch(() => undefined);
  await page.waitForFunction(() => !document.querySelector('.ant-spin-spinning, .ant-skeleton-active'), undefined, { timeout: 15_000 }).catch(() => undefined);
  await page.waitForTimeout(400);
}
