// Nickname of a student for the reset dialog (F136 T033, F136-AC-22, F136-1): listTenantStudentNicknames with this one
// student_id and X-Tenant-Id (read when the dialog opens — the list is never loaded for the whole page), then
// resetStudentNickname with one Idempotency-Key per confirmation, reused on retry (useIdempotentMutation). The rules (who
// may read or reset, which students are in scope, what happens to the profile) stay in module game (AGENTS R1, R7).
import { useQuery } from '@tanstack/react-query';
import { useIdempotentMutation } from '../../../shared/api/useIdempotentMutation';
import { qk, useApi } from '../common/api';
import { useSchoolLmsScope } from '../common/scope';

/** Current nickname of studentId: `string`, `null` (none / just reset, or out of the caller's scope), loading or error. */
export function useStudentNickname(studentId: string, enabled = true) {
  const api = useApi();
  const scope = useSchoolLmsScope();
  return useQuery({
    queryKey: qk('student-nickname', scope, studentId),
    queryFn: async () => {
      const res = await api.call(
        api.client.GET('/tenant/students/game-nicknames', {
          params: { query: { student_id: [studentId] } },
          headers: scope.headers,
        }),
      );
      return res.data.find((r) => r.student_id === studentId)?.nickname ?? null;
    },
    enabled: enabled && scope.ready && !!studentId,
    retry: false,
    staleTime: 0,
  });
}

export function useResetStudentNickname() {
  const api = useApi();
  const scope = useSchoolLmsScope();
  return useIdempotentMutation((v: { studentId: string; reason: string }, intent) =>
    api.call(
      api.client.POST('/tenant/students/{student_id}/game-profile/nickname:reset', {
        params: { path: { student_id: v.studentId } },
        body: { reason: v.reason },
        headers: { ...scope.headers, ...intent },
      }),
    ),
  );
}
