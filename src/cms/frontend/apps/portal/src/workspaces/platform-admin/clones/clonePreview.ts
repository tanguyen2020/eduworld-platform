// View model of wizard step 3 "Xem trước" (F057 T053, OQ F057-1, ADMIN_PORTAL §3.7, MULTITENANCY §10): turns the
// TenantClonePreview of previewTenantClone (nodes + edges, breadth-first from the request's resource_ids) into a tree
// (each node under the first record that reaches it) and the flat list of conflicts with the root they belong to.
// Presentation only: what is a conflict, and the count, come from the backend (AGENTS R1); the portal only refuses to
// go on while `conflict_count > 0` or the graph is `truncated` (contract: "portal coi như có xung đột").
import { ApiError } from '../../../shared/api/middleware/problem';
import type { TenantClonePreview, TenantClonePreviewNode } from '../api/clones';

export type PreviewAction = TenantClonePreviewNode['action'];
export type ConflictReason = NonNullable<TenantClonePreviewNode['reason_code']>;

export interface PreviewRow {
  key: string;
  resource_type: TenantClonePreviewNode['resource_type'];
  resource_id: string;
  action: PreviewAction;
  reason_code?: ConflictReason;
  root: boolean;
  /** Key of the request record (root) this node was reached from. */
  rootKey: string;
  children?: PreviewRow[];
}

export interface PreviewSummary {
  /** Roots in request order, each with its dependencies; nodes no edge reaches are listed as extra top rows. */
  tree: PreviewRow[];
  /** Every `conflict` node, roots first, in graph order. */
  conflicts: PreviewRow[];
  counts: Record<PreviewAction, number>;
  conflictCount: number;
  truncated: boolean;
  /** Step 4 is refused: conflicts to fix, or a cut graph that could hide some. */
  blocked: boolean;
}

export const nodeKey = (type: string, id: string): string => `${type}:${id}`;

/** A row without its children (the conflict list is flat). */
const flat = (r: PreviewRow): PreviewRow => ({ key: r.key, resource_type: r.resource_type, resource_id: r.resource_id, action: r.action, reason_code: r.reason_code, root: r.root, rootKey: r.rootKey });

/**
 * `503 UNAVAILABLE`: the module owning the type has no preview yet (contract of previewTenantClone). The wizard says so
 * and lets the clone go on as before the preview existed; any other error stops the wizard at step 3.
 */
export const isPreviewUnavailable = (error: unknown): boolean => error instanceof ApiError && error.status === 503 && error.code === 'UNAVAILABLE';

export function summarizePreview(preview: TenantClonePreview): PreviewSummary {
  const rows = new Map<string, PreviewRow>();
  for (const n of preview.nodes) {
    const key = nodeKey(n.resource_type, n.resource_id);
    if (rows.has(key)) continue;
    rows.set(key, { key, resource_type: n.resource_type, resource_id: n.resource_id, action: n.action, reason_code: n.reason_code, root: n.root, rootKey: key });
  }
  const next = new Map<string, string[]>();
  for (const e of preview.edges) {
    const from = nodeKey(e.from_resource_type, e.from_id);
    const list = next.get(from) ?? [];
    list.push(nodeKey(e.to_resource_type, e.to_id));
    next.set(from, list);
  }

  const placed = new Set<string>();
  const tree: PreviewRow[] = [];
  const order: PreviewRow[] = [];
  const attach = (top: PreviewRow) => {
    placed.add(top.key);
    tree.push(top);
    order.push(top);
    // breadth-first: a node shared by several records sits under the first one that reaches it
    const queue = [top];
    for (let i = 0; i < queue.length; i++) {
      const parent = queue[i]!;
      for (const k of next.get(parent.key) ?? []) {
        const child = rows.get(k);
        if (!child || placed.has(k)) continue;
        placed.add(k);
        child.rootKey = top.key;
        (parent.children ??= []).push(child);
        queue.push(child);
        order.push(child);
      }
    }
  };
  for (const r of rows.values()) if (r.root && !placed.has(r.key)) attach(r);
  for (const r of rows.values()) if (!placed.has(r.key)) attach(r);

  const counts: Record<PreviewAction, number> = { clone: 0, keep_reference: 0, conflict: 0 };
  for (const r of rows.values()) counts[r.action]++;
  const conflicts = order.filter((r) => r.action === 'conflict').map(flat);
  const conflictCount = Math.max(preview.conflict_count, conflicts.length);
  return { tree, conflicts, counts, conflictCount, truncated: preview.truncated, blocked: conflictCount > 0 || preview.truncated };
}
