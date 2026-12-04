// Playwright suite of the portal against the in-browser MOCK backend (AGENTS R17, F143 T002): the dev server page is
// served with src/test/mock-main.tsx as entry, so the REAL portal runs on MOCK data — no stack, no Keycloak login.
// Start the dev server yourself on a free port and point the suite at it (AGENTS R3: no URL in the source):
//   pnpm --filter @eduworld/portal exec vite --port <port> --strictPort
//   EW_MOCK_UI_URL=http://127.0.0.1:<port> npx playwright test -c apps/portal/tests/mock-ui/playwright.config.ts
// Screenshots for a review (before/after): EW_MOCK_UI_SHOT_DIR=<folder outside the repo> ... --grep @shots
// Visual baselines (@visual) live per platform under __screenshots__/<platform>/: update after a reviewed change with
//   ... --grep @visual --update-snapshots
import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: '.',
  testMatch: /.*\.spec\.ts$/,
  workers: 1,
  fullyParallel: false,
  timeout: 90_000,
  reporter: [['list']],
  outputDir: '../../../../test-results/mock-ui',
  snapshotPathTemplate: '{testDir}/__screenshots__/{platform}/{arg}{ext}',
  expect: { toHaveScreenshot: { maxDiffPixelRatio: 0.01, animations: 'disabled', caret: 'hide' } },
  use: { ...devices['Desktop Chrome'], baseURL: process.env.EW_MOCK_UI_URL, locale: 'vi-VN', timezoneId: 'Asia/Ho_Chi_Minh', trace: 'off', video: 'off', screenshot: 'off' },
});
