// F144 T006, T014, T016 — page template of workspace A (Game Operations Console): every menu has one PageHeader h1 +
// its description (F144-AC-01), the create action sits in the header (AC-03), the filters in a labelled toolbar
// (AC-05) with the cursor "Tải thêm" kept (AC-06), an empty list shows an EmptyState with one action only when the
// edit action is enabled (AC-07, AC-08), menus without a screen show the placeholder (AC-09), sub-pages one h1 (AC-04).
// Backend = MOCK (test/game-ops-mock.ts, test only, AGENTS R17).
import { configure, fireEvent, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderGameOps } from '../../../test/game-ops-mock';
import { expectEmptyState, expectPageHeader, menuCases } from '../../../test/page-template';
import { stopPortals } from '../../../test/portal-harness';

vi.setConfig({ testTimeout: 600_000, hookTimeout: 120_000 });
configure({ asyncUtilTimeout: 60_000 });
afterEach(() => stopPortals());

describe('workspace A page header (F144-AC-01)', () => {
  it.each(menuCases('game_ops').map((m) => [m.label, m] as const))('%s: one h1 + description', async (_, m) => {
    await renderGameOps(m.path, { account: 'sa.admin' });
    await expectPageHeader(m.label, m.description);
  });
});

describe('workspace A lists (F144-AC-03, AC-05, AC-07, AC-08)', () => {
  it('Quest, chương truyện: create in the header, filters in the toolbar, empty state with one "Tạo …"', async () => {
    await renderGameOps('/game-ops/quests', { account: 'gd.thietke' });
    const header = await expectPageHeader('Quest, chương truyện');
    expect(within(header).getByRole('button', { name: 'Tạo chương truyện' })).toBeInTheDocument();
    const bar = screen.getByRole('toolbar', { name: 'Lọc danh sách cấu hình' });
    expect(within(bar).getByRole('combobox', { name: 'Trạng thái' })).toBeInTheDocument();
    const empty = await expectEmptyState('Chưa có chương truyện nào', 1);
    expect(within(empty).getByRole('button', { name: 'Tạo chương truyện' })).toBeInTheDocument();
  });

  it('edit action turned off: no create button in the header nor in the empty state', async () => {
    await renderGameOps('/game-ops/quests', { account: 'gd.thietke', disabledActions: ['action.game_ops.quests.edit'] });
    const header = await expectPageHeader('Quest, chương truyện');
    await expectEmptyState('Chưa có chương truyện nào', 0);
    expect(within(header).queryByRole('button', { name: /^Tạo/ })).toBeNull();
  });

  it('a list of several pages keeps the cursor "Tải thêm" (F144-AC-06)', async () => {
    const { backend } = await renderGameOps('/game-ops/items/items', {
      account: 'gd.thietke',
      setup: (m) => {
        for (let i = 0; i < 25; i++) m.add('items', [{ status: 'draft', payload: { item_id: `filler_${i}` } }]);
      },
    });
    await screen.findByText('filler_0');
    expect(screen.queryByTestId('empty-state')).toBeNull();
    expect(screen.queryByText('filler_24')).toBeNull();
    expect(screen.getByRole('button', { name: 'Tải thêm' })).toBeInTheDocument();
    expect(new URLSearchParams(backend.calls('GET', '/game-admin/items')[0]!.search).get('cursor')).toBeNull();
  });

  it('a filter chosen, nothing matches: "no match" with the type in lower case, no create action', async () => {
    const { user } = await renderGameOps('/game-ops/quests', { account: 'gd.thietke' });
    await expectPageHeader('Quest, chương truyện');
    await expectEmptyState('Chưa có chương truyện nào', 1);
    await user.click(within(screen.getByRole('toolbar', { name: 'Lọc danh sách cấu hình' })).getByRole('combobox', { name: 'Trạng thái' }));
    await user.click((await screen.findAllByTitle('Đã lưu trữ')).at(-1)!);
    await waitFor(() => expect(screen.getByTestId('empty-state')).toHaveTextContent('Không có chương truyện phù hợp bộ lọc'));
    expect(within(screen.getByTestId('empty-state')).queryAllByRole('button')).toHaveLength(0);
  });

  it('Duyệt & publish, nothing waiting: an empty state without action, the type inside the sentence in lower case', async () => {
    await renderGameOps('/game-ops/review', { account: 'gd.thietke' });
    await expectPageHeader('Duyệt & publish');
    const empty = await expectEmptyState('Không có bản nào chờ duyệt', 0);
    expect(empty).toHaveTextContent(/Bản [a-zà-ỹđ]+.* được gửi duyệt sẽ hiện ở đây/);
  });

  it('Sticker, GIF › Thư viện GIF: upload in the header, filters in the toolbar; empty → "Chưa có GIF nào" + one upload action, filtered → none', async () => {
    await renderGameOps('/game-ops/chat-assets/gifs', { account: 'gd.thietke' });
    const header = await expectPageHeader('Sticker, GIF');
    expect(within(header).getByRole('button', { name: 'Tải GIF lên' })).toBeInTheDocument();
    expect(screen.getByRole('toolbar', { name: 'Lọc thư viện GIF' })).toBeInTheDocument();
    const empty = await expectEmptyState('Chưa có GIF nào', 1);
    expect(within(empty).getByRole('button', { name: 'Tải GIF lên' })).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText('Lọc theo tag'), { target: { value: 'zzz' } });
    await waitFor(() => expect(screen.getByTestId('empty-state')).toHaveTextContent('Không có GIF phù hợp bộ lọc'));
    expect(within(screen.getByTestId('empty-state')).queryAllByRole('button')).toHaveLength(0);
  });

  it('Dịch nội dung game: export (primary) and import in the header', async () => {
    await renderGameOps('/game-ops/translations', { account: 'sa.admin' });
    const header = await expectPageHeader('Dịch nội dung game');
    expect(within(header).getByRole('button', { name: 'Xuất file dịch' })).toBeInTheDocument();
    expect(within(header).getByRole('button', { name: 'Nhập file dịch' })).toBeInTheDocument();
  });
});

describe('menus without a screen (F144-AC-09)', () => {
  it('Người chơi: header + "not in this release" empty state, no button', async () => {
    const m = menuCases('game_ops').find((x) => x.key === 'menu.game_ops.players')!;
    await renderGameOps(m.path, { account: 'sa.admin' });
    await expectPageHeader(m.label, m.description);
    await expectEmptyState('Màn hình này chưa có trong bản phát hành', 0);
  });
});

describe('sub-pages (F144-AC-04)', () => {
  it('create page of a config type: one h1', async () => {
    await renderGameOps('/game-ops/quests/quests/new', { account: 'gd.thietke' });
    await expectPageHeader('Tạo mới — Quest');
  });

  it('event calendar: one h1 (the menu)', async () => {
    await renderGameOps('/game-ops/events/calendar', { account: 'sa.admin' });
    await expectPageHeader('Sự kiện & mùa');
  });
});
