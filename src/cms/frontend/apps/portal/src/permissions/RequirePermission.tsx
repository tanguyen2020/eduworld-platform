// Route gates (F051 T032, T061, F051-AC-10/11/35): a workspace route renders its lazy chunk only when the workspace is
// visible for the session (so a tenant user never downloads game_ops/live_ops/platform_admin code), and a menu route
// renders its screen only when the menu is visible — otherwise the 403 page or the "Tính năng đang tắt" page, and the
// screen (and its API calls) never mounts. Display gates only: the backend authorizes every request (AGENTS R20).
import { PageSkeleton } from '@eduworld/ops-ui';
import { lazy, Suspense, useMemo, type ComponentType, type LazyExoticComponent } from 'react';
import { useTranslation } from 'react-i18next';
import { Route, Routes } from 'react-router-dom';
import type { MenuKey, WorkspaceKey } from '../generated/menu-catalog';
import { MenuPlaceholder, FeatureDisabledPage, ForbiddenPage } from '../shell/StatusPages';
import { NotFound } from '../app/NotFound';
import { LoadError } from '../shell/ProblemMessage';
import { WorkspaceHome } from '../shell/home/WorkspaceHome';
import { menuStatus, visibleMenus, visibleWorkspaces, workspaceByKey } from './menuRegistry';
import { usePermissions } from './usePermissions';
import type { WorkspaceLoader } from './workspaceRegistry';

/** First load of the shell, a workspace chunk or a screen: a skeleton with aria-busy (F143-AC-16), not a lone spinner. */
export function Loading() {
  return <PageSkeleton />;
}

const lazyCache = new Map<WorkspaceLoader, LazyExoticComponent<ComponentType>>();
const lazyOf = (loader: WorkspaceLoader) => {
  let c = lazyCache.get(loader);
  if (!c) {
    c = lazy(loader);
    lazyCache.set(loader, c);
  }
  return c;
};

export function WorkspaceGate({ workspace, loader }: { workspace: WorkspaceKey; loader: WorkspaceLoader }) {
  const { view, isLoading, error, refetch } = usePermissions();
  const Workspace = useMemo(() => lazyOf(loader), [loader]);
  if (isLoading) return <Loading />;
  if (error || !view) return <LoadError error={error} onRetry={() => void refetch()} />;
  if (!visibleWorkspaces(view).some((w) => w.key === workspace)) return <ForbiddenPage />;
  return (
    <Suspense fallback={<Loading />}>
      <Workspace />
    </Suspense>
  );
}

export function MenuGate({ menuKey, children }: { menuKey: MenuKey; children: JSX.Element }) {
  const { view } = usePermissions();
  if (!view) return <Loading />;
  const status = menuStatus(menuKey, view);
  if (status === 'disabled') return <FeatureDisabledPage featureKey={menuKey} />;
  if (status === 'forbidden') return <ForbiddenPage />;
  return children;
}

/** Menu keys of one workspace (`menu.<workspace>.<menu>`). */
export type WorkspaceMenuKey<W extends WorkspaceKey> = Extract<MenuKey, `menu.${W}.${string}`>;

/** Props of a menu screen: the menu label (h1) and, for workspaces A, B, D, E, the page description (F144-AC-01). */
export interface MenuScreenProps {
  title: string;
  description?: string;
}

/** Screens of a workspace: every menu key of the catalog maps to a component (missing key → compile error). */
export type MenuScreens<W extends WorkspaceKey> = Record<WorkspaceMenuKey<W>, ComponentType<MenuScreenProps>>;

/** i18n key of the page description of a menu (`pageDescription.<workspace>.<menu>`, F144). */
export const pageDescriptionKey = (menuKey: string): string => `pageDescription.${menuKey.replace(/^menu./, '')}`;

/** Default screen until a later feature attaches the real one to the menu key. */
export const placeholderScreen: ComponentType<MenuScreenProps> = MenuPlaceholder;

/**
 * Routes of a workspace chunk, generated from the catalog: index → the workspace home (F143-AC-08: `home`, or the
 * generic WorkspaceHome with shortcuts; 403 page when no menu is visible); one gated route per menu
 * (`path` from the catalog). Workspace features only attach components to menu keys (ADR-0090).
 */
export function WorkspaceRoutes<W extends WorkspaceKey>({ workspace, screens, home: Home }: { workspace: W; screens: MenuScreens<W>; home?: ComponentType }) {
  const { t, i18n } = useTranslation();
  const { view } = usePermissions();
  const ws = workspaceByKey(workspace);
  const first = view ? visibleMenus(ws, view)[0] : undefined;
  const relative = (path: string) => path.slice(ws.path.length + 1);
  return (
    <Routes>
      <Route index element={first ? Home ? <Home /> : <WorkspaceHome workspace={workspace} /> : <ForbiddenPage />} />
      {ws.menus.map((m) => {
        const Screen = (screens as Record<string, ComponentType<MenuScreenProps>>)[m.key] ?? placeholderScreen;
        const descriptionKey = pageDescriptionKey(m.key);
        return (
          <Route
            key={m.key}
            path={`${relative(m.path)}/*`}
            element={
              <MenuGate menuKey={m.key}>
                <Screen title={t(m.labelKey)} description={i18n.exists(descriptionKey) ? t(descriptionKey) : undefined} />
              </MenuGate>
            }
          />
        );
      })}
      <Route path="*" element={<NotFound />} />
    </Routes>
  );
}
