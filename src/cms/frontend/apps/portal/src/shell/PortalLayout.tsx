// PortalLayout (F051 T031, T035, F051-AC-09/16/17/18/19, ADMIN_PORTAL §1.3, §1.5): topbar (product, workspace
// switcher, working tenant or System Admin tenant filter, user menu), banner slot, sidebar of the current workspace
// built from the generated catalog filtered by getMyPermissions, breadcrumb, main content. Desktop ≥ 1280 px: fixed
// sidebar; < 1280 px: sidebar in a drawer (☰); < 768 px: tenant controls move into the drawer too; touch targets
// ≥ 44 px below desktop. Skip link, landmarks and labels for keyboard/screen readers. No business logic (AGENTS R1).
// Look of direction B "Sổ tay giáo viên" (DESIGN_SYSTEM §4.2, owner 2026-11-21): topbar and sidebar on the container
// colour with a 1 px subtle border, brand mark next to the product name, roomier content area — tokens only.
// Owner 2026-11-22 (ADR-0098): deep brand-blue sidebar (Menu theme="dark" + admin tokens ops.color.sider.*), fixed
// header and sidebar — only the content area scrolls (Tailwind utility classes mapped to the admin tokens) — and
// language / light-dark as icon buttons in the header (no longer in the account dropdown).
// F143 (SaaS UX pass, ADMIN_PORTAL §1.3): sidebar in collapsible groups with icons + "Trang chủ" (SideNav), desktop icon
// rail (preference siderCollapsed), workspace switcher with icons and descriptions, "Tìm nhanh" (Ctrl+K) and a help menu
// in the topbar, which stays on one row from 768 px (the account button is icon-only below 1280 px).
import { CloseOutlined, MenuFoldOutlined, MenuOutlined, MenuUnfoldOutlined, SearchOutlined, UserOutlined } from '@ant-design/icons';
import { SearchSelect, shellMetrics } from '@eduworld/ops-ui';
import { Breadcrumb, Button, Drawer, Flex, Layout, Popover, Switch, Typography, theme } from 'antd';
import type { CSSProperties } from 'react';
import { useCallback, useEffect, useState, type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, Navigate, Outlet, useLocation, useNavigate } from 'react-router-dom';
import { usePreferences } from '../app/PreferencesProvider';
import type { WorkspaceDef } from '../generated/menu-catalog';
import { menuForPath, visibleWorkspaces, workspaceForPath } from '../permissions/menuRegistry';
import { Loading } from '../permissions/RequirePermission';
import { usePermissions } from '../permissions/usePermissions';
import { INTERNAL_WORKSPACES } from '../permissions/workspaceRegistry';
import { useSession } from '../session/SessionProvider';
import { useMe } from '../shared/api/hooks/useMe';
import { readItem, STORAGE_KEYS, writeItem } from '../shared/storage';
import { CommandPalette, usePaletteShortcut } from './CommandPalette';
import { HelpMenu } from './HelpMenu';
import { setOnboardingHidden } from './home/onboarding';
import { WORKSPACE_ICONS, workspaceDescriptionKey } from './navigation';
import { LoadError } from './ProblemMessage';
import { SideNav } from './SideNav';
import { NoAccessPage, VpnRequiredNotice } from './StatusPages';
import { LocaleToggle, ThemeToggle } from './PreferenceToggles';
import { TenantFilter, TenantSwitcher } from './TenantControls';
import { useMediaQuery } from './useMediaQuery';
import { useModerationDisabledBanner } from './banners/ModerationDisabledBanner';
import './shell.css';

/**
 * ADMIN_PORTAL §1.5: desktop layout from admin token `ops.breakpoint.desktop`; touch targets ≥ `ops.touch-target.min`
 * below it (F005 T034). Media queries cannot read CSS variables, so both come from the generated px numbers.
 */
export const DESKTOP_MIN_WIDTH_PX = shellMetrics.breakpointDesktop;
export const TOUCH_TARGET_PX = shellMetrics.touchTargetMin;
export const MAIN_ID = 'ew-main';

/**
 * Shell layout classes (Tailwind, ADR-0098): the page itself never scrolls — header (and banner) stay on top, the
 * sidebar scrolls on its own and only the content area scrolls (a too-wide table scrolls inside it), so no horizontal
 * page scroll on a phone. Exported for the layout test.
 */
export const SHELL_CLASSES = {
  root: 'tw-h-dvh tw-overflow-hidden',
  header: 'tw-z-10 tw-shrink-0',
  body: 'tw-min-h-0',
  sider: 'tw-overflow-y-auto tw-overflow-x-hidden',
  content: 'tw-min-w-0 tw-overflow-auto',
} as const;

/** Sidebar widths (admin tokens ops.size.layout.sider-*, F143): full menu and icon rail. */
const SIDER_WIDTH = { expanded: 'var(--ew-layout-sider-expanded)', collapsed: 'var(--ew-layout-sider-collapsed)' } as const;

/** Sidebar tone (admin tokens ops.color.sider.*): the mobile drawer is the sidebar, so it wears the same colours. */
const SIDER_SURFACE: CSSProperties = { background: 'var(--ew-ops-color-sider-bg)', color: 'var(--ew-ops-color-sider-text-default)' };

/** Square brand mark (notebook) in the primary colour; decorative, the product name follows as text. */
export function BrandMark() {
  const { token } = theme.useToken();
  return (
    <span
      aria-hidden="true"
      data-testid="brand-mark"
      style={{
        display: 'inline-flex',
        alignItems: 'center',
        justifyContent: 'center',
        flex: 'none',
        width: token.controlHeight,
        height: token.controlHeight,
        borderRadius: token.borderRadius,
        background: token.colorPrimary,
      }}
    >
      <svg width={token.sizeMD} height={token.sizeMD} viewBox="0 0 24 24" fill="none" stroke={token.colorTextLightSolid} strokeWidth={2} strokeLinecap="round" strokeLinejoin="round">
        <path d="M4 19.5V5a2 2 0 0 1 2-2h13v16H6a2 2 0 0 0-2 2" />
        <path d="M8 7h7M8 11h5" />
      </svg>
    </span>
  );
}

/** Banner slot (ADMIN_PORTAL §1.3): visible on every breakpoint; F122 adds "Đang tắt kiểm duyệt" here. */
export function BannerSlot({ children }: { children?: ReactNode }) {
  const { t } = useTranslation();
  if (!children) return null;
  return (
    <section aria-label={t('shell.layout.banner')} data-testid="banner-slot">
      {children}
    </section>
  );
}

export function WorkspaceSwitcher({ workspaces, current }: { workspaces: WorkspaceDef[]; current?: WorkspaceDef }) {
  const { t } = useTranslation();
  const { token } = theme.useToken();
  const navigate = useNavigate();
  const { userKey } = useSession();
  return (
    <SearchSelect<string>
      aria-label={t('shell.layout.workspace')}
      value={current?.key}
      placeholder={t('shell.layout.workspace')}
      popupMatchSelectWidth={token.screenXS}
      onChange={(key) => {
        const ws = workspaces.find((w) => w.key === key);
        if (!ws) return;
        if (userKey) writeItem('local', STORAGE_KEYS.lastWorkspace(userKey), ws.key);
        navigate(ws.path);
      }}
      options={workspaces.map((w) => ({ value: w.key, label: t(w.labelKey), searchText: `${t(w.labelKey)} ${t(workspaceDescriptionKey(w.key))}` }))}
      labelRender={({ value, label }) => {
        const Icon = WORKSPACE_ICONS[value as WorkspaceDef['key']];
        return (
          <Flex align="center" gap="small">
            {Icon ? <Icon aria-hidden /> : null}
            <span>{label}</span>
          </Flex>
        );
      }}
      optionRender={(o) => {
        const Icon = WORKSPACE_ICONS[o.value as WorkspaceDef['key']];
        return (
          <Flex align="start" gap="small" style={{ paddingBlock: token.paddingXXS }}>
            {Icon ? <Icon aria-hidden style={{ marginBlockStart: token.marginXXS }} /> : null}
            <Flex vertical>
              <Typography.Text strong>{o.label}</Typography.Text>
              <Typography.Text type="secondary">{t(workspaceDescriptionKey(o.value as WorkspaceDef['key']))}</Typography.Text>
            </Flex>
          </Flex>
        );
      }}
    />
  );
}

/** User menu (ADMIN_PORTAL §1.3): user name, compact density, sign out — applied without reload (AC-17). */
export function UserMenu({ iconOnly = false }: { iconOnly?: boolean }) {
  const { t } = useTranslation();
  const session = useSession();
  const navigate = useNavigate();
  const me = useMe();
  const { preferences, update } = usePreferences();
  const [open, setOpen] = useState(false);
  const name = me.data?.display_name ?? t('shell.userMenu.label');
  const content = (
    <Flex vertical gap="middle">
      <Typography.Text strong>{name}</Typography.Text>
      <Flex gap="small" align="center" justify="space-between">
        <span id="ew-compact-label">{t('shell.userMenu.compact')}</span>
        <Switch aria-labelledby="ew-compact-label" checked={preferences.density === 'compact'} onChange={(c) => update({ density: c ? 'compact' : 'default', densityChosen: true })} />
      </Flex>
      <Button
        danger
        onClick={async () => {
          setOpen(false);
          await session.logout();
          navigate('/login', { replace: true });
        }}
      >
        {t('shell.userMenu.logout')}
      </Button>
    </Flex>
  );
  return (
    <Popover content={content} trigger="click" open={open} onOpenChange={setOpen} placement="bottomRight">
      {/* the accessible name holds the visible name (WCAG 2.5.3 label in name, axe label-content-name-mismatch) */}
      <Button icon={<UserOutlined />} aria-label={me.data?.display_name ? t('shell.userMenu.labelWithName', { name }) : t('shell.userMenu.label')} aria-expanded={open}>
        {iconOnly ? null : name}
      </Button>
    </Popover>
  );
}

/** `/` → last workspace of this user (if still visible) or the first visible one. */
export function HomeRedirect() {
  const { view } = usePermissions();
  const { userKey } = useSession();
  if (!view) return <Loading />;
  const list = visibleWorkspaces(view);
  const last = userKey ? readItem('local', STORAGE_KEYS.lastWorkspace(userKey)) : null;
  const target = list.find((w) => w.key === last) ?? list[0];
  return target ? <Navigate to={target.path} replace /> : null;
}

export function PortalLayout() {
  const { t } = useTranslation();
  const { token } = theme.useToken();
  const session = useSession();
  const navigate = useNavigate();
  const location = useLocation();
  const { view, isLoading, error, refetch } = usePermissions();
  const desktop = useMediaQuery(`(min-width: ${DESKTOP_MIN_WIDTH_PX}px)`);
  const mobile = !useMediaQuery(`(min-width: ${token.screenMD}px)`);
  const [drawer, setDrawer] = useState(false);
  const [palette, setPalette] = useState(false);
  const openPalette = useCallback(() => setPalette(true), []);
  usePaletteShortcut(openPalette);
  const { preferences, update } = usePreferences();
  const collapsed = !!preferences.siderCollapsed;
  const workspace = workspaceForPath(location.pathname);
  const current = workspace?.key;
  const { dismissVpn } = session;
  // F122-AC-13: "Đang tắt kiểm duyệt" banner on every screen while a moderation step is off
  const moderationBanner = useModerationDisabledBanner();

  useEffect(() => setDrawer(false), [location.pathname]);
  // the VPN notice belongs to the internal workspaces only (F051-AC-14)
  useEffect(() => {
    if (current && !INTERNAL_WORKSPACES.includes(current)) dismissVpn();
  }, [current, dismissVpn]);

  if (isLoading) return <Loading />;
  if (error || !view) return <LoadError error={error} onRetry={() => void refetch()} />;
  const workspaces = visibleWorkspaces(view);
  if (workspaces.length === 0) {
    return <NoAccessPage reason="no_role" onLogout={() => void session.logout().then(() => navigate('/login', { replace: true }))} />;
  }
  const menu = menuForPath(location.pathname);
  const touch = desktop ? undefined : { minHeight: TOUCH_TARGET_PX, minWidth: TOUCH_TARGET_PX };
  const tenantControls = (
    <>
      <TenantSwitcher workspace={workspace} />
      <TenantFilter />
    </>
  );
  const vpn = session.vpnRequired && !!current && INTERNAL_WORKSPACES.includes(current);

  return (
    <Layout className={SHELL_CLASSES.root} data-testid="portal-shell">
      <a href={`#${MAIN_ID}`} className="ew-skip-link">
        {t('shell.layout.skipToContent')}
      </a>
      <Layout.Header
        className={SHELL_CLASSES.header}
        style={{
          background: token.colorBgContainer,
          borderBottom: `${token.lineWidth}px ${token.lineType} ${token.colorBorderSecondary}`,
          paddingInline: token.paddingLG,
          paddingBlock: token.paddingSM,
          height: 'auto',
          lineHeight: 'normal',
        }}
      >
        <Flex align="center" gap="middle" wrap={mobile} justify="space-between">
          <Flex align="center" gap="middle" wrap={mobile} style={{ minWidth: 0 }}>
            {!desktop ? <Button icon={<MenuOutlined />} aria-label={t('shell.layout.openMenu')} onClick={() => setDrawer(true)} style={touch} /> : null}
            <Flex align="center" gap="small">
              <BrandMark />
              {/* below 1280 px the mark alone keeps the topbar on one row (F143-AC-07); the name stays in the title */}
              {desktop ? (
                <Typography.Text strong style={{ fontSize: token.fontSizeLG, whiteSpace: 'nowrap' }}>
                  {t('app.shortTitle')}
                </Typography.Text>
              ) : null}
            </Flex>
            <WorkspaceSwitcher workspaces={workspaces} current={workspace} />
            {!mobile ? tenantControls : null}
          </Flex>
          <Flex align="center" gap="small" style={{ flex: 'none' }}>
            <Button icon={<SearchOutlined />} onClick={openPalette} aria-keyshortcuts="Control+K Meta+K" style={touch} data-testid="search-open" {...(desktop ? {} : { 'aria-label': t('shell.search.button') })}>
              {desktop ? (
                <>
                  {t('shell.search.button')}
                  <Typography.Text keyboard type="secondary">
                    {t('shell.search.shortcutHint')}
                  </Typography.Text>
                </>
              ) : null}
            </Button>
            <HelpMenu
              onSearch={openPalette}
              onGettingStarted={
                workspace
                  ? () => {
                      setOnboardingHidden(session.userKey, workspace.key, false);
                      navigate(workspace.path);
                    }
                  : undefined
              }
              style={touch}
            />
            <LocaleToggle style={touch} />
            <ThemeToggle style={touch} />
            <UserMenu iconOnly={!desktop} />
          </Flex>
        </Flex>
      </Layout.Header>
      <BannerSlot>{vpn || moderationBanner ? <>{vpn ? <VpnRequiredNotice onClose={dismissVpn} /> : null}{moderationBanner}</> : null}</BannerSlot>
      <Layout className={SHELL_CLASSES.body} hasSider={desktop && !!workspace}>
        {desktop && workspace ? (
          <Layout.Sider
            width={SIDER_WIDTH.expanded}
            collapsedWidth={SIDER_WIDTH.collapsed}
            collapsed={collapsed}
            trigger={null}
            className={SHELL_CLASSES.sider}
            style={{ paddingBlock: token.paddingXS }}
            data-testid="portal-sider"
          >
            <Flex vertical justify="space-between" style={{ minHeight: '100%' }}>
              <SideNav workspace={workspace} collapsed={collapsed} />
              <Button
                type="text"
                icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
                onClick={() => update({ siderCollapsed: !collapsed })}
                aria-label={collapsed ? t('shell.nav.expand') : t('shell.nav.collapse')}
                data-testid="sider-toggle"
                style={{ color: SIDER_SURFACE.color, marginInline: token.marginXS, marginBlockStart: token.marginSM, justifyContent: collapsed ? 'center' : 'flex-start' }}
              >
                {collapsed ? null : t('shell.nav.collapse')}
              </Button>
            </Flex>
          </Layout.Sider>
        ) : null}
        <Drawer
          open={!desktop && drawer}
          onClose={() => setDrawer(false)}
          placement="left"
          title={<span style={{ color: SIDER_SURFACE.color }}>{workspace ? t(workspace.labelKey) : t('app.shortTitle')}</span>}
          closeIcon={<CloseOutlined style={{ color: SIDER_SURFACE.color }} />}
          styles={{ content: SIDER_SURFACE, header: { ...SIDER_SURFACE, borderBottomColor: 'var(--ew-ops-color-sider-hover-bg)' } }}
        >
          <Flex vertical gap="middle">
            {mobile ? tenantControls : null}
            {workspace ? <SideNav workspace={workspace} onNavigate={() => setDrawer(false)} touchTarget={TOUCH_TARGET_PX} /> : null}
          </Flex>
        </Drawer>
        <Layout.Content id={MAIN_ID} tabIndex={-1} className={SHELL_CLASSES.content} style={{ padding: desktop ? token.paddingXL : token.paddingMD }} data-testid="portal-content">
          <Breadcrumb
            aria-label={t('shell.layout.breadcrumb')}
            items={[...(workspace ? [{ title: <Link to={workspace.path}>{t(workspace.labelKey)}</Link> }] : []), ...(menu ? [{ title: t(menu.labelKey) }] : [])]}
          />
          <div style={{ marginTop: token.marginMD }}>
            <Outlet />
          </div>
        </Layout.Content>
      </Layout>
      <CommandPalette open={palette} onClose={() => setPalette(false)} />
    </Layout>
  );
}
