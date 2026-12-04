// "Bắt đầu" model of a workspace home (F143 T016, F143-AC-09..12, ADMIN_PORTAL §1.3): pure functions only. A step is
// shown only when the view action of the operation it reads is enabled and its menu is visible (ADR-0090); its state
// comes only from a real API answer (`limit=1`, nothing stored, no list is summed — AGENTS R1, R17): an error is
// "unknown" ("Chưa kiểm tra được") and never counts as done. "Ẩn hướng dẫn" is a per-viewer browser flag.
import type { ActionKey, MenuKey, WorkspaceKey } from '../../generated/menu-catalog';
import { actionStatus, menuStatus, type PermissionView } from '../../permissions/menuRegistry';
import type { ApiClient } from '../../shared/api/client';
import { readItem, removeItem, STORAGE_KEYS, writeItem } from '../../shared/storage';

export type StepStatus = 'loading' | 'done' | 'todo' | 'unknown';

export interface OnboardingStepDef {
  key: string;
  /** i18n key of the step title ("Đưa học sinh vào hệ thống"). */
  labelKey: string;
  /** i18n key of the one-line hint under the title. */
  hintKey: string;
  /** i18n key of the button that opens the menu doing the step. */
  ctaKey: string;
  /** View action of the operation the check reads: the step is hidden unless it is enabled. */
  actionKey: ActionKey;
  /** Menu where the step is done (button target; hidden when the menu is not visible). */
  menuKey: MenuKey;
  /** True when the step is done, from the API answer only (rejects on an API error). */
  check: (api: ApiClient, headers: Record<string, string>) => Promise<boolean>;
}

/** Steps the viewer may see: view action enabled and menu visible (a forbidden/turned-off feature is never offered). */
export function visibleSteps(defs: readonly OnboardingStepDef[], view: PermissionView | undefined): OnboardingStepDef[] {
  if (!view) return [];
  return defs.filter((d) => actionStatus(d.actionKey, view) === 'enabled' && menuStatus(d.menuKey, view) === 'visible');
}

/** Status of one step from its query state. */
export function stepStatus(q: { isPending: boolean; isError: boolean; data?: boolean }): StepStatus {
  if (q.isError) return 'unknown';
  if (q.isPending) return 'loading';
  return q.data ? 'done' : 'todo';
}

/** "x/y bước": done over the steps shown. */
export function progress(statuses: readonly StepStatus[]): { done: number; total: number; complete: boolean } {
  const done = statuses.filter((s) => s === 'done').length;
  return { done, total: statuses.length, complete: statuses.length > 0 && done === statuses.length };
}

/** At least one item in a page answer (identity pages use `items`, learning pages `data`). */
export function hasAny(page: { items?: readonly unknown[]; data?: readonly unknown[] } | undefined): boolean {
  return (page?.items?.length ?? page?.data?.length ?? 0) > 0;
}

export type Greeting = 'morning' | 'noon' | 'afternoon' | 'evening';

/** Greeting of a workspace home by the viewer's local hour (presentation only). */
export function greetingOf(hour: number): Greeting {
  if (hour < 11) return 'morning';
  if (hour < 13) return 'noon';
  if (hour < 18) return 'afternoon';
  return 'evening';
}

// --- "Ẩn hướng dẫn" (per viewer, per workspace; local storage) ---

const EVENT = 'ew-onboarding-changed';
export const onboardingHiddenKey = (userKey: string, ws: WorkspaceKey) => STORAGE_KEYS.onboardingHidden(userKey, ws);

export function isOnboardingHidden(userKey: string | null, ws: WorkspaceKey): boolean {
  return !!userKey && readItem('local', onboardingHiddenKey(userKey, ws)) === 'hidden';
}

export function setOnboardingHidden(userKey: string | null, ws: WorkspaceKey, hidden: boolean): void {
  if (!userKey) return;
  if (hidden) writeItem('local', onboardingHiddenKey(userKey, ws), 'hidden');
  else removeItem('local', onboardingHiddenKey(userKey, ws));
  window.dispatchEvent(new Event(EVENT));
}

export function subscribeOnboarding(listener: () => void): () => void {
  window.addEventListener(EVENT, listener);
  window.addEventListener('storage', listener);
  return () => {
    window.removeEventListener(EVENT, listener);
    window.removeEventListener('storage', listener);
  };
}
