// Direct calls to the public gateway with the session of a signed-in portal page (real stack, OQ F051-9): the suites
// use it to check what the server answers to a request the UI would never send (a forbidden transition, LaTeX the
// editor refuses), to read a server fact the screen does not show (releases of a content) and to soft-delete what a
// suite created. The bearer is taken from the page's own requests and kept in memory only: it is never printed,
// logged or written (AGENTS R4, R14). Requests go to `apiBaseUrl` of the portal runtime config (same gateway as the page).
import { randomBytes } from 'node:crypto';
import type { APIResponse, Page, Request } from '@playwright/test';

/** Idempotency-Key: the API takes only UUIDv7 (48-bit ms time, version 7, RFC 4122 variant). */
function uuidv7(): string {
  const b = randomBytes(16);
  b.writeUIntBE(Date.now(), 0, 6);
  b[6] = (b[6]! & 0x0f) | 0x70;
  b[8] = (b[8]! & 0x3f) | 0x80;
  const h = b.toString('hex');
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
}

export interface DirectApi {
  /** True once a bearer was seen on a gateway request of the page. */
  ready(): boolean;
  /** X-Tenant-Id the page sent last (null in the platform scope). */
  tenant(): string | null;
  /** `internal`: through the internal gateway (`/admin/*`, `/game-admin/*`), the public one otherwise. */
  call(method: string, path: string, init?: { body?: unknown; headers?: Record<string, string>; idempotent?: boolean; tenant?: string | null; internal?: boolean }): Promise<APIResponse>;
}

/** Starts capturing the bearer of `page` (call before the page sends its first API request, or reload it). */
export function directApi(page: Page): DirectApi {
  let bearer: string | null = null;
  let tenant: string | null = null;
  let config: { apiBaseUrl: string; apiInternalBaseUrl: string } | undefined;
  const onRequest = (r: Request) => {
    if (!/\/api\/v1\//.test(r.url()) || /\/auth\/portal\//.test(r.url())) return;
    const h = r.headers();
    if (h['authorization']) bearer = h['authorization'];
    if (!/\/me\/tenants/.test(r.url())) tenant = h['x-tenant-id'] ?? null;
  };
  page.on('request', onRequest);
  return {
    ready: () => bearer !== null,
    tenant: () => tenant,
    async call(method, path, init = {}) {
      if (!bearer) throw new Error('no bearer captured yet: let the page call the API first');
      const headers: Record<string, string> = { authorization: bearer, ...(init.headers ?? {}) };
      const t = init.tenant === undefined ? tenant : init.tenant;
      if (t) headers['x-tenant-id'] = t;
      if (init.idempotent) headers['idempotency-key'] = uuidv7();
      if (init.body !== undefined) headers['content-type'] ??= 'application/json';
      config ??= await page.evaluate(async () => (await (await fetch('/config.json', { cache: 'no-store' })).json()) as { apiBaseUrl: string; apiInternalBaseUrl: string });
      return page.request.fetch(`${init.internal ? config.apiInternalBaseUrl : config.apiBaseUrl}${path}`, { method, headers, data: init.body === undefined ? undefined : JSON.stringify(init.body), failOnStatusCode: false });
    },
  };
}

/** `code` of a Problem Details body (undefined when the body is not one). */
export async function problemCode(r: { json(): Promise<unknown> }): Promise<string | undefined> {
  try {
    return ((await r.json()) as { code?: string }).code;
  } catch {
    return undefined;
  }
}
