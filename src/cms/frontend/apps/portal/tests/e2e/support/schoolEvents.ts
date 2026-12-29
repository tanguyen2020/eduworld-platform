// A school event of a run (@F081, real stack, OQ F051-9): created by the school admin of TH Demo A from the template assigned
// to the tenant, scheduled weeks ahead so that no student sees it start, and cancelled at the end (a school event is never
// deleted: cancelled is its end state, AGENTS R21).
import { expect } from '@playwright/test';
import { problemCode, type DirectApi } from './directApi';

const DAY = 86_400_000;

export interface RunEvent {
  event_id: string;
  name: string;
  tenant_id?: string;
}

export async function createRunEvent(api: DirectApi, stamp = Date.now().toString(36)): Promise<RunEvent> {
  // the first requests of the page (session, permissions) carry no tenant: wait for one that does
  await expect.poll(() => api.tenant(), { message: 'X-Tenant-Id of the school admin', timeout: 30_000 }).toBeTruthy();
  const listed = await api.call('GET', '/lms/event-templates?limit=100');
  expect(listed.status(), 'listEventTemplates').toBe(200);
  const template = ((await listed.json()) as { data: { template_id: string }[] }).data[0];
  expect(template, 'a template is assigned to the tenant').toBeTruthy();
  const name = `e2e-f081-${stamp}`;
  const start = new Date(Date.now() + 30 * DAY);
  const body = {
    template_id: template!.template_id,
    name: { vi: name },
    starts_at: start.toISOString(),
    ends_at: new Date(start.getTime() + 2 * DAY).toISOString(),
    audience: { grade_levels: [4] },
  };
  const r = await api.call('POST', '/lms/school-events', { body, idempotent: true });
  expect(r.status(), `createSchoolEvent ${r.status() < 300 ? '' : await problemCode(r)}`).toBeLessThan(300);
  return { ...((await r.json()) as { event_id: string; tenant_id?: string }), name };
}

export async function cancelRunEvent(api: DirectApi, eventId: string): Promise<void> {
  const r = await api.call('POST', `/lms/school-events/${eventId}:cancel`, { body: { reason: 'e2e-f081 cleanup' }, idempotent: true });
  expect(r.status(), 'cleanup: cancelSchoolEvent').toBeLessThan(300);
  const after = await api.call('GET', `/lms/school-events/${eventId}`);
  expect(((await after.json()) as { status: string }).status, 'cleanup: event cancelled').toBe('cancelled');
}
