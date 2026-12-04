// MOCK runtime config (test only, AGENTS R17): fake gateway hosts answered by MSW in Vitest and by page.route in the
// MOCK Playwright suites. Kept apart from shared/api/test-utils.ts so a Playwright spec can import the MOCK backend
// without the JSON import of the i18n bundle (Node ESM needs an import attribute there). Never imported by app code.
import type { RuntimeConfig } from '../shared/api/types';

export const TEST_CONFIG: RuntimeConfig = {
  apiBaseUrl: 'https://public.gateway.test/api/v1',
  apiInternalBaseUrl: 'https://internal.gateway.test/api/v1',
  env: 'test',
  principalCacheTtlSeconds: 60,
  sessionIdleTimeoutSeconds: 1800,
  gamePreviewUrl: 'https://preview.game.test/web/index.html',
};
