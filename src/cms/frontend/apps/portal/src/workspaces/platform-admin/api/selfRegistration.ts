// Self-registration hooks (F135-AC-25, AC-31, AC-32, ADR-0104): the platform switch self_registration_enabled
// (getSelfRegistrationSettings with ETag, putSelfRegistrationSettings with If-Match and a mandatory reason) and the consent
// evidence of one self-registered student of the common tenant (getSelfRegistrationEvidence, X-Tenant-Id = common: the
// masked parent email only). Display only: the backend authorizes and audits every call (AGENTS R7, R20).
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { usePlatformApi, type Schemas } from './common';

export type SelfRegistrationSettings = Schemas['SelfRegistrationSettings'];
export type SelfRegistrationEvidence = Schemas['SelfRegistrationEvidence'];
export type AccountSource = Schemas['AccountSource'];

export const ACCOUNT_SOURCES: readonly AccountSource[] = ['self_registration', 'platform_common', 'sis', 'manual'];

const KEY = ['platform', 'settings', 'self-registration'];

export function useSelfRegistrationSettings() {
  const api = usePlatformApi();
  return useQuery({ queryKey: KEY, queryFn: () => api.call(api.client.GET('/admin/settings/self-registration', {})) });
}

export function usePutSelfRegistrationSettings() {
  const api = usePlatformApi();
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: { enabled: boolean; reason: string }) =>
      api.call(api.client.PUT('/admin/settings/self-registration', { body: body as SelfRegistrationSettings })),
    onSuccess: (data) => qc.setQueryData(KEY, data),
  });
}

/** Evidence of a self-registered student (each view is audited by the backend). */
export function useSelfRegistrationEvidence(studentId: string, tenantId: string | null | undefined, enabled: boolean) {
  const api = usePlatformApi();
  return useQuery({
    queryKey: ['platform', 'self-registration-evidence', studentId],
    enabled: enabled && !!tenantId,
    queryFn: () =>
      api.call(
        api.client.GET('/admin/common-tenant/students/{student_id}/self-registration', {
          params: { path: { student_id: studentId }, header: { 'X-Tenant-Id': tenantId ?? '' } },
        }),
      ),
  });
}
