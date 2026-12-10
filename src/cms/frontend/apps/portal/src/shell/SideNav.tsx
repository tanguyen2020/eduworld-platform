// Sidebar navigation (F143 T009, F143-AC-01/03, ADMIN_PORTAL §1.3): "Trang chủ" of the workspace, then the visible menus
// of the catalog in collapsible groups with icons (navigation.ts). Accordion: only the group of the current page is
// open, plus the groups the viewer toggled by hand (remembered, navGroups.ts); a label too long for the sidebar ends in
// "…" with the full name in a tooltip. Collapsed (icon rail, desktop only), a group opens as a pop-up menu — still
// reachable with the keyboard. Hiding is a display convenience only (AGENTS R20). No logic here.
import { DownOutlined, HomeOutlined } from '@ant-design/icons';
import { ConfigProvider, Menu, type MenuProps } from 'antd';
import { useEffect, useMemo, useState, type CSSProperties } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, useLocation } from 'react-router-dom';
import type { WorkspaceDef } from '../generated/menu-catalog';
import { menuForPath } from '../permissions/menuRegistry';
import { usePermissions } from '../permissions/usePermissions';
import { useSession } from '../session/SessionProvider';
import { SafetyNotificationsBadge } from './banners/SafetyNotificationsBadge';
import { openGroups, readGroupToggles, withToggled, writeGroupToggles, type GroupToggles } from './navGroups';
import { navTree } from './navigation';

export const HOME_KEY = 'home';

/**
 * Colour of a group title (label, icon, arrow). antd's dark menu paints the title of the group holding the selected
 * item with `darkItemSelectedColor` — the text colour meant for the light selected tile — which is the sidebar colour
 * itself (invisible title). The group title keeps the normal sidebar text colour instead (token, AGENTS R32).
 */
const GROUP_TITLE: CSSProperties = { color: 'var(--ew-ops-color-sider-text-default)' };

/**
 * Label of a group title: antd lays it out as a flex item that never shrinks, so a long label ("Tiến trình & phần
 * thưởng" at 1280 px) ran into the expand arrow. It shrinks instead, ends in "…" (full name in the native tooltip) and
 * keeps a gap (token) before the arrow (F144 review fix).
 */
const GROUP_LABEL: CSSProperties = {
  ...GROUP_TITLE,
  flex: '1 1 auto',
  minWidth: 0,
  overflow: 'hidden',
  textOverflow: 'ellipsis',
  whiteSpace: 'nowrap',
  marginInlineEnd: 'var(--ew-ops-size-space-4)',
};

/** `touchTarget`: minimum item height in px of the drawer below desktop (ADMIN_PORTAL §1.5, F051-AC-19: touch targets ≥ `ops.touch-target.min`). */
export function SideNav({ workspace, collapsed = false, onNavigate, touchTarget }: { workspace: WorkspaceDef; collapsed?: boolean; onNavigate?: () => void; touchTarget?: number }) {
  const { t } = useTranslation();
  const { view } = usePermissions();
  const location = useLocation();
  const tree = useMemo(() => (view ? navTree(workspace, view) : []), [workspace, view]);
  const { userKey } = useSession();
  const [toggles, setToggles] = useState<GroupToggles>(() => readGroupToggles(userKey, workspace.key));
  useEffect(() => setToggles(readGroupToggles(userKey, workspace.key)), [userKey, workspace.key]);
  const selected = menuForPath(location.pathname);
  const currentGroup = tree.find((g) => g.menus.some((m) => m.key === selected?.key))?.key;
  const atHome = location.pathname === workspace.path || location.pathname === `${workspace.path}/`;
  const items: MenuProps['items'] = [
    {
      key: HOME_KEY,
      icon: <HomeOutlined aria-hidden />,
      label: (
        <Link to={workspace.path} onClick={onNavigate}>
          {t('shell.nav.home')}
        </Link>
      ),
    },
    ...tree.map((g) => ({
      key: g.key,
      icon: <g.icon aria-hidden style={GROUP_TITLE} />,
      label: (
        <span title={t(g.labelKey)} style={GROUP_LABEL}>
          {t(g.labelKey)}
        </span>
      ),
      children: g.menus.map((m) => ({
        key: m.key,
        label: (
          <Link to={m.path} onClick={onNavigate} style={{ display: 'flex', alignItems: 'center', minWidth: 0 }}>
            {/* CSS ellipsis + native tooltip: cheap enough for every item of every group (no measuring per render) */}
            <span title={t(m.labelKey)} style={{ minWidth: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
              {t(m.labelKey)}
            </span>
            {m.key === 'menu.school_lms.safety_notifications' ? <SafetyNotificationsBadge /> : null}
          </Link>
        ),
      })),
    })),
  ];
  const groupKeys = tree.map((g) => g.key);
  const openKeys = openGroups(groupKeys, currentGroup, toggles);
  const onOpenChange = (keys: string[]) => {
    const next = withToggled(openKeys, keys, toggles);
    setToggles(next);
    writeGroupToggles(userKey, workspace.key, next);
  };
  return (
    <nav aria-label={t('shell.layout.navigation')}>
      <ConfigProvider theme={touchTarget ? { components: { Menu: { itemHeight: touchTarget } } } : undefined}>
        <Menu
          mode="inline"
          theme="dark"
          inlineIndent={20}
          inlineCollapsed={collapsed}
          style={{ borderInlineEnd: 'none' }}
          selectedKeys={atHome ? [HOME_KEY] : selected ? [selected.key] : []}
          // collapsed: antd manages the pop-up groups itself (passing every key would open them all)
          {...(collapsed
            ? {}
            : {
                openKeys,
                onOpenChange,
              })}
          // the links of a closed group stay in the page (hidden): a menu never vanishes from the DOM because its group is closed
          forceSubMenuRender
          expandIcon={({ isOpen }) => (
            <DownOutlined
              aria-hidden
              style={{
                ...GROUP_TITLE,
                position: 'absolute',
                top: '50%',
                insetInlineEnd: 'var(--ew-ops-size-space-16)',
                fontSize: 'var(--ew-ops-size-font-13)',
                transform: isOpen ? 'translateY(-50%) rotate(180deg)' : 'translateY(-50%)',
              }}
            />
          )}
          items={items}
        />
      </ConfigProvider>
    </nav>
  );
}
