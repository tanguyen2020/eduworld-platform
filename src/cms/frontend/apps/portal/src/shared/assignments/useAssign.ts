// assignToTenants of platform data (F057 T020, F057-AC-05, ADR-0029), shared by workspace D (assignment tab) and
// workspace A (sticker packs, F082-AC-04): one Idempotency-Key per user intent, then the assignment list of the
// resource is refreshed. Platform data: no X-Tenant-Id (platform scope). The server authorizes.
import { useQueryClient } from '@tanstack/react-query';
import { usePortalRuntime } from '../../app/runtime';
import type { components } from '../api/schema.gen';
import { useIdempotentMutation } from '../api/useIdempotentMutation';

export type ResourceType = components['schemas']['ResourceType'];
export type TenantAssignmentRequest = components['schemas']['TenantAssignmentRequest'];

/** Query key of the assignment list of one resource (listTenantAssignments). */
export const assignmentsKey = (rt: ResourceType, id: string) => ['platform', 'assignments', rt, id];

export function useAssign() {
  const api = usePortalRuntime().api;
  const qc = useQueryClient();
  return useIdempotentMutation(
    (body: TenantAssignmentRequest, headers) => api.call(api.client.POST('/admin/tenant-assignments', { body, headers })),
    { onSuccess: (_d, v) => qc.invalidateQueries({ queryKey: assignmentsKey(v.resource_type, v.resource_id) }) },
  );
}
