// Navigation groups of the sidebar (F143 T008, F143-AC-01/02, ADMIN_PORTAL §1.3): PRESENTATION only — which group and
// icon a menu of the generated catalog (ADR-0090) shows under. The catalog stays the only source of menus, paths and
// permissions; every catalog menu must sit in exactly one group (navigation.test.ts fails otherwise). No business logic.
import {
  AlertOutlined,
  ApartmentOutlined,
  AppstoreOutlined,
  BankOutlined,
  BarChartOutlined,
  BookOutlined,
  CalendarOutlined,
  ClusterOutlined,
  ControlOutlined,
  DashboardOutlined,
  EditOutlined,
  FileDoneOutlined,
  FolderOpenOutlined,
  FundOutlined,
  GlobalOutlined,
  HistoryOutlined,
  LineChartOutlined,
  ReadOutlined,
  RocketOutlined,
  SafetyCertificateOutlined,
  SafetyOutlined,
  SettingOutlined,
  TeamOutlined,
  TrophyOutlined,
  UserOutlined,
} from '@ant-design/icons';
import type { ComponentType, CSSProperties } from 'react';
import { WORKSPACE_CATALOG, type MenuDef, type MenuKey, type WorkspaceDef, type WorkspaceKey } from '../generated/menu-catalog';
import { visibleMenus, type PermissionView } from '../permissions/menuRegistry';

type Icon = ComponentType<{ 'aria-hidden'?: boolean | 'true' | 'false'; style?: CSSProperties }>;

export interface NavGroupDef {
  /** `<workspace>.<group>`; label at `shell.nav.group.<workspace>.<group>`. */
  readonly key: string;
  readonly icon: Icon;
  readonly menus: readonly MenuKey[];
}

/** Icon of each workspace (switcher, home, command palette). */
export const WORKSPACE_ICONS: Record<WorkspaceKey, Icon> = {
  school_lms: BankOutlined,
  content_studio: EditOutlined,
  game_ops: RocketOutlined,
  live_ops: FundOutlined,
  platform_admin: ClusterOutlined,
};

/** Groups per workspace, in display order (table of ADMIN_PORTAL §1.3). */
export const NAV_GROUPS: Record<WorkspaceKey, readonly NavGroupDef[]> = {
  school_lms: [
    { key: 'school_lms.overview', icon: DashboardOutlined, menus: ['menu.school_lms.school_dashboard', 'menu.school_lms.results', 'menu.school_lms.reports'] },
    { key: 'school_lms.people', icon: TeamOutlined, menus: ['menu.school_lms.schools', 'menu.school_lms.students', 'menu.school_lms.sis_sync', 'menu.school_lms.student_activity'] },
    {
      key: 'school_lms.teaching',
      icon: ReadOutlined,
      menus: ['menu.school_lms.assignments', 'menu.school_lms.game_activities', 'menu.school_lms.challenges', 'menu.school_lms.school_events'],
    },
    { key: 'school_lms.safety', icon: SafetyCertificateOutlined, menus: ['menu.school_lms.safety_notifications', 'menu.school_lms.chat_safety', 'menu.school_lms.clubs'] },
    {
      key: 'school_lms.setup',
      icon: SettingOutlined,
      menus: ['menu.school_lms.access_control', 'menu.school_lms.installers', 'menu.school_lms.settings', 'menu.school_lms.trash', 'menu.school_lms.audit_logs'],
    },
  ],
  content_studio: [
    {
      key: 'content_studio.content',
      icon: BookOutlined,
      menus: ['menu.content_studio.curriculum', 'menu.content_studio.lessons', 'menu.content_studio.activities', 'menu.content_studio.simulations'],
    },
    {
      key: 'content_studio.assessment',
      icon: FileDoneOutlined,
      menus: ['menu.content_studio.question_bank', 'menu.content_studio.question_sets', 'menu.content_studio.assessments', 'menu.content_studio.regrade'],
    },
    { key: 'content_studio.library', icon: FolderOpenOutlined, menus: ['menu.content_studio.media', 'menu.content_studio.reviews'] },
  ],
  game_ops: [
    { key: 'game_ops.overview', icon: DashboardOutlined, menus: ['menu.game_ops.dashboard', 'menu.game_ops.review'] },
    {
      key: 'game_ops.world',
      icon: GlobalOutlined,
      menus: ['menu.game_ops.world', 'menu.game_ops.npcs', 'menu.game_ops.quests', 'menu.game_ops.minigames', 'menu.game_ops.challenges', 'menu.game_ops.bosses'],
    },
    {
      key: 'game_ops.economy',
      icon: TrophyOutlined,
      menus: ['menu.game_ops.progression', 'menu.game_ops.achievements', 'menu.game_ops.items', 'menu.game_ops.shop', 'menu.game_ops.rewards'],
    },
    { key: 'game_ops.live', icon: CalendarOutlined, menus: ['menu.game_ops.events', 'menu.game_ops.competition', 'menu.game_ops.integrity'] },
    { key: 'game_ops.assets', icon: AppstoreOutlined, menus: ['menu.game_ops.chat_assets', 'menu.game_ops.media', 'menu.game_ops.translations'] },
    { key: 'game_ops.players', icon: UserOutlined, menus: ['menu.game_ops.players', 'menu.game_ops.parties'] },
  ],
  live_ops: [
    { key: 'live_ops.monitor', icon: LineChartOutlined, menus: ['menu.live_ops.live_dashboard', 'menu.live_ops.game_analytics'] },
    { key: 'live_ops.moderation', icon: SafetyOutlined, menus: ['menu.live_ops.moderation_cases', 'menu.live_ops.sanctions', 'menu.live_ops.tenant_terms'] },
    { key: 'live_ops.operations', icon: AlertOutlined, menus: ['menu.live_ops.oncall', 'menu.live_ops.incidents'] },
  ],
  platform_admin: [
    {
      key: 'platform_admin.tenants',
      icon: ApartmentOutlined,
      menus: ['menu.platform_admin.tenants', 'menu.platform_admin.access_control', 'menu.platform_admin.tenant_data', 'menu.platform_admin.catalog'],
    },
    { key: 'platform_admin.safety', icon: SafetyCertificateOutlined, menus: ['menu.platform_admin.chat_safety', 'menu.platform_admin.moderation_switches'] },
    { key: 'platform_admin.config', icon: ControlOutlined, menus: ['menu.platform_admin.system_settings', 'menu.platform_admin.feature_toggles', 'menu.platform_admin.integrations'] },
    {
      key: 'platform_admin.insight',
      icon: BarChartOutlined,
      menus: ['menu.platform_admin.reports', 'menu.platform_admin.student_activity', 'menu.platform_admin.efficacy_studies', 'menu.platform_admin.learning_experiments'],
    },
    { key: 'platform_admin.records', icon: HistoryOutlined, menus: ['menu.platform_admin.trash', 'menu.platform_admin.audit_logs'] },
  ],
};

export interface NavGroup {
  key: string;
  labelKey: string;
  icon: Icon;
  menus: MenuDef[];
}

export const groupLabelKey = (key: string) => `shell.nav.group.${key}`;
export const workspaceDescriptionKey = (ws: WorkspaceKey) => `shell.nav.workspaceDescription.${ws}`;

/**
 * Visible menus of a workspace grouped for the sidebar / home (F143-AC-01): groups without a visible menu are dropped;
 * menus inside a group follow the catalog `order`.
 */
export function navTree(ws: WorkspaceDef, view: PermissionView): NavGroup[] {
  const visible = new Map(visibleMenus(ws, view).map((m) => [m.key, m]));
  return NAV_GROUPS[ws.key]
    .map((g) => ({
      key: g.key,
      labelKey: groupLabelKey(g.key),
      icon: g.icon,
      menus: g.menus
        .map((k) => visible.get(k))
        .filter((m): m is MenuDef => !!m)
        .sort((a, b) => a.order - b.order),
    }))
    .filter((g) => g.menus.length > 0);
}

/** Group key holding a menu (for the open group of the current page). */
export function groupOfMenu(menu: MenuKey): string | undefined {
  for (const ws of WORKSPACE_CATALOG) for (const g of NAV_GROUPS[ws.key]) if (g.menus.includes(menu)) return g.key;
  return undefined;
}
