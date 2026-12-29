// usePermissions (F051 T033): the effective permission view of the session for menus, ActionGate and the System
// Admin tenant filter. Display only — the backend checks every request (AGENTS R20, ADR-0027).
import { ApiError } from '../shared/api/middleware/problem';
import { useMyPermissions } from '../shared/api/hooks/useMyPermissions';
import type { PermissionView } from './menuRegistry';

/** Only `system_admin` holds it (ADMIN_PORTAL §2.1 mục 4): tenant filter, `tenant_ids[]`, Tenant column. */
export const CROSS_TENANT_PERMISSION = 'platform.cross_tenant.read';

export function canReadAcrossTenants(p: PermissionView | undefined): boolean {
  return !!p?.permissions.includes(CROSS_TENANT_PERMISSION);
}

/** 401/403: the server refuses this session; any other failure (network, 429, 5xx) says nothing about its rights. */
const isRefusal = (e: unknown): boolean => e instanceof ApiError && (e.status === 401 || e.status === 403);

/**
 * `error` is what the gates may replace the page with. A failed background refresh (every `principal_cache_ttl`)
 * keeps the last view: swapping the page for an error screen unmounted the open editor and lost unsaved input.
 */
export function usePermissions() {
  const q = useMyPermissions();
  const view: PermissionView | undefined = q.data;
  return { view, isLoading: q.isPending, error: view && !isRefusal(q.error) ? null : q.error, refetch: q.refetch, crossTenant: canReadAcrossTenants(view) };
}
