// useFeatureFlag (F141-AC-15, AC-16): the effective value of a feature flag for the session scope from
// getMyPermissions.feature_flags (same query and refresh as the menus). `undefined` while the permissions load or when
// the backend does not send the key. Display only — never a security decision (ADR-0027); the backend decides.
import { useMyPermissions } from '../shared/api/hooks/useMyPermissions';

export function useFeatureFlag(key: string): boolean | undefined {
  const q = useMyPermissions();
  if (!q.data) return undefined;
  return q.data.feature_flags?.[key];
}
