// F143 T022 — F143-AC-15, F143-AC-18, F143-AC-19: screens on the page template have one h1 + a plain description and,
// when the list is empty, an EmptyState with exactly one next action if that action is enabled (none when it is off).
// MOCK backend (AGENTS R17).
import { configure, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { MockPortalBackend, renderPortal, stopPortals } from '../test/portal-harness';

// whole-portal screens on a shared, throttled CPU (other agents run tests too), like liveops-mock.ts
configure({ asyncUtilTimeout: 60_000 });
vi.setConfig({ testTimeout: 600_000 });

afterEach(() => stopPortals());

const emptyPage = (key: 'items' | 'data') => new Response(JSON.stringify({ [key]: [], page: { has_more: false, next_cursor: null, limit: 20 } }), { status: 200, headers: { 'Content-Type': 'application/json' } });

describe('page template (F143-AC-18, AC-19)', () => {
  it('Học sinh theo khối: one h1 and a description', async () => {
    await renderPortal({ url: '/school-lms/students', backend: new MockPortalBackend().withSession('ad.truong.a') });
    const header = await screen.findByTestId('page-header');
    expect(within(header).getAllByRole('heading', { level: 1 })).toHaveLength(1);
    expect(within(header).getByTestId('page-description')).toHaveTextContent('Xem, tìm và hỗ trợ tài khoản học sinh');
  });
});

describe('empty state with one next action (F143-AC-15)', () => {
  const questionsEmpty = (backend: MockPortalBackend) =>
    backend.overrides.push((r) => (r.method === 'GET' && r.path === '/cms/learning/questions' ? emptyPage('data') : undefined));

  it('question bank, empty, no filter chosen: "Chưa có câu hỏi nào" with "Tạo mới" when the edit action is enabled', async () => {
    const backend = new MockPortalBackend().withSession('cm.noidung');
    questionsEmpty(backend);
    await renderPortal({ url: '/content-studio/question-bank', backend });
    const empty = await screen.findByTestId('empty-state');
    expect(empty).toHaveTextContent('Chưa có câu hỏi nào');
    expect(within(empty).getAllByRole('button')).toHaveLength(1);
    expect(within(empty).getByRole('button', { name: 'Tạo mới' })).toBeInTheDocument();
  });

  it('question bank, empty, edit action turned off: no action button', async () => {
    const backend = new MockPortalBackend().withSession('cm.noidung');
    backend.disabledActions = ['action.content_studio.question_bank.edit'];
    questionsEmpty(backend);
    await renderPortal({ url: '/content-studio/question-bank', backend });
    const empty = await screen.findByTestId('empty-state');
    await waitFor(() => expect(within(empty).queryAllByRole('button')).toHaveLength(0));
  });

  it('tenants, empty without a filter: "Chưa có tenant nào" + "Tạo tenant"; a search with no match: "no match" without action (F144)', async () => {
    const backend = new MockPortalBackend().withSession('sa.admin');
    let none = true;
    backend.overrides.push((r) => (r.method === 'GET' && r.path === '/admin/tenants' && (none || new URLSearchParams(r.search).get('q') === 'zzz') ? emptyPage('data') : undefined));
    const { user } = await renderPortal({ url: '/platform-admin/tenants', backend });
    const header = await screen.findByTestId('page-header');
    expect(within(header).getByTestId('page-description')).toHaveTextContent('Trường, đơn vị nhiều trường');
    const first = await screen.findByTestId('empty-state');
    expect(first).toHaveTextContent('Chưa có tenant nào');
    expect(within(first).getAllByRole('button')).toHaveLength(1);
    expect(within(first).getByRole('button', { name: 'Tạo tenant' })).toBeInTheDocument();
    none = false;
    const bar = screen.getByRole('toolbar', { name: 'Lọc danh sách tenant' });
    await user.type(within(bar).getByLabelText('Tìm theo mã hoặc tên'), 'zzz{Enter}');
    await waitFor(() => expect(screen.getByTestId('empty-state')).toHaveTextContent('Không có tenant phù hợp bộ lọc'));
    expect(within(screen.getByTestId('empty-state')).queryAllByRole('button')).toHaveLength(0);
  });
});
