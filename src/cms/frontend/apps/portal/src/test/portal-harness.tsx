// MOCK (test only, AGENTS R17): renders the whole portal against the MOCK backend of mock-backend.ts.
import { QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor, within, type ByRoleMatcher, type ByRoleOptions, type waitForOptions } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { I18nextProvider } from 'react-i18next';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { vi } from 'vitest';
import { PreferencesProvider } from '../app/PreferencesProvider';
import { DEFAULT_PREFS } from '../app/preferences';
import { createRoutes } from '../app/router';
import { createPortalRuntime, PortalRuntimeContext, type PortalRuntime } from '../app/runtime';
import type { WorkspaceKey } from '../generated/menu-catalog';
import { createI18n, type Locale } from '../i18n';
import { workspaceLoaders, type WorkspaceLoaders } from '../permissions/workspaceRegistry';
import { TEST_CONFIG } from '../shared/api/test-utils';
import type { RuntimeConfig } from '../shared/api/types';
import { TenantContextProvider } from '../shared/auth/TenantContext';
import { MockPortalBackend } from './mock-backend';

export { ACCOUNTS, fakeJwt, MockPortalBackend, onePerPage, permissionsOf, problem, SHELL_PATHS, TENANTS } from './mock-backend';
export type { MockAccount, RecordedRequest } from './mock-backend';

let viewportWidth = 1440;

/** MOCK (test only): jsdom has no layout; min-width media queries are answered from this width (default desktop). */
export function setViewportWidth(width: number): void {
  viewportWidth = width;
}

window.matchMedia = (query: string) => {
  const m = /min-width:\s*(\d+)px/.exec(query);
  return {
    matches: m ? viewportWidth >= Number(m[1]) : false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  } as MediaQueryList;
};

export interface RenderPortalOptions {
  url?: string;
  backend?: MockPortalBackend;
  locale?: Locale;
  loaders?: WorkspaceLoaders;
  /** Overrides of the MOCK runtime config (e.g. `sisContractEnabled`, ADR-0110). */
  config?: Partial<RuntimeConfig>;
}

/** Spied workspace loaders (to assert which chunks are imported). */
export function spyLoaders(): WorkspaceLoaders & Record<WorkspaceKey, ReturnType<typeof vi.fn>> {
  const out = {} as Record<WorkspaceKey, ReturnType<typeof vi.fn>>;
  for (const k of Object.keys(workspaceLoaders) as WorkspaceKey[]) out[k] = vi.fn(workspaceLoaders[k]);
  return out as never;
}

/**
 * Imports workspace chunks once, before the tests of a file (call in beforeAll). A workspace is a lazy chunk
 * (F050-AC-02): cold, its first import transforms the whole workspace, and on a loaded CPU that took longer than the
 * first findBy* of a test (the page stayed on the `page-skeleton` Suspense fallback). Preloaded, each findBy* only
 * measures the page. Uses the real loaders, so spied loaders of a test (spyLoaders) still record nothing.
 */
export async function preloadWorkspaces(...keys: WorkspaceKey[]): Promise<void> {
  await Promise.all(keys.map((k) => workspaceLoaders[k]()));
}

/**
 * Queries of the page content: `<main data-testid="portal-content">`, without the header and the sidebar menu. A
 * ByRole query computes the style of every candidate element and its ancestors, and jsdom resolves each style against
 * all ~1 700 Ant Design CSS rules: over the whole portal one getByRole took 1.3–7.3 s on a loaded CPU, scoped to the
 * page ~30 ms. findBy* and waitFor re-run their query on every DOM change, so a whole-document role query starved the
 * render it waited for and timed out although the page was right.
 */
export const pageContent = () => within(screen.getByTestId('portal-content'));

/** findByRole inside the page content; `main` is looked up on every try, so a remounted layout is followed. */
export function findInPage(role: ByRoleMatcher, options?: ByRoleOptions, waitOptions?: waitForOptions): Promise<HTMLElement> {
  return waitFor(() => pageContent().getByRole(role, options), waitOptions);
}

/** An open Ant Design dialog (portaled outside `main`), looked up inside the modal roots only (see pageContent). */
export function findDialog(name?: string | RegExp, waitOptions?: waitForOptions): Promise<HTMLElement> {
  return waitFor(() => {
    for (const root of [...document.querySelectorAll<HTMLElement>('.ant-modal-root')].reverse()) {
      const dialog = within(root).queryByRole('dialog', name === undefined ? {} : { name });
      if (dialog) return dialog;
    }
    throw new Error(`no open dialog ${name === undefined ? '' : String(name)}`);
  }, waitOptions);
}

/**
 * Wait options for the one signal that a test's page has loaded its data (first row, first button). Rendering a whole
 * portal page (and, first in a file, building the Ant Design styles of its components) took 30–90 s on a loaded shared
 * CPU: only that wait gets the longer timeout; the queries after it keep the file's asyncUtilTimeout.
 */
export const PAGE_LOAD: waitForOptions = { timeout: 90_000 };

/** findByText inside the page content (no ByRole); pass PAGE_LOAD when it waits for the page to load. */
export function findTextInPage(text: string | RegExp, waitOptions?: waitForOptions): Promise<HTMLElement> {
  return waitFor(() => pageContent().getByText(text), waitOptions);
}

/** True when no Ant Design dialog is open (closed ones are hidden or gone); scoped to the modal roots like findDialog. */
export function noOpenDialog(): boolean {
  return [...document.querySelectorAll<HTMLElement>('.ant-modal-root')].every((root) => within(root).queryByRole('dialog') === null);
}

const mounted: PortalRuntime[] = [];

/** Renders the whole portal (router + session) against the MOCK backend. */
export async function renderPortal(opts: RenderPortalOptions = {}) {
  const backend = opts.backend ?? new MockPortalBackend();
  const i18n = await createI18n(opts.locale ?? 'vi-VN');
  const runtime = createPortalRuntime({ ...TEST_CONFIG, ...opts.config }, i18n, { fetch: backend.fetch, locks: null, channel: null, readCsrf: () => backend.csrf });
  mounted.push(runtime);
  const loaders = opts.loaders ?? spyLoaders();
  const router = createMemoryRouter(createRoutes(loaders), { initialEntries: [opts.url ?? '/'] });
  const user = userEvent.setup({ delay: null });
  render(
    <I18nextProvider i18n={i18n}>
      <PreferencesProvider initial={{ ...DEFAULT_PREFS, locale: opts.locale ?? 'vi-VN' }} i18n={i18n}>
        <PortalRuntimeContext.Provider value={runtime}>
          <TenantContextProvider source={runtime.tenant}>
            <QueryClientProvider client={runtime.queryClient}>
              <RouterProvider router={router} />
            </QueryClientProvider>
          </TenantContextProvider>
        </PortalRuntimeContext.Provider>
      </PreferencesProvider>
    </I18nextProvider>,
  );
  return { backend, runtime, router, loaders, user, i18n };
}

/** Stops timers of every portal rendered by the current test (call in afterEach). */
export function stopPortals(): void {
  for (const rt of mounted.splice(0)) {
    rt.scheduler.stop();
    rt.idle.stop();
    rt.queryClient.clear();
  }
  window.localStorage.clear();
  window.sessionStorage.clear();
  viewportWidth = 1440;
}

/** Fills and submits the /login form of the portal (always English — owner 2026-11-23). */
export async function signIn(user: ReturnType<typeof userEvent.setup>, username: string, password = 'Demo@12345'): Promise<void> {
  fireEvent.change(await screen.findByLabelText('Username or email'), { target: { value: username } });
  fireEvent.change(screen.getByLabelText('Password'), { target: { value: password } });
  await user.click(screen.getByRole('button', { name: 'Sign in' }));
}
