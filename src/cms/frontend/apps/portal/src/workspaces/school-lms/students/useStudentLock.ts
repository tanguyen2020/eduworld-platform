// Lock / unlock a student account (F052 T065, F052-AC-33; F016, F124): lockTenantUser / unlockTenantUser with the reason
// and one Idempotency-Key per confirmation, reused on retry (useIdempotentMutation). Who may lock which student, the lock
// sources and the neutral message the student sees stay in module identity (AGENTS R1, R7). Settled (success or error,
// e.g. 409 ACCOUNT_LOCK_HELD_BY_SAFETY after the school's own lock was released) → the grade lists reload the status.
import { useQueryClient } from '@tanstack/react-query';
import { useIdempotentMutation } from '../../../shared/api/useIdempotentMutation';
import { useApi } from '../common/api';
import { useSchoolLmsScope } from '../common/scope';

export type StudentLockAction = 'lock' | 'unlock';

export function useStudentLock() {
  const api = useApi();
  const scope = useSchoolLmsScope();
  const qc = useQueryClient();
  return useIdempotentMutation(
    (v: { action: StudentLockAction; studentId: string; reason: string }, intent) => {
      const opts = { params: { path: { user_id: v.studentId } }, body: { reason: v.reason }, headers: { ...scope.headers, ...intent } };
      return v.action === 'lock'
        ? api.call(api.client.POST('/tenant/users/{user_id}:lock', opts))
        : api.call(api.client.POST('/tenant/users/{user_id}:unlock', opts));
    },
    { onSettled: () => qc.invalidateQueries({ queryKey: ['school-lms', 'grade-students', scope.key] }) },
  );
}
