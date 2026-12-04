// F143 T005 — F143-AC-01, F143-AC-02 (TC-CMS-MENU-06): every catalog menu sits in exactly one navigation group of its
// own workspace; navTree keeps only visible menus (catalog order) and drops empty groups.
import { describe, expect, it } from 'vitest';
import { WORKSPACE_CATALOG } from '../generated/menu-catalog';
import en from '../i18n/en.json';
import vi from '../i18n/vi.json';
import { workspaceByKey } from '../permissions/menuRegistry';
import { groupOfMenu, NAV_GROUPS, navTree } from './navigation';

const get = (o: unknown, path: string) => path.split('.').reduce<unknown>((a, k) => (a && typeof a === 'object' ? (a as Record<string, unknown>)[k] : undefined), o);

describe('navigation groups', () => {
  it('F143-AC-02 every catalog menu is in exactly one group of its workspace', () => {
    for (const ws of WORKSPACE_CATALOG) {
      const grouped = NAV_GROUPS[ws.key].flatMap((g) => g.menus);
      const catalog = ws.menus.map((m) => m.key);
      expect(new Set(grouped).size, `${ws.key}: a menu is in two groups`).toBe(grouped.length);
      expect([...grouped].sort(), `${ws.key}: groups ≠ catalog menus`).toEqual([...catalog].sort());
    }
  });

  it('every group and workspace has a label in vi and en', () => {
    for (const ws of WORKSPACE_CATALOG) {
      expect(get(vi, `shell.nav.workspaceDescription.${ws.key}`)).toBeTruthy();
      expect(get(en, `shell.nav.workspaceDescription.${ws.key}`)).toBeTruthy();
      for (const g of NAV_GROUPS[ws.key]) {
        expect(get(vi, `shell.nav.group.${g.key}`), g.key).toBeTruthy();
        expect(get(en, `shell.nav.group.${g.key}`), g.key).toBeTruthy();
      }
    }
  });

  it('F143-AC-01 navTree drops groups without a visible menu and keeps the catalog order', () => {
    const school = workspaceByKey('school_lms');
    const tree = navTree(school, { workspaces: ['school_lms'], permissions: ['tenant.school.read', 'lms.assignment.read', 'tenant.audit.read'] });
    const keys = tree.map((g) => g.key);
    expect(keys).not.toContain('school_lms.safety');
    for (const g of tree) {
      expect(g.menus.length).toBeGreaterThan(0);
      const orders = g.menus.map((m) => m.order);
      expect(orders).toEqual([...orders].sort((a, b) => a - b));
    }
    expect(tree.find((g) => g.key === 'school_lms.people')?.menus.map((m) => m.key)).toEqual(['menu.school_lms.schools']);
  });

  it('a disabled menu is not in the tree', () => {
    const school = workspaceByKey('school_lms');
    const tree = navTree(school, { workspaces: ['school_lms'], permissions: ['tenant.school.read'], disabled_menus: ['menu.school_lms.schools'] });
    expect(tree).toEqual([]);
  });

  it('groupOfMenu finds the group of a menu', () => {
    expect(groupOfMenu('menu.school_lms.assignments')).toBe('school_lms.teaching');
    expect(groupOfMenu('menu.platform_admin.trash')).toBe('platform_admin.records');
  });
});
