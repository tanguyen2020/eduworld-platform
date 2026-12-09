// @vitest-environment node
// F057 T053: view model of wizard step 3 — tree from nodes/edges (a shared node sits under the first record that
// reaches it, unreached nodes stay visible), conflicts with their root, blocked on conflict_count or truncated, and
// only `503 UNAVAILABLE` counts as "module without preview".
import { describe, expect, it } from 'vitest';
import { ApiError } from '../../../shared/api/middleware/problem';
import type { TenantClonePreview } from '../api/clones';
import { isPreviewUnavailable, summarizePreview } from './clonePreview';

const id = (n: number) => `0193a4d2-9999-7000-8000-${String(n).padStart(12, '0')}`;
const base = { source_tenant_id: id(90), target_tenant_id: id(91), resource_type: 'question_set' } as const;

const preview: TenantClonePreview = {
  ...base,
  nodes: [
    { resource_type: 'question_set', resource_id: id(1), action: 'clone', root: true },
    { resource_type: 'question_set', resource_id: id(2), action: 'clone', root: true },
    { resource_type: 'question', resource_id: id(3), action: 'clone', root: false },
    { resource_type: 'media', resource_id: id(4), action: 'conflict', root: false, reason_code: 'source_tenant_reference' },
    { resource_type: 'media', resource_id: id(5), action: 'keep_reference', root: false },
    { resource_type: 'question', resource_id: id(6), action: 'conflict', root: false, reason_code: 'not_found' },
  ],
  edges: [
    { from_resource_type: 'question_set', from_id: id(1), to_resource_type: 'question', to_id: id(3) },
    { from_resource_type: 'question_set', from_id: id(2), to_resource_type: 'question', to_id: id(3) },
    { from_resource_type: 'question', from_id: id(3), to_resource_type: 'media', to_id: id(4) },
    { from_resource_type: 'question_set', from_id: id(2), to_resource_type: 'media', to_id: id(5) },
  ],
  conflict_count: 2,
  truncated: false,
};

describe('summarizePreview', () => {
  it('builds the tree breadth-first from the roots in request order', () => {
    const s = summarizePreview(preview);
    expect(s.tree.map((r) => r.resource_id)).toEqual([id(1), id(2), id(6)]);
    expect(s.tree[0]!.children!.map((r) => r.resource_id)).toEqual([id(3)]);
    expect(s.tree[0]!.children![0]!.children!.map((r) => r.resource_id)).toEqual([id(4)]);
    // id(3) is shared: listed once, under the first root; id(2) keeps only its own media
    expect(s.tree[1]!.children!.map((r) => r.resource_id)).toEqual([id(5)]);
    expect(s.tree[2]!.children).toBeUndefined();
    expect(s.counts).toEqual({ clone: 3, keep_reference: 1, conflict: 2 });
  });

  it('lists conflicts flat with their root and blocks', () => {
    const s = summarizePreview(preview);
    expect(s.conflicts.map((r) => [r.resource_id, r.rootKey, r.reason_code])).toEqual([
      [id(4), `question_set:${id(1)}`, 'source_tenant_reference'],
      [id(6), `question:${id(6)}`, 'not_found'],
    ]);
    expect(s.conflicts.every((r) => r.children === undefined)).toBe(true);
    expect(s.blocked).toBe(true);
  });

  it('truncated blocks even without conflict; a clean graph does not', () => {
    const clean = { ...preview, nodes: preview.nodes.filter((n) => n.action !== 'conflict'), conflict_count: 0 };
    expect(summarizePreview(clean).blocked).toBe(false);
    expect(summarizePreview({ ...clean, truncated: true }).blocked).toBe(true);
  });
});

describe('isPreviewUnavailable', () => {
  const err = (status: number, code: string) => new ApiError({ status, code, i18nKey: `error.${code}` });
  it('only 503 UNAVAILABLE', () => {
    expect(isPreviewUnavailable(err(503, 'UNAVAILABLE'))).toBe(true);
    expect(isPreviewUnavailable(err(503, 'MAINTENANCE'))).toBe(false);
    expect(isPreviewUnavailable(err(403, 'PERMISSION_DENIED'))).toBe(false);
    expect(isPreviewUnavailable(new Error('x'))).toBe(false);
  });
});
