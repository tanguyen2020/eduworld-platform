// @vitest-environment node
// F059 T011 — pure helpers of workspace platform-admin: what the grant dialog offers per account kind (F059-AC-07),
// validity range (F059-AC-08), member tenants (OQ F059-5), end-reason labels (F059-AC-18), audit URL filter defaults
// (F059-AC-15/16), rejected permissions of a 422 (F059-AC-04). Moved from shared/authz (shared/ never imports a workspace).
import dayjs from 'dayjs';
import { describe, expect, it } from 'vitest';
import { ApiError } from '../../../shared/api/middleware/problem';
import { filterFromParams, isPermissionAction, PERMISSION_AUDIT_ACTIONS } from '../api/audit';
import { endReasonKey } from '../api/loginEvents';
import { rejectedPermissions } from '../api/roles';
import { groupByTenant } from '../api/userRoles';
import { accountKindOf, canHavePortalRole, grantableRoles, grantableScopes, memberTenantsOf, needsTrainingDate, scopeNeedsId, validRange } from './grantableRoles';

describe('role editor errors (F059-AC-04)', () => {
  it('422 PERMISSION_NOT_ALLOWED_FOR_SCOPE → the rejected codes', () => {
    const e = new ApiError({ status: 422, code: 'VALIDATION_FAILED', i18nKey: 'error.VALIDATION_FAILED', fieldErrors: { 'permission_codes[1]': { code: 'PERMISSION_NOT_ALLOWED_FOR_SCOPE' } } as never });
    expect(rejectedPermissions(e, ['lms.student.read', 'game.quest.write'])).toEqual(['game.quest.write']);
    expect(rejectedPermissions(new Error('x'), ['a'])).toEqual([]);
  });
});

describe('grant dialog offer (F059-AC-07/08)', () => {
  const roles = [
    { role_scope_kind: 'platform' as const, tenant_id: null, code: 'liveops' },
    { role_scope_kind: 'tenant' as const, tenant_id: null, code: 'tenant_admin' },
    { role_scope_kind: 'tenant' as const, tenant_id: 'tA', code: 'custom_a' },
    { role_scope_kind: 'tenant' as const, tenant_id: 'tB', code: 'custom_b' },
  ];

  it('platform staff → platform roles at scope platform; staff with a home tenant → tenant roles of the target', () => {
    expect(accountKindOf({ primary_tenant_id: null })).toBe('platform');
    expect(accountKindOf({ primary_tenant_id: 'tA' })).toBe('tenant');
    expect(grantableRoles(roles, 'platform').map((r) => r.code)).toEqual(['liveops']);
    expect(grantableRoles(roles, 'tenant', 'tA').map((r) => r.code)).toEqual(['tenant_admin', 'custom_a']);
    expect(grantableScopes('platform')).toEqual(['platform']);
    expect(grantableScopes('tenant')).toEqual(['tenant', 'school', 'subject']);
    expect(grantableScopes('tenant')).not.toContain('class');
    expect(scopeNeedsId('school') && scopeNeedsId('subject') && !scopeNeedsId('tenant')).toBe(true);
  });

  it('students never get a portal role; valid_to after valid_from', () => {
    expect(canHavePortalRole({ user_type: 'student' })).toBe(false);
    expect(canHavePortalRole({ user_type: 'staff' })).toBe(true);
    expect(validRange('2026-11-01T00:00:00Z', '2026-12-01T00:00:00Z')).toBe(true);
    expect(validRange('2026-12-01T00:00:00Z', '2026-11-01T00:00:00Z')).toBe(false);
    expect(validRange(undefined, '2026-11-01T00:00:00Z')).toBe(true);
  });

  it('UserRoles grouped by tenant, platform first', () => {
    const rows = [{ tenant_id: 'tB' }, { tenant_id: null }, { tenant_id: 'tA' }] as never[];
    expect(groupByTenant(rows).map(([k]) => k)).toEqual([null, 'tA', 'tB']);
  });
});

describe('member tenants of an account (OQ F059-5)', () => {
  it('User.tenant_ids first, else the home tenant, none for platform staff', () => {
    expect(memberTenantsOf({ primary_tenant_id: 'tA', tenant_ids: ['tA', 'tB'] })).toEqual(['tA', 'tB']);
    expect(memberTenantsOf({ primary_tenant_id: 'tA' })).toEqual(['tA']);
    expect(memberTenantsOf({ primary_tenant_id: 'tA', tenant_ids: [] })).toEqual(['tA']);
    expect(memberTenantsOf({ primary_tenant_id: null })).toEqual([]);
  });
});

describe('audit and login labels (F059-AC-15/16/18)', () => {
  it('audit filter defaults to the last 24 hours; the permission log asks action_prefix role + user_role', () => {
    const now = dayjs('2026-11-19T12:00:00Z');
    const f = filterFromParams(new URLSearchParams(''), 'system', now);
    expect(f.from).toBe('2026-11-18T12:00:00.000Z');
    expect(f.to).toBe('2026-11-19T12:00:00.000Z');
    // permission log: always action_prefix role + user_role (OQ F059-3); an action outside the groups is dropped
    const perm = filterFromParams(new URLSearchParams('action=tenant.created'), 'permissions', now);
    expect(perm.action).toBeUndefined();
    expect(perm.actionPrefixes).toEqual(['role', 'user_role']);
    expect(f.actionPrefixes).toBeUndefined();
    expect(filterFromParams(new URLSearchParams('action=user_role.revoked'), 'permissions', now).action).toBe('user_role.revoked');
    expect(PERMISSION_AUDIT_ACTIONS.every(isPermissionAction)).toBe(true);
  });

  it('end_reason → Vietnamese label key; open session', () => {
    expect(endReasonKey('replaced_by_other_device')).toBe('platform.loginEvents.endReason.replaced_by_other_device');
    expect(endReasonKey(null)).toBe('platform.loginEvents.endReason.open');
  });
});

describe('training date of the Safety Team roles (F012-AC-24, F012 T060)', () => {
  it('safety_moderator and safety_lead need training_completed_at; other roles do not', () => {
    expect(needsTrainingDate('safety_moderator')).toBe(true);
    expect(needsTrainingDate('safety_lead')).toBe(true);
    expect(needsTrainingDate('liveops')).toBe(false);
    expect(needsTrainingDate(undefined)).toBe(false);
  });
});
