// API hooks of "Vi phạm thi đấu" (F142 T044, ADMIN_PORTAL §3.4): the integrity review queue and the voids of match
// results of module competition (`/game-admin/integrity-reviews`, `/game-admin/match-voids`). Lists are cursor pages
// ("Tải thêm") scoped by the topbar tenant filter (`tenant_ids[]`, System Admin); a detail and every write go to the
// tenant of the row (X-Tenant-Id — a System Admin write always names one target tenant). One Idempotency-Key per user
// intent (useIdempotentMutation). Request shaping only — module competition authorizes every request (AGENTS R7, R20).
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { usePortalRuntime } from '../../../app/runtime';
import { useSession } from '../../../session/SessionProvider';
import type { components } from '../../../shared/api/schema.gen';
import { useCursorPages } from '../../../shared/api/useCursorPages';
import { useIdempotentMutation } from '../../../shared/api/useIdempotentMutation';
import { useCrossTenantScope } from '../../../shared/tenancy/useCrossTenantScope';

type Schemas = components['schemas'];
export type ReviewSummary = Schemas['IntegrityReviewSummary'];
export type ReviewDetail = Schemas['IntegrityReviewDetail'];
export type MatchVoid = Schemas['MatchVoid'];
export type ReviewStatus = Schemas['IntegrityReviewStatus'];
export type VoidStatus = Schemas['MatchVoidStatus'];
export type VoidReason = Schemas['VoidReasonCode'];
export type MatchMode = Schemas['MatchMode'];

interface Page<T> {
  data: T[];
  page: { has_more: boolean; next_cursor?: string | null; limit: number };
}

/** Length bounds of the notes (contract: minLength 10, maxLength 1000). */
export const NOTE_MIN = 10;
export const NOTE_MAX = 1000;

const key = (...parts: unknown[]) => ['game-ops', 'integrity', ...parts];

export function useReviewPages(filter: { status?: ReviewStatus; mode?: MatchMode }) {
  const { api } = usePortalRuntime();
  const { scopeKey } = useSession();
  const scope = useCrossTenantScope();
  const query = scope.listQuery({ ...(filter.status ? { status: filter.status } : {}), ...(filter.mode ? { mode: filter.mode } : {}) });
  return useCursorPages<ReviewSummary, Page<ReviewSummary>>(key('reviews', scopeKey, query), (cursor) =>
    api.call<Page<ReviewSummary>>(
      api.client.GET('/game-admin/integrity-reviews', { params: { query: { ...query, ...(cursor ? { cursor } : {}) } as never } }),
    ),
  );
}

export function useVoidPages(filter: { status?: VoidStatus }) {
  const { api } = usePortalRuntime();
  const { scopeKey } = useSession();
  const scope = useCrossTenantScope();
  const query = scope.listQuery({ ...(filter.status ? { status: filter.status } : {}) });
  return useCursorPages<MatchVoid, Page<MatchVoid>>(key('voids', scopeKey, query), (cursor) =>
    api.call<Page<MatchVoid>>(api.client.GET('/game-admin/match-voids', { params: { query: { ...query, ...(cursor ? { cursor } : {}) } as never } })),
  );
}

export function useReview(tenantId: string | undefined, reviewId: string | undefined) {
  const { api } = usePortalRuntime();
  const scope = useCrossTenantScope();
  return useQuery({
    queryKey: key('review', tenantId, reviewId),
    enabled: Boolean(tenantId && reviewId),
    queryFn: () =>
      api.call<ReviewDetail>(
        api.client.GET('/game-admin/integrity-reviews/{review_id}', {
          params: { path: { review_id: reviewId! } },
          headers: scope.writeHeaders(tenantId!) as never,
        }),
      ),
  });
}

export function useVoid(tenantId: string | undefined, voidId: string | undefined) {
  const { api } = usePortalRuntime();
  const scope = useCrossTenantScope();
  return useQuery({
    queryKey: key('void', tenantId, voidId),
    enabled: Boolean(tenantId && voidId),
    queryFn: () =>
      api.call<MatchVoid>(
        api.client.GET('/game-admin/match-voids/{void_id}', { params: { path: { void_id: voidId! } }, headers: scope.writeHeaders(tenantId!) as never }),
      ),
  });
}

function useRefresh() {
  const qc = useQueryClient();
  return () => qc.invalidateQueries({ queryKey: key() });
}

export function useDismissReview() {
  const { api } = usePortalRuntime();
  const scope = useCrossTenantScope();
  const refresh = useRefresh();
  return useIdempotentMutation(
    (v: { tenantId: string; reviewId: string; note: string }, intent) =>
      api.call<ReviewDetail>(
        api.client.POST('/game-admin/integrity-reviews/{review_id}:dismiss', {
          params: { path: { review_id: v.reviewId } },
          body: { note: v.note },
          headers: { ...scope.writeHeaders(v.tenantId), ...intent } as never,
        }),
      ),
    { onSuccess: () => void refresh() },
  );
}

export function useCreateVoid() {
  const { api } = usePortalRuntime();
  const scope = useCrossTenantScope();
  const refresh = useRefresh();
  return useIdempotentMutation(
    (v: { tenantId: string; matchId: string; reviewId?: string; reasonCode: VoidReason; reasonNote: string }, intent) =>
      api.call<MatchVoid>(
        api.client.POST('/game-admin/match-voids', {
          body: { match_id: v.matchId, review_id: v.reviewId ?? null, reason_code: v.reasonCode, reason_note: v.reasonNote },
          headers: { ...scope.writeHeaders(v.tenantId), ...intent } as never,
        }),
      ),
    { onSuccess: () => void refresh() },
  );
}

export function useDecideVoid() {
  const { api } = usePortalRuntime();
  const scope = useCrossTenantScope();
  const refresh = useRefresh();
  return useIdempotentMutation(
    (v: { tenantId: string; voidId: string; decision: 'approve' | 'reject'; note?: string }, intent) =>
      v.decision === 'approve'
        ? api.call<MatchVoid>(
            api.client.POST('/game-admin/match-voids/{void_id}:approve', {
              params: { path: { void_id: v.voidId } },
              headers: { ...scope.writeHeaders(v.tenantId), ...intent } as never,
            }),
          )
        : api.call<MatchVoid>(
            api.client.POST('/game-admin/match-voids/{void_id}:reject', {
              params: { path: { void_id: v.voidId } },
              body: { note: v.note ?? '' },
              headers: { ...scope.writeHeaders(v.tenantId), ...intent } as never,
            }),
          ),
    { onSuccess: () => void refresh() },
  );
}
