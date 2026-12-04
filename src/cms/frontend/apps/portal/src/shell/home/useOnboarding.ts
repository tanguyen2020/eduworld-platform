// Hooks of the "Bắt đầu" list (F143 T016, F143-AC-11, F143-AC-12): one query per visible step (the step's own check,
// `limit=1`, reading only — the server answers), and the per-viewer "Ẩn hướng dẫn" flag. No progress is stored.
import { useQueries } from '@tanstack/react-query';
import { useCallback, useSyncExternalStore } from 'react';
import { usePortalRuntime } from '../../app/runtime';
import type { WorkspaceKey } from '../../generated/menu-catalog';
import { usePermissions } from '../../permissions/usePermissions';
import { useSession } from '../../session/SessionProvider';
import { isOnboardingHidden, setOnboardingHidden, stepStatus, subscribeOnboarding, visibleSteps, type OnboardingStepDef, type StepStatus } from './onboarding';

export interface OnboardingStepView {
  def: OnboardingStepDef;
  status: StepStatus;
  retry: () => void;
}

/**
 * Visible steps with their status. `scopeKey` (the tenant of the data) is part of every query key, so a tenant switch
 * never shows another tenant's state; `headers` carries the System Admin's X-Tenant-Id when needed.
 */
export function useOnboardingSteps(defs: readonly OnboardingStepDef[], scopeKey: string, headers: Record<string, string> = {}, enabled = true): OnboardingStepView[] {
  const { api } = usePortalRuntime();
  const { view } = usePermissions();
  const steps = enabled ? visibleSteps(defs, view) : [];
  const results = useQueries({
    queries: steps.map((d) => ({
      queryKey: ['onboarding', d.key, scopeKey],
      queryFn: () => d.check(api, headers),
      retry: false,
    })),
  });
  return steps.map((def, i) => {
    const q = results[i]!;
    return { def, status: stepStatus(q), retry: () => void q.refetch() };
  });
}

/** "Ẩn hướng dẫn" flag of this viewer for a workspace, kept in sync across the shell (Help → "Hướng dẫn bắt đầu"). */
export function useOnboardingHidden(ws: WorkspaceKey): [boolean, (hidden: boolean) => void] {
  const { userKey } = useSession();
  const hidden = useSyncExternalStore(subscribeOnboarding, () => isOnboardingHidden(userKey, ws));
  const set = useCallback((h: boolean) => setOnboardingHidden(userKey, ws, h), [userKey, ws]);
  return [hidden, set];
}
