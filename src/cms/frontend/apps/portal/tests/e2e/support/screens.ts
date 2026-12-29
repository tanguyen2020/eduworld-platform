// Shared run of the "axe + visual regression" tasks over a list of screens on the REAL stack (TC-UI-006 axe WCAG 2.0/2.1
// A + AA — support/a11y.ts; TC-UI-004 screenshots light and dark): one signed-in session (System Admin by default), one axe run and
// one screenshot per screen and theme (the viewport, or the open dialog). The data of the shared stack changes between runs,
// so every region with data is emptied and given a fixed height before the shot (axe runs before that, on the real rows): the
// baselines cover the layout, spacing and theme of the screens, not their rows. A screen showing an error fails.
import { expect, test, type Locator, type Page } from '@playwright/test';
import { axeViolations, describeFindings } from './a11y';
import { applyAppearance } from './appearance';
import { e2eReady } from './auth';
import { spaGoto } from './nav';
import { openSession, type Session } from './session';

export interface Screen {
  /** Baseline name without theme (`f057-tenants`). */
  name: string;
  path: string;
  /** Visible when the screen shows its content. */
  ready: (page: Page) => Locator;
  /** Step after the path is open (pick a tab, open a dialog). */
  open?: (page: Page) => Promise<void>;
  /** Undoes `open` when it leaves a dialog behind. */
  close?: (page: Page) => Promise<void>;
  /** CSS selectors of regions with data besides the tables: emptied to a fixed height. */
  data?: string[];
  /** Shoots only this element (an open dialog). */
  shot?: (page: Page) => Locator;
  /** Regions left out of the axe run, each with its reason at the call site. */
  axeExclude?: string[];
  /** No baseline: axe only. */
  axeOnly?: boolean;
}

const DESKTOP = { width: 1440, height: 900 };
/** Room for the whole of an open dialog in its shot. */
const TALL = { width: 1440, height: 1600 };

/** Loaded: no spinner or skeleton, fonts ready, no transient notice. */
export async function settle(page: Page): Promise<void> {
  await page.waitForFunction(() => !document.querySelector('.ant-skeleton-active, .ant-spin-spinning, .ant-message-notice'), undefined, { timeout: 60_000 });
  await page.evaluate(() => document.fonts.ready);
  // colour and fade transitions (selected menu tile, dialogs): axe must read the final colours, not a mid-frame
  await page.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running' || a.effect?.getTiming().iterations === Infinity), undefined, { timeout: 10_000 });
}

/**
 * Empties the data regions of the page (tables, `x.data`, date ranges around "now") and gives them a fixed height, so that more
 * or fewer rows do not move the layout; the returned function puts them back. A constructed style sheet: allowed by the
 * Content-Security-Policy of the portal.
 */
async function hideData(page: Page, selectors: string[]): Promise<() => Promise<void>> {
  await page.evaluate((list) => {
    const sheet = new CSSStyleSheet();
    sheet.replaceSync(`${list.join(', ')} { visibility: hidden !important; height: 240px !important; min-height: 0 !important; overflow: hidden !important; } .ant-picker-range input { visibility: hidden !important; }`);
    (window as unknown as { __e2eData?: CSSStyleSheet }).__e2eData = sheet;
    document.adoptedStyleSheets = [...document.adoptedStyleSheets, sheet];
  }, ['[data-testid="portal-content"] .ant-table-wrapper', ...selectors]);
  return () =>
    page.evaluate(() => {
      const w = window as unknown as { __e2eData?: CSSStyleSheet };
      document.adoptedStyleSheets = document.adoptedStyleSheets.filter((x) => x !== w.__e2eData);
    });
}

/** `username`: the signed-in account (default the System Admin). */
export function screenSuite(title: string, screens: readonly Screen[], username = 'sa.admin'): void {
  test.describe(title, () => {
    test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');

    let s: Session;
    test.beforeAll(async ({ browser }) => {
      test.setTimeout(3 * 60_000);
      s = await openSession(browser, username);
      await s.page.setViewportSize(DESKTOP);
    });
    test.afterAll(async () => {
      if (!s) return;
      await applyAppearance(s.page, 'light').catch(() => undefined);
      await s.close();
    });

    for (const x of screens) {
      for (const theme of ['light', 'dark'] as const) {
        test(`${x.name} — ${theme}`, async () => {
          test.setTimeout(2 * 60_000);
          const { page } = s;
          await applyAppearance(page, theme);
          await spaGoto(page, x.path);
          await expect(x.ready(page)).toBeVisible({ timeout: 60_000 });
          await x.open?.(page);
          try {
            await settle(page);
            await expect(page.getByTestId('portal-content').locator('.ant-alert-error'), 'error shown on the screen').toHaveCount(0);
            const v = await axeViolations(page, 'body', x.axeExclude);
            expect.soft(v, describeFindings(v)).toEqual([]);
            if (x.axeOnly) return;
            await page.evaluate(() => window.scrollTo(0, 0));
            await page.mouse.move(0, 0);
            const showData = await hideData(page, x.data ?? []);
            try {
              if (x.shot) await page.setViewportSize(TALL);
              await expect(x.shot ? x.shot(page) : page).toHaveScreenshot(`${x.name}--${theme}.png`);
            } finally {
              if (x.shot) await page.setViewportSize(DESKTOP);
              await showData();
            }
          } finally {
            await x.close?.(page);
          }
        });
      }
    }
  });
}
