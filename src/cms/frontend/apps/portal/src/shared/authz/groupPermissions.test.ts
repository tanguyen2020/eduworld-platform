// @vitest-environment node
// F059 T011 — pure display helpers of the shared permission picker: permission catalog grouping/filter (F059-AC-01) and
// picker offer by scope_kind (F059-AC-03). Helpers of workspace platform-admin are tested next to their code
// (workspaces/platform-admin/user-roles/grantableRoles.test.ts): shared/ never imports a workspace.
import { describe, expect, it } from 'vitest';
import { filterPermissions, groupPermissions, pickablePermissions, rolesByPermission, type Permission } from './groupPermissions';

const p = (code: string, scope_kind: 'platform' | 'tenant', group_code: string): Permission => ({ code, scope_kind, group_code, name: { vi: code, en: code } });
const CATALOG = [p('platform.role.write', 'platform', 'access'), p('game.quest.write', 'platform', 'game'), p('platform.role.read', 'platform', 'access'), p('lms.student.read', 'tenant', 'lms')];

describe('permission catalog (F059-AC-01/03)', () => {
  it('groups by group_code, sorted, after filter', () => {
    expect(groupPermissions(CATALOG).map((g) => [g.groupCode, g.items.map((x) => x.code)])).toEqual([
      ['access', ['platform.role.read', 'platform.role.write']],
      ['game', ['game.quest.write']],
      ['lms', ['lms.student.read']],
    ]);
    expect(groupPermissions(CATALOG, { scopeKind: 'tenant' }).map((g) => g.groupCode)).toEqual(['lms']);
    expect(filterPermissions(CATALOG, { text: 'ROLE.R' }).map((x) => x.code)).toEqual(['platform.role.read']);
  });

  it('a tenant role is never offered platform.*, game.* permissions', () => {
    const offered = pickablePermissions(CATALOG, 'tenant').map((x) => x.code);
    expect(offered).toEqual(['lms.student.read']);
    expect(offered.some((c) => /^(platform|game|competition\.config)\./.test(c))).toBe(false);
  });

  it('roles holding each permission', () => {
    const m = rolesByPermission([
      { code: 'b_role', permission_codes: ['platform.role.read'] },
      { code: 'a_role', permission_codes: ['platform.role.read', 'game.quest.write'] },
    ]);
    expect(m.get('platform.role.read')).toEqual(['a_role', 'b_role']);
    expect(m.get('game.quest.write')).toEqual(['a_role']);
  });
});
