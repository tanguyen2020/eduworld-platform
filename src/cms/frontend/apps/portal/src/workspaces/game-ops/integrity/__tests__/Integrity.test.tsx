// F142 T042 — "Vi phạm thi đấu" (/game-ops/integrity). Backend = MOCK (per-test overrides of the portal MOCK backend,
// test only, AGENTS R17): it answers the nine /game-admin integrity operations with fixtures and records the requests.
// It enforces NO authorization, voidability or four-eyes rule — module competition does (integration tests F142).
// AC-28: keyset table + "Tải thêm", status/mode filters, voidable-until column, detail drawer with timeline + signals,
//        403 page for a user without competition.integrity.read (the screen never loads).
// AC-29: void request form (reason + 10–1000 counter), one Idempotency-Key per click, X-Tenant-Id of the row; approve
//        hidden from the requester and shown to a second System Admin.
// AC-30: errors by code + trace_id; void detail with the state of every effect.
import { configure, fireEvent, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { GAME_ACCOUNTS, renderGameOps } from '../../../../test/game-ops-mock';
import { cursorPage, TENANTS, type MockPortalBackend, type RecordedRequest } from '../../../../test/mock-backend';
import { problem, stopPortals } from '../../../../test/portal-harness';

vi.setConfig({ testTimeout: 600_000, hookTimeout: 120_000 });
configure({ asyncUtilTimeout: 60_000 });
afterEach(() => stopPortals());

/** The antd dialog whose title (or confirm content) is text: found by its text, then its role="dialog" container. */
async function dialogWith(text: string | RegExp): Promise<HTMLElement> {
  const el = await screen.findByText(text);
  const box = el.closest('[role="dialog"]');
  if (!(box instanceof HTMLElement)) throw new Error('no dialog around ' + String(text));
  return box;
}

const TENANT = '0193a4d2-7000-7000-8000-00000000aa01';
const MATCH = '0193a4d2-7000-7000-8000-00000000bb01';
// requested_by/decided_by carry the EduWorld user_id (getMe), which is NOT the token `sub` (Keycloak id): the MOCK
// getMe answers ME for sa.admin while its token sub stays ME_SUB, so the four-eyes check cannot pass by comparing sub.
const ME = '0193a4d2-2222-7000-8000-000000000003'; // EduWorld user_id of the MOCK sa.admin
const ME_SUB = '0193a4d2-1111-7000-8000-000000000003'; // token sub of the MOCK sa.admin
const OTHER = '0193a4d2-1111-7000-8000-0000000000ff';

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

function review(i: number, over: Record<string, unknown> = {}) {
  const id = `0193a4d2-7000-7000-8000-0000000c${String(i).padStart(4, '0')}`;
  return {
    review_id: id,
    tenant_id: TENANT,
    match_id: MATCH,
    mode: 'battle_1v1',
    ranked: true,
    tournament_id: null,
    subject_id: '0193a4d2-7000-7000-8000-00000000cc01',
    grade_level: 7,
    season_id: '0193a4d2-7000-7000-8000-00000000dd01',
    match_ended_at: '2026-12-01T03:00:00Z',
    status: 'open',
    source: 'signals',
    signal_counts: [{ signal_type: 'fast_answer', count: 2 }],
    score_total: 12.5,
    voidable_until: '2026-12-15T03:00:00Z',
    void_id: null,
    participants: [
      { student_id: '0193a4d2-7000-7000-8000-00000000ee01', nickname: 'Cá Heo', school_id: '0193a4d2-7000-7000-8000-00000000ff01', tenant_id: TENANT, team_no: 0 },
    ],
    created_at: `2026-12-01T03:0${i % 10}:00Z`,
    updated_at: '2026-12-01T03:00:00Z',
    ...over,
  };
}

const detail = (r: ReturnType<typeof review>) => ({
  ...r,
  timeline: [{ question_no: 1, shown_at: '2026-12-01T02:50:00Z', answers: [{ student_id: r.participants[0]!.student_id, answered_at: '2026-12-01T02:50:00.3Z', correct: true, latency_ms: 300 }] }],
  signals: [{ signal_id: '0193a4d2-7000-7000-8000-0000000a0001', student_id: r.participants[0]!.student_id, signal_type: 'fast_answer', score: 6, evidence_summary: 'run=3, elapsed_ms=300', created_at: r.created_at }],
  resolution: null,
});

function matchVoid(over: Record<string, unknown> = {}) {
  return {
    void_id: '0193a4d2-7000-7000-8000-0000000d0001',
    tenant_id: TENANT,
    match_id: MATCH,
    review_id: null,
    mode: 'battle_1v1',
    season_id: '0193a4d2-7000-7000-8000-00000000dd01',
    tournament_id: null,
    tournament_node_id: null,
    reason_code: 'answer_timing',
    reason_note: 'Ba câu trả lời dưới 300 ms liên tiếp.',
    status: 'pending_approval',
    requested_by: OTHER,
    requested_at: '2026-12-02T03:00:00Z',
    decided_by: null,
    decided_at: null,
    decision_note: null,
    effects: null,
    ...over,
  };
}

/** `sub` of the MOCK bearer token of a recorded request (fakeJwt payload, base64url JSON). */
function tokenSub(r: RecordedRequest): string | undefined {
  const part = (r.headers.authorization ?? '').replace(/^Bearer /, '').split('.')[1];
  if (!part) return undefined;
  return (JSON.parse(atob(part.replace(/-/g, '+').replace(/_/g, '/'))) as { sub?: string }).sub;
}

/** Installs the MOCK answers of the integrity operations; returns the fixture lists so a test can change them. */
function integrityMock(b: MockPortalBackend, reviews: ReturnType<typeof review>[], voids: ReturnType<typeof matchVoid>[], extra?: (r: RecordedRequest) => Response | undefined) {
  b.overrides.unshift((r) => {
    const fromExtra = extra?.(r);
    if (fromExtra) return fromExtra;
    if (r.method === 'GET' && r.path === '/auth/me' && tokenSub(r) === ME_SUB)
      return json(200, { user_id: ME, user_type: 'staff', status: 'active', roles: [], display_name: 'Quản trị hệ thống' });
    const q = new URLSearchParams(r.search);
    if (r.method === 'GET' && r.path === '/game-admin/integrity-reviews') {
      const st = q.get('status');
      return json(200, cursorPage(reviews.filter((x) => !st || x.status === st), q, 'data'));
    }
    const rid = /^\/game-admin\/integrity-reviews\/([^/:]+)$/.exec(r.path);
    if (r.method === 'GET' && rid) {
      const x = reviews.find((y) => y.review_id === rid[1]);
      return x ? json(200, detail(x)) : problem(404, 'NOT_FOUND');
    }
    if (r.method === 'GET' && r.path === '/game-admin/match-voids') {
      const st = q.get('status');
      return json(200, cursorPage(voids.filter((x) => !st || x.status === st), q, 'data'));
    }
    const vid = /^\/game-admin\/match-voids\/([^/:]+)$/.exec(r.path);
    if (r.method === 'GET' && vid) {
      const x = voids.find((y) => y.void_id === vid[1]);
      return x ? json(200, x) : problem(404, 'NOT_FOUND');
    }
    if (r.method === 'POST' && r.path === '/game-admin/match-voids') return json(202, matchVoid({ requested_by: ME }));
    if (r.method === 'POST' && /:approve$/.test(r.path)) return json(200, matchVoid({ status: 'approved', decided_by: ME }));
    if (r.method === 'POST' && /:reject$/.test(r.path)) return json(200, matchVoid({ status: 'rejected', decided_by: ME }));
    if (r.method === 'POST' && /:dismiss$/.test(r.path)) return json(200, detail(review(1, { status: 'dismissed' })));
    return undefined;
  });
}

describe('Vi phạm thi đấu — queue (F142-AC-28)', () => {
  it('shows the open reviews, loads the next cursor page and filters by status; the voidable-until column', async () => {
    const reviews = Array.from({ length: 25 }, (_, i) => review(i + 1));
    reviews[3] = review(4, { voidable_until: null });
    const { backend } = await renderGameOps('/game-ops/integrity', { account: 'sa.admin', setup: (_m, b) => integrityMock(b, reviews, []) });
    const table = await screen.findByTestId('integrity-reviews');
    await waitFor(() => expect(within(table).getAllByRole('row').length).toBeGreaterThan(20));
    expect(within(table).getAllByText('Còn vô hiệu được tới').length).toBeGreaterThan(0);
    expect(within(table).getAllByText('Đã hết hạn').length).toBe(1);
    const first = backend.calls('GET', '/game-admin/integrity-reviews')[0]!;
    expect(new URLSearchParams(first.search).get('status')).toBe('open');
    fireEvent.click(screen.getByRole('button', { name: 'Tải thêm' }));
    await waitFor(() => expect(backend.calls('GET', '/game-admin/integrity-reviews').some((c) => new URLSearchParams(c.search).get('cursor') === 'c20')).toBe(true));
    await waitFor(() => expect(within(table).getAllByRole('row').length).toBeGreaterThan(25));
  });

  it('opens the detail drawer: server timeline and signal summaries, read in the tenant of the row', async () => {
    const r = review(1);
    const { backend } = await renderGameOps('/game-ops/integrity', { account: 'sa.admin', setup: (_m, b) => integrityMock(b, [r], []) });
    fireEvent.click(await screen.findByRole('button', { name: 'Mở' }));
    const drawer = await screen.findByTestId('integrity-review-drawer');
    expect(await within(drawer).findByTestId('integrity-timeline')).toHaveTextContent('Câu 1');
    expect(within(drawer).getByText(/run=3, elapsed_ms=300/)).toBeInTheDocument();
    expect(within(drawer).getAllByText('Cá Heo').length).toBeGreaterThan(0);
    const get = backend.calls('GET', `/game-admin/integrity-reviews/${r.review_id}`)[0]!;
    expect(get.headers['x-tenant-id']).toBe(TENANT);
  });

  it('a user without competition.integrity.read gets the 403 page and the screen never asks the server', async () => {
    const { backend } = await renderGameOps('/game-ops/integrity', { account: 'gd.thietke' });
    expect(GAME_ACCOUNTS['gd.thietke']!.perms.platform!.permissions).not.toContain('competition.integrity.read');
    expect(await screen.findByText('Không có quyền truy cập')).toBeInTheDocument();
    expect(screen.queryByTestId('integrity-page')).toBeNull();
    expect(backend.calls('GET', '/game-admin/integrity-reviews')).toHaveLength(0);
  });
});

describe('Vi phạm thi đấu — void request and four-eyes (F142-AC-29)', () => {
  it('the form counts 10–1000 characters and sends one Idempotency-Key with the X-Tenant-Id of the row', async () => {
    const r = review(1);
    const { backend } = await renderGameOps('/game-ops/integrity', { account: 'sa.admin', setup: (_m, b) => integrityMock(b, [r], []) });
    fireEvent.click(await screen.findByRole('button', { name: 'Mở' }));
    const drawer = await screen.findByTestId('integrity-review-drawer');
    fireEvent.click(await within(drawer).findByRole('button', { name: 'Đề xuất vô hiệu' }));
    const dialog = await dialogWith('Đề xuất vô hiệu trận');
    const note = within(dialog).getByLabelText('Mô tả bằng chứng');
    fireEvent.change(note, { target: { value: 'quá ngắn' } });
    expect(within(dialog).getByText('8/1000 ký tự (tối thiểu 10)')).toBeInTheDocument();
    expect(within(dialog).getByRole('button', { name: 'Gửi' })).toBeDisabled();
    fireEvent.change(note, { target: { value: 'Ba câu trả lời dưới 300 ms liên tiếp.' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Gửi' }));
    await waitFor(() => expect(backend.calls('POST', '/game-admin/match-voids')).toHaveLength(1));
    const post = backend.calls('POST', '/game-admin/match-voids')[0]!;
    expect(post.headers['idempotency-key']).toMatch(/^[0-9a-f-]{36}$/);
    expect(post.headers['x-tenant-id']).toBe(TENANT);
    expect(post.body).toEqual({ match_id: MATCH, review_id: r.review_id, reason_code: 'answer_timing', reason_note: 'Ba câu trả lời dưới 300 ms liên tiếp.' });
  });

  it('hides approve/reject from the requester and shows them to a second System Admin', async () => {
    const mine = matchVoid({ void_id: '0193a4d2-7000-7000-8000-0000000d0002', requested_by: ME });
    const theirs = matchVoid();
    const { backend } = await renderGameOps('/game-ops/integrity', { account: 'sa.admin', setup: (_m, b) => integrityMock(b, [], [mine, theirs]) });
    fireEvent.click(await screen.findByRole('tab', { name: 'Đề xuất vô hiệu' }));
    const table = await screen.findByTestId('integrity-voids');
    const opens = await within(table).findAllByRole('button', { name: 'Mở' });
    fireEvent.click(opens[0]!);
    let drawer = await screen.findByTestId('integrity-void-drawer');
    expect(await within(drawer).findByTestId('integrity-own-request')).toBeInTheDocument();
    expect(within(drawer).queryByRole('button', { name: 'Duyệt vô hiệu' })).toBeNull();
    fireEvent.click(within(drawer).getByRole('button', { name: /close|Close|Đóng/ }));
    fireEvent.click(opens[1]!);
    drawer = await screen.findByTestId('integrity-void-drawer');
    fireEvent.click(await within(drawer).findByRole('button', { name: 'Duyệt vô hiệu' }));
    const confirm = await dialogWith(/^Duyệt vô hiệu trận này?/);
    fireEvent.click(within(confirm).getByRole('button', { name: 'Duyệt vô hiệu' }));
    await waitFor(() => expect(backend.calls('POST', `/game-admin/match-voids/${theirs.void_id}:approve`)).toHaveLength(1));
    const post = backend.calls('POST', `/game-admin/match-voids/${theirs.void_id}:approve`)[0]!;
    expect(post.headers['idempotency-key']).toBeTruthy();
    expect(post.headers['x-tenant-id']).toBe(TENANT);
  });
});

describe('Vi phạm thi đấu — errors and effects (F142-AC-30)', () => {
  it('a 409 MATCH_VOID_EXISTS is shown by its code with the trace_id', async () => {
    const r = review(1);
    await renderGameOps('/game-ops/integrity', {
      account: 'sa.admin',
      setup: (_m, b) =>
        integrityMock(b, [r], [], (req) =>
          req.method === 'POST' && req.path === '/game-admin/match-voids' ? problem(409, 'MATCH_VOID_EXISTS', { trace_id: 'trace-f142-0001' }) : undefined,
        ),
    });
    fireEvent.click(await screen.findByRole('button', { name: 'Mở' }));
    const drawer = await screen.findByTestId('integrity-review-drawer');
    fireEvent.click(await within(drawer).findByRole('button', { name: 'Đề xuất vô hiệu' }));
    const dialog = await dialogWith('Đề xuất vô hiệu trận');
    fireEvent.change(within(dialog).getByLabelText('Mô tả bằng chứng'), { target: { value: 'Ba câu trả lời dưới 300 ms liên tiếp.' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Gửi' }));
    expect(await within(dialog).findByText('Trận này đã có đề xuất vô hiệu đang chờ hoặc đã được vô hiệu.')).toBeInTheDocument();
    expect(within(dialog).getByText(/trace-f142-0001/)).toBeInTheDocument();
  });

  it('the void detail shows every effect, the game compensation state included', async () => {
    const v = matchVoid({
      status: 'approved',
      decided_by: OTHER,
      effects: {
        points_entries: 2,
        rating_recomputes: [{ student_id: '0193a4d2-7000-7000-8000-00000000ee01', mode: 'battle_1v1', subject_id: '0193a4d2-7000-7000-8000-00000000cc01', status: 'done', matches_replayed: 3 }],
        bracket_annotated: false,
        event_published: true,
        game_compensation: { status: 'unavailable' },
      },
    });
    await renderGameOps('/game-ops/integrity', { account: 'sa.admin', setup: (_m, b) => integrityMock(b, [], [v]) });
    fireEvent.click(await screen.findByRole('tab', { name: 'Đề xuất vô hiệu' }));
    const status = await screen.findAllByLabelText('Trạng thái');
    fireEvent.mouseDown(status[status.length - 1]!);
    fireEvent.click(await screen.findByTitle('Đã duyệt'));
    fireEvent.click(await within(await screen.findByTestId('integrity-voids')).findByRole('button', { name: 'Mở' }));
    const effects = await screen.findByTestId('integrity-void-effects');
    expect(effects).toHaveTextContent('Bút toán bù điểm thi đấu: 2');
    expect(effects).toHaveTextContent('Chưa đọc được (module game không phản hồi)');
    expect(within(effects).getByText('Xong')).toBeInTheDocument();
  });
});

describe('Vi phạm thi đấu — tenant names and nicknames (F142 polish)', () => {
  it('the Tenant column of both tabs shows the tenant name from listTenants, a plain short label for an unknown tenant', async () => {
    const known = review(1, { tenant_id: TENANTS.thDemoA.tenant_id });
    const unknown = review(2); // TENANT is not in listTenants
    const voids = [matchVoid({ tenant_id: TENANTS.thDemoA.tenant_id }), matchVoid({ void_id: '0193a4d2-7000-7000-8000-0000000d0002' })];
    await renderGameOps('/game-ops/integrity', { account: 'sa.admin', setup: (_m, b) => integrityMock(b, [known, unknown], voids) });
    const table = await screen.findByTestId('integrity-reviews');
    expect(await within(table).findByText('TH Demo A')).toBeInTheDocument();
    expect(within(table).getByText('Tenant …0000aa01')).toBeInTheDocument();
    expect(table.querySelector('code')).toBeNull(); // never the id chip
    fireEvent.click(await screen.findByRole('tab', { name: 'Đề xuất vô hiệu' }));
    const vtable = await screen.findByTestId('integrity-voids');
    expect(await within(vtable).findByText('TH Demo A')).toBeInTheDocument();
    expect(within(vtable).getByText('Tenant …0000aa01')).toBeInTheDocument();
    expect(vtable.querySelector('code')).toBeNull();
  });

  it('the rating recomputes of a void show the player nickname, a short label when the server has none', async () => {
    const v = matchVoid({
      status: 'approved',
      decided_by: OTHER,
      effects: {
        points_entries: 2,
        rating_recomputes: [
          { student_id: '0193a4d2-7000-7000-8000-00000000ee01', nickname: 'Cá Heo', mode: 'battle_1v1', subject_id: '0193a4d2-7000-7000-8000-00000000cc01', status: 'pending', matches_replayed: 0 },
          { student_id: '0193a4d2-7000-7000-8000-00000000ee02', mode: 'battle_1v1', subject_id: '0193a4d2-7000-7000-8000-00000000cc01', status: 'done', matches_replayed: 3 },
        ],
        bracket_annotated: false,
        event_published: true,
        game_compensation: { status: 'done' },
      },
    });
    await renderGameOps('/game-ops/integrity', { account: 'sa.admin', setup: (_m, b) => integrityMock(b, [], [v]) });
    fireEvent.click(await screen.findByRole('tab', { name: 'Đề xuất vô hiệu' }));
    const status = await screen.findAllByLabelText('Trạng thái');
    fireEvent.mouseDown(status[status.length - 1]!);
    fireEvent.click(await screen.findByTitle('Đã duyệt'));
    fireEvent.click(await within(await screen.findByTestId('integrity-voids')).findByRole('button', { name: 'Mở' }));
    const effects = await screen.findByTestId('integrity-void-effects');
    expect(await within(effects).findByText('Cá Heo')).toBeInTheDocument();
    expect(within(effects).getByText('Học sinh …0000ee02')).toBeInTheDocument();
    expect(within(effects).queryByText('0000ee01')).toBeNull();
  });
});
