// Open groups of the sidebar (F143-AC-01, coordinator review 2026-12-05): accordion — only the group of the current
// page is open, plus the groups the viewer opened or closed by hand, remembered per viewer and workspace in
// localStorage (a display convenience, never data; every access guarded — shared/storage.ts).
import { readItem, STORAGE_KEYS, writeItem } from '../shared/storage';

/** Group key → open (true) or closed (false) by the viewer's own click. */
export type GroupToggles = Readonly<Record<string, boolean>>;

export function readGroupToggles(userKey: string | null, workspace: string): GroupToggles {
  if (!userKey) return {};
  try {
    const raw: unknown = JSON.parse(readItem('local', STORAGE_KEYS.navGroups(userKey, workspace)) ?? '{}');
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return {};
    return Object.fromEntries(Object.entries(raw).filter(([, v]) => typeof v === 'boolean')) as GroupToggles;
  } catch {
    return {};
  }
}

export function writeGroupToggles(userKey: string | null, workspace: string, toggles: GroupToggles): void {
  if (userKey) writeItem('local', STORAGE_KEYS.navGroups(userKey, workspace), JSON.stringify(toggles));
}

/** Open groups: a group the viewer toggled keeps that state; otherwise only the group holding the current page. */
export function openGroups(groupKeys: readonly string[], currentGroup: string | undefined, toggles: GroupToggles): string[] {
  return groupKeys.filter((k) => toggles[k] ?? k === currentGroup);
}

/** Records the groups whose state the viewer just changed (antd `onOpenChange` gives the new open list). */
export function withToggled(prevOpen: readonly string[], nextOpen: readonly string[], toggles: GroupToggles): GroupToggles {
  const out: Record<string, boolean> = { ...toggles };
  for (const k of new Set([...prevOpen, ...nextOpen])) if (prevOpen.includes(k) !== nextOpen.includes(k)) out[k] = nextOpen.includes(k);
  return out;
}
