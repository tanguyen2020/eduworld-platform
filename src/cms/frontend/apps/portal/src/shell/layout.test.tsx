// F051 T028/T031/T035 at unit level — F051-AC-16, F051-AC-17, F051-AC-18, F051-AC-19 (TC-I18N-006/007, TC-UI-004):
// desktop sidebar ≥ 1280 px, drawer (☰) below, tenant controls inside the drawer below 768 px; user menu switches
// language, dark theme and compact density at once without reload; skip link + landmarks. MOCK backend harness.
// Owner 2026-11-22 (ADR-0098): language and light/dark are icon buttons in the header (not in the account dropdown);
// header and sidebar stay fixed — only the content area scrolls; the sidebar (and its drawer) wears the sider tone.
import { cleanup, configure, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { MockPortalBackend, renderPortal, setViewportWidth, stopPortals, TENANTS } from '../test/portal-harness';
import { SHELL_CLASSES } from './PortalLayout';

// whole-portal screens on a shared, throttled CPU (other agents run tests too), like liveops-mock.ts
configure({ asyncUtilTimeout: 60_000 });
vi.setConfig({ testTimeout: 600_000 });

afterEach(() => stopPortals());

async function qlcmInThDemoA() {
  window.sessionStorage.setItem('ew.portal.sessionTenantId', TENANTS.thDemoA.tenant_id);
  const r = await renderPortal({ url: '/school-lms/students', backend: new MockPortalBackend().withSession('qlcm.truong.a') });
  await screen.findByRole('heading', { level: 1, name: 'Học sinh theo khối' });
  return r;
}

describe('responsive shell (F051-AC-19)', () => {
  it('desktop ≥ 1280 px: sidebar navigation and tenant switcher in the topbar, no ☰', async () => {
    await qlcmInThDemoA();
    expect(screen.getByRole('navigation', { name: 'Menu điều hướng' })).toBeInTheDocument();
    expect(screen.getByRole('combobox', { name: 'Đơn vị làm việc' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Mở menu' })).toBeNull();
  });

  it('tablet (< 1280 px): sidebar becomes a drawer opened by ☰', async () => {
    setViewportWidth(1024);
    const { user } = await qlcmInThDemoA();
    expect(screen.queryByRole('navigation', { name: 'Menu điều hướng' })).toBeNull();
    expect(screen.getByRole('combobox', { name: 'Đơn vị làm việc' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Mở menu' }));
    const drawer = await screen.findByRole('dialog');
    expect(within(drawer).getByRole('navigation', { name: 'Menu điều hướng' })).toBeInTheDocument();
    // the drawer is the sidebar on narrow screens: same deep-blue tone and dark-themed menu (admin tokens)
    expect((drawer.closest('.ant-drawer-content') as HTMLElement).style.background).toBe('var(--ew-ops-color-sider-bg)');
    // the root menu (the groups are sub-menus, role "menu" as well)
    expect(within(drawer).getAllByRole('menu')[0]).toHaveClass('ant-menu-dark');
  });

  it('mobile (< 768 px): tenant controls move into the ☰ drawer; ☰ is a ≥ 44 px touch target', async () => {
    setViewportWidth(600);
    const { user } = await qlcmInThDemoA();
    expect(screen.queryByRole('combobox', { name: 'Đơn vị làm việc' })).toBeNull();
    const burger = screen.getByRole('button', { name: 'Mở menu' });
    expect(burger.style.minHeight).toBe('44px');
    await user.click(burger);
    const drawer = await screen.findByRole('dialog');
    expect(within(drawer).getByRole('combobox', { name: 'Đơn vị làm việc' })).toBeInTheDocument();
  });
});

describe('fixed shell (owner 2026-11-22, ADR-0098)', () => {
  it('desktop: the page does not scroll — header and sidebar stay, the sidebar and the content scroll on their own', async () => {
    await qlcmInThDemoA();
    const shell = screen.getByTestId('portal-shell');
    expect(shell).toHaveClass(...SHELL_CLASSES.root.split(' '));
    expect(SHELL_CLASSES.root).toContain('tw-overflow-hidden');
    const header = screen.getByRole('banner');
    expect(header.parentElement).toBe(shell);
    expect(header).toHaveClass(...SHELL_CLASSES.header.split(' '));
    const sider = screen.getByTestId('portal-sider');
    expect(sider).toHaveClass(...SHELL_CLASSES.sider.split(' '));
    expect(SHELL_CLASSES.sider).toContain('tw-overflow-y-auto');
    const main = screen.getByRole('main');
    expect(main).toHaveClass(...SHELL_CLASSES.content.split(' '));
    expect(SHELL_CLASSES.content.split(' ')).toContain('tw-overflow-auto');
    // the sidebar menu uses the dark Menu theme, coloured by the admin tokens ops.color.sider.* (no raw values)
    expect(within(screen.getByRole('navigation', { name: 'Menu điều hướng' })).getAllByRole('menu')[0]).toHaveClass('ant-menu-dark');
  });

  it('phone: still no page scroll, no sidebar, header toggles stay ≥ 44 px touch targets', async () => {
    setViewportWidth(390);
    await qlcmInThDemoA();
    expect(screen.getByTestId('portal-shell')).toHaveClass('tw-h-dvh', 'tw-overflow-hidden');
    expect(screen.queryByTestId('portal-sider')).toBeNull();
    expect(screen.getByTestId('locale-toggle').style.minHeight).toBe('44px');
    expect(screen.getByTestId('theme-toggle').style.minHeight).toBe('44px');
  });
});

describe('user menu and accessibility (F051-AC-16, F051-AC-17, F051-AC-18)', () => {
  it('header icon buttons switch language and light/dark at once, without reload, and persist them', async () => {
    const { user } = await qlcmInThDemoA();
    await user.click(screen.getByRole('button', { name: 'Chuyển sang giao diện tối' }));
    await waitFor(() => expect(document.querySelector('.ew-ops-root')).toHaveAttribute('data-theme', 'dark'));
    expect(screen.getByRole('button', { name: 'Chuyển sang giao diện sáng' })).toBeInTheDocument();
    const lang = screen.getByRole('button', { name: 'Ngôn ngữ VI — chuyển sang English' });
    expect(lang).toHaveTextContent('VI');
    await user.click(lang);
    expect(await screen.findByRole('heading', { level: 1, name: 'Students by grade' })).toBeInTheDocument();
    const back = screen.getByRole('button', { name: 'Language EN — switch to Tiếng Việt' });
    expect(back).toHaveTextContent('EN');
    await waitFor(() => expect(document.documentElement.lang).toBe('en-US'));
    expect(JSON.parse(window.localStorage.getItem('ew.portal.prefs') ?? '{}')).toMatchObject({ theme: 'dark', locale: 'en-US' });
    // keyboard: Enter on the focused toggle switches back
    back.focus();
    await user.keyboard('{Enter}');
    expect(await screen.findByRole('heading', { level: 1, name: 'Học sinh theo khối' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Chuyển sang giao diện sáng' }));
    await waitFor(() => expect(document.querySelector('.ew-ops-root')).toHaveAttribute('data-theme', 'light'));
    expect(JSON.parse(window.localStorage.getItem('ew.portal.prefs') ?? '{}')).toMatchObject({ theme: 'light', locale: 'vi-VN' });
  });

  it('account dropdown keeps the user name, compact density and sign out — no language or theme control', async () => {
    const { user } = await qlcmInThDemoA();
    await user.click(screen.getByRole('button', { name: /^Tài khoản/ }));
    const compact = await screen.findByRole('switch', { name: 'Mật độ gọn' });
    const popup = compact.closest('.ant-popover') as HTMLElement;
    expect(within(popup).getByRole('button', { name: 'Đăng xuất' })).toBeInTheDocument();
    expect(within(popup).queryByRole('combobox')).toBeNull();
    expect(within(popup).queryByRole('radiogroup')).toBeNull();
    expect(within(popup).queryByText('Tối')).toBeNull();
    expect(within(popup).queryByText('English')).toBeNull();
    // comfortable density is the default (DESIGN_SYSTEM §4.1); the switch turns compact on as an explicit choice
    expect(document.querySelector('.ew-ops-root')).toHaveAttribute('data-density', 'default');
    await user.click(compact);
    await waitFor(() => expect(document.querySelector('.ew-ops-root')).toHaveAttribute('data-density', 'compact'));
    expect(JSON.parse(window.localStorage.getItem('ew.portal.prefs') ?? '{}')).toMatchObject({ density: 'compact', densityChosen: true });
  });

  it('skip link to the main landmark, labelled navigation, breadcrumb', async () => {
    await qlcmInThDemoA();
    const skip = screen.getByRole('link', { name: 'Bỏ qua đến nội dung chính' });
    expect(skip).toHaveAttribute('href', '#ew-main');
    expect(screen.getByRole('main')).toHaveAttribute('id', 'ew-main');
    expect(screen.getAllByText('Quản lý trường và học tập').length).toBeGreaterThan(0);
  });
});

// F143 T007 — F143-AC-01, F143-AC-03, F143-AC-06 (TC-CMS-MENU-06, TC-UI-006): grouped sidebar with icons and "Trang chủ",
// icon rail remembered, topbar quick search + help (shortcuts), workspace switcher with descriptions, breadcrumb.
describe('SaaS shell (F143)', () => {
  it('F143-AC-01 sidebar: "Trang chủ" then collapsible groups holding only the visible menus', async () => {
    const { user } = await qlcmInThDemoA();
    const nav = screen.getByRole('navigation', { name: 'Menu điều hướng' });
    expect(within(nav).getByRole('link', { name: 'Trang chủ' })).toHaveAttribute('href', '/school-lms');
    for (const g of ['Tổng quan', 'Trường & học sinh', 'Giao bài & hoạt động', 'Thiết lập']) expect(within(nav).getByText(g)).toBeInTheDocument();
    expect(within(nav).getByRole('link', { name: 'Học sinh theo khối' })).toBeInTheDocument();
    // group titles keep the sidebar text colour (antd's dark menu would paint the selected group's title in the
    // selected-tile text colour = the sidebar colour, an invisible title)
    expect(within(nav).getByText('Trường & học sinh')).toHaveStyle({ color: 'var(--ew-ops-color-sider-text-default)' });
    // a group closes and opens again
    await user.click(within(nav).getByText('Trường & học sinh'));
    await waitFor(() => expect(within(nav).queryByRole('link', { name: 'Học sinh theo khối' })).toBeNull());
    await user.click(within(nav).getByText('Trường & học sinh'));
    expect(await within(nav).findByRole('link', { name: 'Học sinh theo khối' })).toBeInTheDocument();
  });

  it('F144 review fix: a long group label shrinks and ends in "…" (full name in a tooltip) before the expand arrow', async () => {
    await qlcmInThDemoA();
    const nav = screen.getByRole('navigation', { name: 'Menu điều hướng' });
    const label = within(nav).getByText('Giao bài & hoạt động');
    expect(label).toHaveAttribute('title', 'Giao bài & hoạt động');
    expect(label).toHaveStyle({ flex: '1 1 auto', minWidth: '0', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' });
    // a gap (token) between the label and the arrow
    expect(label.style.marginInlineEnd).toBe('var(--ew-ops-size-space-4)');
  });

  it('F143-AC-01 accordion: only the group of the current page is open; a group opened by hand stays open after a reload', async () => {
    const { user } = await qlcmInThDemoA();
    const nav = screen.getByRole('navigation', { name: 'Menu điều hướng' });
    // another group is closed: its menu is in the page (catalog) but hidden
    expect(within(nav).queryByRole('link', { name: 'Bài tập, đề, bài chẩn đoán' })).toBeNull();
    expect(within(nav).getByRole('link', { name: 'Bài tập, đề, bài chẩn đoán', hidden: true })).toBeInTheDocument();
    await user.click(within(nav).getByText('Giao bài & hoạt động'));
    expect(await within(nav).findByRole('link', { name: 'Bài tập, đề, bài chẩn đoán' })).toBeInTheDocument();
    // reload: the viewer's toggle is kept in localStorage (per viewer and workspace)
    const kept = Object.entries({ ...window.localStorage }).filter(([k]) => k.startsWith('ew.portal.nav.'));
    expect(kept).toHaveLength(1);
    expect(JSON.parse(kept[0]![1] as string)).toMatchObject({ 'school_lms.teaching': true });
    stopPortals();
    cleanup();
    window.localStorage.setItem(kept[0]![0], kept[0]![1] as string);
    await qlcmInThDemoA();
    expect(await within(screen.getByRole('navigation', { name: 'Menu điều hướng' })).findByRole('link', { name: 'Bài tập, đề, bài chẩn đoán' })).toBeInTheDocument();
  });

  it('F143-AC-03 the icon rail is remembered in the preferences', async () => {
    const { user } = await qlcmInThDemoA();
    await user.click(screen.getByTestId('sider-toggle'));
    await waitFor(() => expect(JSON.parse(window.localStorage.getItem('ew.portal.prefs') ?? '{}')).toMatchObject({ siderCollapsed: true }));
    expect(screen.getByRole('button', { name: 'Mở rộng menu' })).toBeInTheDocument();
    expect(within(screen.getByRole('navigation', { name: 'Menu điều hướng' })).getAllByRole('menu', { hidden: true })[0]).toHaveClass('ant-menu-inline-collapsed');
  });

  it('F143-AC-06 topbar: quick search, help with the shortcuts dialog, breadcrumb back to the workspace home', async () => {
    const { user } = await qlcmInThDemoA();
    expect(screen.getByTestId('search-open')).toHaveTextContent('Tìm nhanh');
    await user.click(screen.getByRole('button', { name: 'Trợ giúp' }));
    await user.click(await screen.findByText('Phím tắt'));
    const dialog = await screen.findByRole('dialog', { name: 'Phím tắt' });
    expect(within(dialog).getByText('Mở Tìm nhanh')).toBeInTheDocument();
    const crumbs = screen.getByRole('navigation', { name: 'Đường dẫn trang' });
    expect(within(crumbs).getByRole('link', { name: 'Quản lý trường và học tập' })).toHaveAttribute('href', '/school-lms');
  });

  it('F143-AC-07 below 1280 px the account button is icon-only with an accessible name', async () => {
    setViewportWidth(1024);
    await qlcmInThDemoA();
    const account = screen.getByRole('button', { name: /^Tài khoản/ });
    expect(account).not.toHaveTextContent('Quản lý chuyên môn');
  });
});
