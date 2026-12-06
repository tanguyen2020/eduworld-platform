// F144 T009, T014, T016 — page template of workspace E (Game Live Operations): every menu has one PageHeader h1 + its
// description (F144-AC-01), "Áp biện pháp" sits in the header (AC-03), filters in a labelled toolbar (AC-05), an empty
// list shows an EmptyState with one action only when the write action is enabled (AC-07, AC-08), menus without a
// screen show the placeholder (AC-09). Backend = MOCK (test/liveops-mock.ts, test/chat-safety-mock.ts, AGENTS R17).
import { configure, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { chatSafetyState, renderSafety } from '../../../test/chat-safety-mock';
import { renderLiveOps } from '../../../test/liveops-mock';
import { expectEmptyState, expectPageHeader, menuCases } from '../../../test/page-template';
import { stopPortals } from '../../../test/portal-harness';

vi.setConfig({ testTimeout: 600_000, hookTimeout: 120_000 });
configure({ asyncUtilTimeout: 60_000 });
afterEach(() => stopPortals());

const MODERATION = ['menu.live_ops.moderation_cases', 'menu.live_ops.sanctions', 'menu.live_ops.tenant_terms'];

describe('workspace E page header (F144-AC-01)', () => {
  it.each(menuCases('live_ops').map((m) => [m.label, m] as const))('%s: one h1 + description', async (_, m) => {
    if (MODERATION.includes(m.key)) await renderSafety(m.path, { account: 'sa.admin' });
    else await renderLiveOps(m.path, { account: 'sa.admin' });
    await expectPageHeader(m.label, m.description);
  });
});

describe('Biện pháp xử lý (F144-AC-03, AC-05, AC-07, AC-08)', () => {
  const empty = () => {
    const state = chatSafetyState();
    state.sanctions.length = 0;
    return state;
  };

  it('"Áp biện pháp" in the header, filters in the toolbar, empty list with one "Áp biện pháp"', async () => {
    await renderSafety('/live-ops/sanctions', { account: 'sm.antoan', state: empty() });
    const header = await expectPageHeader('Biện pháp xử lý');
    expect(within(header).getByRole('button', { name: 'Áp biện pháp' })).toBeInTheDocument();
    const bar = screen.getByRole('toolbar', { name: 'Lọc biện pháp' });
    expect(within(bar).getByRole('searchbox', { name: 'Mã học sinh' })).toBeInTheDocument();
    const box = await expectEmptyState('Chưa có biện pháp nào', 1);
    expect(within(box).getByRole('button', { name: 'Áp biện pháp' })).toBeInTheDocument();
  });

  it('write action turned off: no button in the header nor in the empty state', async () => {
    await renderSafety('/live-ops/sanctions', { account: 'sm.antoan', state: empty(), disabledActions: ['action.live_ops.sanctions.write'] });
    const header = await expectPageHeader('Biện pháp xử lý');
    await expectEmptyState('Chưa có biện pháp nào', 0);
    expect(within(header).queryByRole('button', { name: 'Áp biện pháp' })).toBeNull();
  });

  it('a student filter with no match: "no match" without action (F144 review fix)', async () => {
    const { user } = await renderSafety('/live-ops/sanctions', { account: 'sm.antoan', state: empty() });
    await expectEmptyState('Chưa có biện pháp nào', 1);
    await user.type(screen.getByRole('searchbox', { name: 'Mã học sinh' }), '00000000-0000-4000-8000-000000000999{Enter}');
    await waitFor(() => expect(screen.getByTestId('empty-state')).toHaveTextContent('Không có biện pháp phù hợp bộ lọc'));
    expect(within(screen.getByTestId('empty-state')).queryAllByRole('button')).toHaveLength(0);
  });
});

describe('Hàng đợi case kiểm duyệt (F144-AC-05, AC-07)', () => {
  it('filters in a toolbar; an empty queue says so without action', async () => {
    const state = chatSafetyState();
    state.cases.length = 0;
    await renderSafety('/live-ops/moderation-cases', { account: 'sm.antoan', state });
    await expectPageHeader('Hàng đợi case kiểm duyệt');
    expect(screen.getByRole('toolbar', { name: 'Lọc case' })).toBeInTheDocument();
    const box = await expectEmptyState('Chưa có case nào', 0);
    expect(box).not.toHaveTextContent('phù hợp');
  });
});

describe('menus without a screen (F144-AC-09)', () => {
  it('Sự cố: header + "not in this release" empty state, no button', async () => {
    const m = menuCases('live_ops').find((x) => x.key === 'menu.live_ops.incidents')!;
    await renderLiveOps(m.path, { account: 'sa.admin' });
    await expectPageHeader(m.label, m.description);
    await expectEmptyState('Màn hình này chưa có trong bản phát hành', 0);
  });
});
