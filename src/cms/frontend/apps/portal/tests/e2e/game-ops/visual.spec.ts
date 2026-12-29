// @F082 T036 @visual — visual regression light/dark (TC-UI-004) and axe (TC-UI-006) of the sticker, GIF and translation screens
// on the REAL stack (OQ F051-9), as `sa.admin`. Read only: no pack, upload or job is created. Data regions are emptied
// (support/screens.ts); baselines __screenshots__/<platform>/f082-*.png. The dialogs and badges of ops-ui have their own
// Storybook stories (TC-UI-005). Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise (AGENTS R4).
import type { Page } from '@playwright/test';
import { screenSuite, type Screen } from '../support/screens';

const dialogOf = (button: string) => ({
  open: async (p: Page) => {
    await p.getByRole('button', { name: button, exact: true }).click();
    await p.getByRole('dialog').waitFor();
  },
  close: async (p: Page) => {
    await p.getByRole('dialog').getByRole('button', { name: 'Hủy' }).click();
    await p.getByRole('dialog').waitFor({ state: 'hidden' });
  },
  shot: (p: Page) => p.getByRole('dialog'),
});

const SCREENS: Screen[] = [
  { name: 'f082-sticker-packs', path: '/game-ops/chat-assets/sticker-packs', ready: (p) => p.getByTestId('config-list').locator('.ant-table-wrapper') },
  { name: 'f082-sticker-pack-builder', path: '/game-ops/chat-assets/sticker-packs/new', ready: (p) => p.getByTestId('create-config') },
  { name: 'f082-gif-library', path: '/game-ops/chat-assets/gifs', ready: (p) => p.getByRole('heading', { level: 1 }), data: ['[data-testid="gif-grid"]'] },
  { name: 'f082-translations', path: '/game-ops/translations', ready: (p) => p.getByTestId('translations-page') },
  { name: 'f082-translation-export', path: '/game-ops/translations', ready: (p) => p.getByTestId('translations-page'), ...dialogOf('Xuất file dịch') },
];

screenSuite('@F082 @visual chat assets and translations: axe and visual regression (real stack)', SCREENS);
