// Helpers of the workspace D suites @F057 / @F059 (real stack, OQ F051-9): roles, UserRoles and tenant assignments read
// and cleaned up through the internal gateway with the session of the signed-in System Admin (support/directApi.ts), and
// a published platform question of its own for the assignment suite. Everything a suite creates is named
// `e2e-<feature>-<stamp>` and removed again (revoke / unassign / soft-delete, AGENTS R21); the UserRoles of a demo
// account are compared with the ones found before the run.
import { expect, type Page } from '@playwright/test';
import { fetchAllPages, type CursorPageLike } from '../../../src/shared/api/fetchAllPages';
import { problemCode, type DirectApi } from './directApi';
import { fillSingleChoice, openNewQuestion, runName, saveNewQuestion, softDeleteQuestion } from './questionEditor';

export interface RoleRow {
  role_id: string;
  code: string;
  version: number;
  is_system: boolean;
  tenant_id?: string | null;
  permission_codes: string[];
}
export interface UserRoleRow {
  user_role_id: string;
  role_id: string;
  role_code: string;
  scope_type: string;
}

/** Waits until the page sent an API request (its bearer is known to `api`). */
export const waitReady = (api: DirectApi) => expect.poll(() => api.ready(), { timeout: 60_000, message: 'the portal called the API' }).toBe(true);

/** Every page of a list, by default of the internal gateway (platform scope: no X-Tenant-Id). */
export async function listAll<T>(api: DirectApi, path: string, internal = true): Promise<T[]> {
  const { items, truncated } = await fetchAllPages<T>(async (query) => {
    const search = new URLSearchParams(Object.entries(query).map(([k, v]) => [k, String(v)]));
    const r = await api.call('GET', `${path}${path.includes('?') ? '&' : '?'}${search}`, { internal, tenant: null });
    expect(r.status(), `GET ${path}`).toBe(200);
    return (await r.json()) as CursorPageLike<T>;
  });
  expect(truncated, `GET ${path}: whole list read`).toBe(false);
  return items;
}

export const listRoles = (api: DirectApi) => listAll<RoleRow>(api, '/admin/roles');
export const listUserRoles = (api: DirectApi, userId: string) => listAll<UserRoleRow>(api, `/admin/user-roles?user_id=${userId}`);

/** Soft-deletes a role a suite created (If-Match, reason); the status, 404 when it is already gone. */
export async function deleteRole(api: DirectApi, roleId: string, reason: string): Promise<number> {
  const got = await api.call('GET', `/admin/roles/${roleId}`, { internal: true, tenant: null });
  if (got.status() === 404) return 404;
  const etag = got.headers()['etag'];
  const r = await api.call('DELETE', `/admin/roles/${roleId}?reason=${encodeURIComponent(reason)}`, { internal: true, tenant: null, headers: etag ? { 'if-match': etag } : {} });
  return r.status();
}

/** Tenants a platform record is assigned to. */
export async function assignedTenants(api: DirectApi, resourceType: string, id: string): Promise<string[]> {
  return (await listAll<{ tenant_id: string }>(api, `/admin/tenant-assignments?resource_type=${resourceType}&resource_id=${id}`)).map((a) => a.tenant_id).sort();
}

/** One step of the content workflow through the API (If-Match + Idempotency-Key). */
async function step(api: DirectApi, id: string, verb: 'transition' | 'publish', body: unknown): Promise<void> {
  const got = await api.call('GET', `/cms/learning/content/question/${id}/versions/1`, { tenant: null }); // the ETag of the VERSION, not of the question
  expect(got.status(), 'getContentVersion').toBe(200);
  const etag = got.headers()['etag'];
  const r = await api.call('POST', `/cms/learning/content/question/${id}/versions/1:${verb}`, { body, tenant: null, idempotent: true, headers: etag ? { 'if-match': etag } : {} });
  expect(r.status(), `${verb} ${JSON.stringify(body)}${r.status() < 300 ? '' : ` ${await problemCode(r)}`}`).toBeLessThan(300);
}

/**
 * A platform question of this run, written in the editor by the content admin (`author` page), approved and published by
 * the reviewer (four eyes). Returns its id; the caller soft-deletes it (`softDeleteQuestion`).
 */
export async function publishPlatformQuestion(author: { page: Page; api: DirectApi }, reviewer: DirectApi, stem: string, onCreated: (id: string) => void): Promise<string> {
  await openNewQuestion(author.page);
  await fillSingleChoice(author.page, { stem, options: ['5', '6', '7', '8'], correct: 2, grade: 4 });
  const { id } = await saveNewQuestion(author.page);
  onCreated(id);
  await step(author.api, id, 'transition', { action: 'submit_review' });
  await step(reviewer, id, 'transition', { action: 'approve' });
  await step(reviewer, id, 'publish', { change_note: runName('assignment') });
  return id;
}

/** Takes a platform question of a run away again: a released question is unpublished first, then soft-deleted (AGENTS R21). */
export async function removePlatformQuestion(api: DirectApi, id: string): Promise<number> {
  const status = await softDeleteQuestion(api, id, null);
  if (status !== 409) return status;
  const r = await api.call('POST', `/cms/learning/content/question/${id}:unpublish`, { body: { reason: 'e2e cleanup' }, tenant: null, idempotent: true });
  expect(r.status(), `unpublish ${r.status() < 300 ? '' : await problemCode(r)}`).toBeLessThan(300);
  return softDeleteQuestion(api, id, null);
}
