// F144 T007, T014, T016 — page template of workspace B (Soạn nội dung học tập): every menu has one PageHeader h1 + its
// description (F144-AC-01), the main action sits in the header (AC-03), the filters in a labelled toolbar with the list
// actions at its end (AC-05), an empty list shows an EmptyState with one action only when the action is enabled
// (AC-07, AC-08), sub-pages one h1 (AC-04). Backend = MOCK (mock-publishing.ts + empty pages, test only, AGENTS R17).
import { configure, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { MockPublishing } from '../../../test/mock-publishing';
import { expectEmptyState, expectPageHeader, menuCases, withEmptyLists } from '../../../test/page-template';
import { MockPortalBackend, renderPortal, stopPortals } from '../../../test/portal-harness';

vi.setConfig({ testTimeout: 600_000, hookTimeout: 120_000 });
configure({ asyncUtilTimeout: 60_000 });
afterEach(() => stopPortals());

async function open(url: string, disabledActions: string[] = []) {
  const backend = new MockPortalBackend().withSession('cm.noidung');
  backend.disabledActions = disabledActions;
  new MockPublishing(backend);
  withEmptyLists(backend);
  return renderPortal({ url, backend });
}

describe('workspace B page header (F144-AC-01)', () => {
  it.each(menuCases('content_studio').map((m) => [m.label, m] as const))('%s: one h1 + description', async (_, m) => {
    await open(m.path);
    await expectPageHeader(m.label, m.description);
  });
});

describe('workspace B lists (F144-AC-03, AC-05, AC-07, AC-08)', () => {
  it('Hoạt động học tập: "Tạo hoạt động" in the header, filters in the toolbar, empty list with one action', async () => {
    await open('/content-studio/activities');
    const header = await expectPageHeader('Hoạt động học tập');
    expect(within(header).getByRole('button', { name: 'Tạo hoạt động' })).toBeInTheDocument();
    const bar = screen.getByRole('toolbar', { name: 'Lọc hoạt động' });
    expect(within(bar).getByRole('combobox', { name: 'Loại' })).toBeInTheDocument();
    const empty = await expectEmptyState('Chưa có hoạt động nào', 1);
    expect(within(empty).getByRole('button', { name: 'Tạo hoạt động' })).toBeInTheDocument();
  });

  it('Ngân hàng câu hỏi, no filter chosen: "Chưa có câu hỏi nào" + one "Tạo mới"; a filter chosen: "no match", no action', async () => {
    const { user } = await open('/content-studio/question-bank');
    await expectPageHeader('Ngân hàng câu hỏi');
    const empty = await expectEmptyState('Chưa có câu hỏi nào', 1);
    expect(empty).not.toHaveTextContent('phù hợp bộ lọc');
    expect(within(empty).getByRole('button', { name: 'Tạo mới' })).toBeInTheDocument();
    const bar = screen.getByRole('toolbar', { name: 'Lọc danh sách' });
    await user.type(within(bar).getByRole('searchbox', { name: 'Tìm theo từ khóa (không cần dấu)' }), 'zzz{Enter}');
    await waitFor(() => expect(screen.getByTestId('empty-state')).toHaveTextContent('Không có câu hỏi phù hợp bộ lọc'));
    expect(within(screen.getByTestId('empty-state')).queryAllByRole('button')).toHaveLength(0);
  });

  it('Bài học, no filter chosen: the empty state names the type in lower case', async () => {
    await open('/content-studio/lessons');
    await expectEmptyState('Chưa có bài học nào', 1);
  });

  it('Video, audio, media: "Tải lên" in the header and in the empty state; none when upload is off', async () => {
    await open('/content-studio/media');
    const header = await expectPageHeader('Video, audio, media');
    expect(within(header).getByRole('button', { name: 'Tải lên' })).toBeInTheDocument();
    expect(screen.getByRole('toolbar', { name: 'Lọc media' })).toBeInTheDocument();
    await expectEmptyState('Chưa có media nào', 1);
    stopPortals();
    await open('/content-studio/media', ['action.content_studio.media.upload']);
    const again = await expectPageHeader('Video, audio, media');
    await expectEmptyState('Chưa có media nào', 0);
    expect(within(again).queryByRole('button', { name: 'Tải lên' })).toBeNull();
  });

  it('Duyệt và xem trước: filters + bulk approval in the toolbar; empty queue without action', async () => {
    await open('/content-studio/reviews');
    await expectPageHeader('Duyệt và xem trước');
    const bar = screen.getByRole('toolbar', { name: 'Lọc nội dung chờ duyệt' });
    expect(within(bar).getByRole('button', { name: /Duyệt hàng loạt/ })).toBeInTheDocument();
    await expectEmptyState('Không có nội dung chờ duyệt', 0);
  });

  it('Chấm lại hệ thống: version id in the toolbar, empty state asks for a version', async () => {
    await open('/content-studio/regrade');
    await expectPageHeader('Chấm lại hệ thống');
    expect(screen.getByRole('toolbar', { name: 'Chọn phiên bản' })).toBeInTheDocument();
    await expectEmptyState('Chưa có yêu cầu chấm lại', 0);
  });

  it('Mô phỏng: read-only list, empty state without action', async () => {
    await open('/content-studio/simulations');
    await expectPageHeader('Mô phỏng');
    await expectEmptyState('Chưa có template mô phỏng', 0);
  });
});

describe('sub-pages (F144-AC-04)', () => {
  it('question import: one h1', async () => {
    await open('/content-studio/question-bank/import');
    await expectPageHeader('Nhập câu hỏi');
  });
});
