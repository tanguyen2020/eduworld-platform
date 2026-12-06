// Assignment hooks (F057 T020, F057-AC-05/06, ADR-0029): listTenantAssignments (cursor) and unassignFromTenants
// (optional `remove_default`, OQ F045-9) with one Idempotency-Key per user intent; assignToTenants (useAssign) lives in
// src/shared/assignments with its dialog, shared with workspace A. Platform data: no X-Tenant-Id (platform scope).
import { useQueryClient } from '@tanstack/react-query';
import { assignmentsKey as key } from '../../../shared/assignments/useAssign';
import { useIdempotentMutation } from '../../../shared/api/useIdempotentMutation';
import { pageQuery, useCursorList, usePlatformApi, type CursorPage, type ResourceType, type Schemas } from './common';

export type TenantAssignment = Schemas['TenantAssignment'];
export type TenantAssignmentRequest = Schemas['TenantAssignmentRequest'];
export interface UnassignRequest {
  resource_type: ResourceType;
  resource_id: string;
  tenant_ids: string[];
  reason?: string;
  /** Also soft-delete the default assignment rule (`apply_to_new_tenants`) of the resource (OQ F045-9). */
  remove_default?: boolean;
}

/**
 * Types offered in the "Gán cho tenant" picker (ADMIN_PORTAL §3.7): the platform data of learning, game, competition and
 * chat — the ResourceType enum minus the four types owned by module identity (school_settings, tenant_settings, user,
 * student) and `assignment` (a school assignment is tenant data, never platform data — ADR-0029 §1, F147), in enum order
 * (F146, F147; limits.test.ts guards against drift). Mirrors platformadmin.Assignable of module identity, which decides
 * (422 for any other type); a UI choice list only. `boss`: F145.
 */
export const ASSIGNABLE_TYPES: readonly ResourceType[] = [
  'curriculum', 'lesson', 'learning_material', 'question', 'question_set', 'assessment_blueprint', 'media',
  'activity', 'challenge', 'boss', 'challenge_template', 'tournament_template', 'quest', 'minigame_config', 'item',
  'shop_item', 'event_template', 'sticker_pack',
];

export function useAssignments(resourceType: ResourceType, resourceId: string) {
  const api = usePlatformApi();
  return useCursorList<TenantAssignment>(key(resourceType, resourceId), (cursor) =>
    api.call<CursorPage<TenantAssignment>>(
      api.client.GET('/admin/tenant-assignments', { params: { query: { resource_type: resourceType, resource_id: resourceId, ...pageQuery(cursor) } } }),
    ),
  );
}

export function useUnassign() {
  const api = usePlatformApi();
  const qc = useQueryClient();
  return useIdempotentMutation(
    (body: UnassignRequest, headers) => api.call(api.client.DELETE('/admin/tenant-assignments', { body, headers })),
    { onSuccess: (_d, v) => qc.invalidateQueries({ queryKey: key(v.resource_type, v.resource_id) }) },
  );
}
