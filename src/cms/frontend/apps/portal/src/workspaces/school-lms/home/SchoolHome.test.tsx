// F143 T014 — F143-AC-08, F143-AC-09, F143-AC-11, F143-AC-12, F143-AC-13 (TC-CMS-WS-01): `/school-lms` shows the
// workspace home (no jump to the first menu); "Bắt đầu" steps from `limit=1` reads of the MOCK backend (AGENTS R17) —
// done / todo / "Chưa kiểm tra được" on an error; a step whose action is off is not shown; "Ẩn hướng dẫn" and Help →
// "Hướng dẫn bắt đầu"; 4 numbers equal to the MOCK getSchoolDashboard; a System Admin (cross-tenant) gets shortcuts only.
import { configure, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Handler } from '../../../test/mock-backend';
import { MockPortalBackend, problem, renderPortal, stopPortals } from '../../../test/portal-harness';

// whole-portal screens on a shared, throttled CPU (other agents run tests too), like liveops-mock.ts
configure({ asyncUtilTimeout: 60_000 });
vi.setConfig({ testTimeout: 600_000 });

afterEach(() => stopPortals());

const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } });
const page = (key: 'items' | 'data', rows: unknown[]) => json({ [key]: rows, page: { has_more: false, next_cursor: null, limit: 1 } });
const SCHOOL = { school_id: '0193a4d2-5555-7000-8000-000000000001', name: { vi: 'Trường TH Demo A' }, status: 'active' };
const USER = { user_id: '0193a4d2-6666-7000-8000-000000000001', user_type: 'student', status: 'active' };

/** MOCK answers of the 4 checks + the dashboard: schools ok, 1 student, 1 staff (todo), assignments 503 (unknown). */
const homeMock: Handler = (r) => {
  if (r.method !== 'GET') return undefined;
  const q = new URLSearchParams(r.search);
  if (r.path === '/tenant/schools') return page('items', q.get('status') === 'pending_review' ? [] : [SCHOOL]);
  if (r.path === '/tenant/users') return page('items', q.get('user_type') === 'student' ? [USER] : [{ ...USER, user_type: 'staff' }]);
  if (r.path === '/lms/assignments') return problem(503, 'SERVICE_UNAVAILABLE');
  if (r.path === '/lms/dashboards/school') {
    return json({
      school_id: SCHOOL.school_id,
      from: q.get('from'),
      to: q.get('to'),
      grain: 'day',
      is_partial: false,
      data_as_of: '2026-12-05T07:30:00Z',
      widgets: { assignments_open: 7, assignments_due_soon: 2, assignment_completion_rate: 0.75, safety_notifications_unacknowledged: 3 },
    });
  }
  return undefined;
};

describe('workspace C home (F143-AC-08, AC-09, AC-11, AC-13)', () => {
  it('index route shows the home with steps from the API and the 4 dashboard numbers', async () => {
    const backend = new MockPortalBackend().withSession('ad.truong.a');
    backend.overrides.push(homeMock);
    const { router } = await renderPortal({ url: '/school-lms', backend });
    const home = await screen.findByTestId('workspace-home');
    expect(router.state.location.pathname).toBe('/school-lms');
    expect(within(home).getByRole('heading', { level: 1 })).toHaveTextContent(/^Chào buổi (sáng|trưa|chiều|tối), Quản trị TH Demo A$/);

    const list = await screen.findByTestId('onboarding');
    await waitFor(() => expect(within(list).getByTestId('onboarding-step-assignment')).toHaveAttribute('data-status', 'unknown'));
    await waitFor(() => expect(within(list).getByTestId('onboarding-step-schools')).toHaveAttribute('data-status', 'done'));
    expect(within(list).getByTestId('onboarding-step-students')).toHaveAttribute('data-status', 'done');
    expect(within(list).getByTestId('onboarding-step-staff')).toHaveAttribute('data-status', 'todo');
    expect(within(list).getByTestId('onboarding-step-assignment')).toHaveTextContent('Chưa kiểm tra được');
    expect(within(list).getByTestId('onboarding-progress')).toHaveTextContent('2/4 bước');
    // limit=1 reads only (limit=2 for "a second staff member"); nothing is summed
    expect(backend.calls('GET', '/tenant/users').every((c) => ['1', '2'].includes(new URLSearchParams(c.search).get('limit') ?? ''))).toBe(true);

    const summary = await screen.findByTestId('home-summary');
    await waitFor(() => expect(within(summary).getByTestId('home-metric-open')).toHaveTextContent('7'));
    expect(within(summary).getByTestId('home-metric-due-soon')).toHaveTextContent('2');
    expect(within(summary).getByTestId('home-metric-completion')).toHaveTextContent('75');
    expect(within(summary).getByTestId('home-metric-safety')).toHaveTextContent('3');
    expect(backend.calls('GET', '/lms/dashboards/school')[0]!.search).toContain(`school_id=${SCHOOL.school_id}`);

    // shortcuts to the visible menus by group
    expect(within(home).getByTestId('home-group-school_lms.teaching')).toHaveTextContent('Bài tập');
  });

  it('a step whose view action is turned off is not shown and "x/y" counts the shown steps (F143-AC-11)', async () => {
    const backend = new MockPortalBackend().withSession('ad.truong.a');
    backend.overrides.push(homeMock);
    backend.disabledActions = ['action.school_lms.assignments.view'];
    await renderPortal({ url: '/school-lms', backend });
    const list = await screen.findByTestId('onboarding');
    await waitFor(() => expect(within(list).getByTestId('onboarding-progress')).toHaveTextContent('2/3 bước'));
    expect(within(list).queryByTestId('onboarding-step-assignment')).toBeNull();
    expect(backend.calls('GET', '/lms/assignments')).toHaveLength(0);
  });

  it('"Ẩn hướng dẫn" hides the list for this viewer; Help → "Hướng dẫn bắt đầu" brings it back (F143-AC-12)', async () => {
    const backend = new MockPortalBackend().withSession('ad.truong.a');
    backend.overrides.push(homeMock);
    const { user, router } = await renderPortal({ url: '/school-lms', backend });
    await user.click(within(await screen.findByTestId('onboarding')).getByTestId('onboarding-hide'));
    await waitFor(() => expect(screen.queryByTestId('onboarding')).toBeNull());

    await router.navigate('/school-lms/students');
    await user.click(await screen.findByTestId('help-menu'));
    await user.click(await screen.findByText('Hướng dẫn bắt đầu'));
    await waitFor(() => expect(router.state.location.pathname).toBe('/school-lms'));
    expect(await screen.findByTestId('onboarding')).toBeInTheDocument();
  });

  it('System Admin in cross-tenant scope: shortcuts only, no "Bắt đầu" nor school numbers', async () => {
    const backend = new MockPortalBackend().withSession('sa.admin');
    backend.overrides.push(homeMock);
    await renderPortal({ url: '/school-lms', backend });
    const home = await screen.findByTestId('workspace-home');
    expect(within(home).getByTestId('home-group-school_lms.people')).toBeInTheDocument();
    expect(screen.queryByTestId('onboarding')).toBeNull();
    expect(screen.queryByTestId('home-summary')).toBeNull();
    expect(backend.calls('GET', '/lms/dashboards/school')).toHaveLength(0);
  });
});
