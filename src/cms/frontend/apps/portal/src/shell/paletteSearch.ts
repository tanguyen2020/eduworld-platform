// Entries of "Tìm nhanh" (F143 T010, F143-AC-04/05, ADMIN_PORTAL §1.3): the home of each visible workspace and every
// visible menu (catalog labels, filtered by getMyPermissions — a forbidden or turned-off menu never appears). Pure
// functions; matching ignores case and Vietnamese diacritics. Searching DATA (students, questions…) is out of scope.
import { foldVi } from '@eduworld/ops-ui';
import type { WorkspaceKey } from '../generated/menu-catalog';
import { visibleWorkspaces, type PermissionView } from '../permissions/menuRegistry';
import { navTree } from './navigation';

export interface PaletteEntry {
  key: string;
  kind: 'home' | 'menu';
  workspace: WorkspaceKey;
  path: string;
  label: string;
  /** Where the entry lives ("Workspace › Group"), shown under the label and searched too. */
  context: string;
  /** Folded label + context. */
  search: string;
}

type T = (key: string) => string;

export function paletteEntries(view: PermissionView, t: T): PaletteEntry[] {
  const out: PaletteEntry[] = [];
  for (const ws of visibleWorkspaces(view)) {
    const wsLabel = t(ws.labelKey);
    const home = t('shell.nav.home');
    out.push({ key: `home:${ws.key}`, kind: 'home', workspace: ws.key, path: ws.path, label: `${home} · ${wsLabel}`, context: wsLabel, search: foldVi(`${home} ${wsLabel}`) });
    for (const g of navTree(ws, view)) {
      const context = `${wsLabel} › ${t(g.labelKey)}`;
      for (const m of g.menus) {
        const label = t(m.labelKey);
        out.push({ key: m.key, kind: 'menu', workspace: ws.key, path: m.path, label, context, search: foldVi(`${label} ${context}`) });
      }
    }
  }
  return out;
}

/**
 * Entries matching every word of the query (folded); an empty query keeps all. Labels starting with the query come
 * first, then the original order (workspace, group, catalog order).
 */
export function filterEntries(entries: readonly PaletteEntry[], query: string): PaletteEntry[] {
  const q = foldVi(query).trim();
  if (!q) return [...entries];
  const words = q.split(/\s+/);
  const hits = entries.filter((e) => words.every((w) => e.search.includes(w)));
  const starts = (e: PaletteEntry) => (foldVi(e.label).startsWith(q) ? 0 : 1);
  return hits.map((e, i) => ({ e, i })).sort((a, b) => starts(a.e) - starts(b.e) || a.i - b.i).map(({ e }) => e);
}
