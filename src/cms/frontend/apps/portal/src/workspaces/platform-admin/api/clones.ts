// Clone hooks (F057 T024/T053, F057-AC-07/08, ADR-0029, AGENTS R22): previewTenantClone (read-only dependency graph of
// wizard step 3, no job, no Idempotency-Key — MULTITENANCY §10), createTenantClone (Idempotency-Key, 202 job) and
// getTenantClone polled until a final status.
import { useQuery } from '@tanstack/react-query';
import { useIdempotentMutation } from '../../../shared/api/useIdempotentMutation';
import { JOB_POLL_INTERVAL_MS } from '../limits';
import { isFinalJob, usePlatformApi, type ResourceType, type Schemas } from './common';

export type TenantCloneRequest = Schemas['TenantCloneRequest'];
export type TenantCloneJob = Schemas['TenantCloneJob'];
export type TenantClonePreview = Schemas['TenantClonePreview'];
export type TenantClonePreviewNode = Schemas['TenantClonePreviewNode'];

/**
 * Types the wizard offers: configuration and content only (ADMIN_PORTAL §3.7 step 1) — never student data (`user`,
 * `student`, enrollments, attempts, results, chat, mastery have no entry here). The backend allowlist
 * (platformadmin.Clonable, `cloneAllowlist` of identity) stays the authority and answers 422 for anything else; this list
 * mirrors it in the same order (limits.test.ts reads the Go source). `activity` and `learning_material` are cloned by
 * module learning (F045 T067, F030 T055).
 */
export const CLONABLE_TYPES: readonly ResourceType[] = [
  'curriculum', 'lesson', 'learning_material', 'question', 'question_set', 'assessment_blueprint', 'media', 'activity',
  'assignment', 'school_settings', 'tenant_settings', // no class_template in Release 1.0 (OQ F045-4)
  // no challenge_template: module competition has no clone step (F045 T065), identity answers 422 (still assignable)
];

/**
 * previewTenantClone for the request of steps 1–2 (F057 T053, OQ F057-1): a POST that only reads, so it is a query
 * keyed by the request and "Xem trước lại" refetches it. Never retried (QueryClient default; the apiClient does not
 * retry a POST without Idempotency-Key), so the `503 UNAVAILABLE` of a module without preview comes back at once.
 */
export function useClonePreview(body: TenantCloneRequest | null) {
  const api = usePlatformApi();
  return useQuery({
    queryKey: ['platform', 'clone-preview', body],
    queryFn: () => api.call(api.client.POST('/admin/tenant-clones:preview', { body: body! })),
    enabled: !!body,
    gcTime: 0,
  });
}

export function useCreateClone() {
  const api = usePlatformApi();
  return useIdempotentMutation((body: TenantCloneRequest, headers) => api.call(api.client.POST('/admin/tenant-clones', { body, headers })));
}

export function useCloneJob(jobId: string | undefined) {
  const api = usePlatformApi();
  return useQuery({
    queryKey: ['platform', 'clone-job', jobId],
    queryFn: () => api.call(api.client.GET('/admin/tenant-clones/{job_id}', { params: { path: { job_id: jobId! } } })),
    enabled: !!jobId,
    refetchInterval: (q) => (q.state.status === 'error' || isFinalJob(q.state.data?.status) ? false : JOB_POLL_INTERVAL_MS),
  });
}
