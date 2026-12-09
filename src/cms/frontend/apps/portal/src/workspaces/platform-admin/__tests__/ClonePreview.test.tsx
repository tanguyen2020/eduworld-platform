// F057 T053 (OQ F057-1, F057-AC-07/08, ADMIN_PORTAL §3.7 step 3, MULTITENANCY §10): wizard step 3 calls
// previewTenantClone and shows the dependency tree; conflicts (with the reason and what to do) or a cut graph refuse
// "Tiếp" until a new preview is clean; `503 UNAVAILABLE` (module without preview) is said and the clone may go on;
// `403` (or any other error) stops the wizard at step 3. Backend = MOCK.
import { configure, fireEvent, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import { preloadWorkspaces, stopPortals } from '../../../test/portal-harness';
import { clonePreviewConflict, clonePreviewOk, IDS, platformState, renderPlatform } from '../../../test/platform-backend';

// whole-portal flows with several Ant Design selects are slow on the throttled shared CPU (2 workers max): a
// timed-out test leaves its portal running and the next one cannot find its tab, so the budget is generous
vi.setConfig({ testTimeout: 600_000 });
configure({ asyncUtilTimeout: 30_000 });

// cold workspace D chunk kept the first test on its skeleton past the 30 s findBy under load
beforeAll(() => preloadWorkspaces('platform_admin'));
afterEach(() => stopPortals());

type User = Awaited<ReturnType<typeof renderPlatform>>['user'];

async function choose(user: User, label: string, title: string) {
  await user.click(screen.getByRole('combobox', { name: label }));
  await user.click((await screen.findAllByTitle(title)).at(-1)!);
}

/** Opens the clone tab and fills steps 1–2 (question set of TH Demo A → Phòng GD Demo); ends on step 3. */
async function toPreview(state = platformState()) {
  const r = await renderPlatform('/platform-admin/tenant-data', { state });
  const { user } = r;
  await user.click(await screen.findByRole('tab', { name: 'Clone giữa tenant' }));
  await choose(user, 'Tenant nguồn', 'TH Demo A (th-demo-a)');
  await choose(user, 'Loại dữ liệu', 'Bộ câu hỏi');
  const ids = screen.getByRole('combobox', { name: 'Mã bản ghi (UUID)' });
  fireEvent.change(ids, { target: { value: IDS.questionSet } });
  fireEvent.keyDown(ids, { key: 'Enter', code: 'Enter', keyCode: 13 });
  await user.click(screen.getByRole('button', { name: 'Tiếp' }));
  await choose(user, 'Tenant đích', 'Phòng GD Demo (pgd-demo)');
  await user.click(screen.getByRole('button', { name: 'Tiếp' }));
  return r;
}

const next = () => screen.getByRole('button', { name: 'Tiếp' });

describe('Bước 3 xem trước đồ thị phụ thuộc (F057 T053)', () => {
  it('no conflict: tree of type + id + action, "Tiếp" goes to the run step', async () => {
    const { user } = await toPreview();
    expect(await screen.findByText('Không có xung đột: có thể sang bước Chạy.')).toBeInTheDocument();
    const graph = screen.getByRole('table', { name: 'Đồ thị phụ thuộc' });
    expect(within(graph).getByText(IDS.questionSet)).toBeInTheDocument();
    expect(within(graph).getByText(IDS.previewQuestion)).toBeInTheDocument();
    expect(within(graph).getAllByText('Clone').length).toBeGreaterThanOrEqual(2);
    expect(within(graph).getByText('Dữ liệu platform đã gán cho tenant đích — giữ tham chiếu, không clone.')).toBeInTheDocument();
    expect(screen.getByText('Sẽ clone: 2')).toBeInTheDocument();
    expect(screen.getByText('Giữ tham chiếu: 1')).toBeInTheDocument();
    expect(screen.queryByRole('table', { name: 'Xung đột cần xử lý' })).toBeNull();
    expect(next()).toBeEnabled();
    await user.click(next());
    expect(await screen.findByRole('button', { name: 'Chạy clone' })).toBeInTheDocument();
  });

  it('conflict blocks "Tiếp" with the reason and what to do; after the fix a new preview lets the clone go on', async () => {
    const state = platformState();
    state.clonePreview = clonePreviewConflict();
    const { user, backend } = await toPreview(state);
    expect(await screen.findByText('Có 1 xung đột: chưa thể chạy clone.')).toBeInTheDocument();
    const conflicts = screen.getByRole('table', { name: 'Xung đột cần xử lý' });
    expect(within(conflicts).getByText(IDS.previewMedia)).toBeInTheDocument();
    expect(within(conflicts).getByText('Dữ liệu platform này chưa được gán cho tenant đích.')).toBeInTheDocument();
    expect(within(conflicts).getByText('Gán dữ liệu này cho tenant đích trước (tab “Gán cho tenant”), rồi bấm “Xem trước lại”.')).toBeInTheDocument();
    // the conflict sits under its root record (the question set of the request)
    expect(within(conflicts).getByText(IDS.questionSet)).toBeInTheDocument();
    expect(next()).toBeDisabled();
    expect(backend.calls('POST', '/admin/tenant-clones')).toHaveLength(0);

    // the platform media is assigned to the target tenant: a new preview is clean
    state.clonePreview = clonePreviewOk();
    await user.click(screen.getByRole('button', { name: 'Xem trước lại' }));
    expect(await screen.findByText('Không có xung đột: có thể sang bước Chạy.')).toBeInTheDocument();
    expect(backend.calls('POST', '/admin/tenant-clones:preview')).toHaveLength(2);
    await waitFor(() => expect(next()).toBeEnabled());
  });

  it('truncated graph is treated as a conflict: notice + "Tiếp" refused', async () => {
    const state = platformState();
    state.clonePreview = { ...clonePreviewOk(), truncated: true };
    await toPreview(state);
    expect(await screen.findByText('Đồ thị phụ thuộc quá lớn (hơn 5000 mục) nên đã bị cắt: chưa thể chạy clone.')).toBeInTheDocument();
    expect(screen.getByText(/chia danh sách bản ghi thành nhiều lần clone nhỏ hơn/)).toBeInTheDocument();
    expect(screen.queryByText('Không có xung đột: có thể sang bước Chạy.')).toBeNull();
    expect(next()).toBeDisabled();
  });

  it('503 UNAVAILABLE (module without preview): said on screen, the clone may go on', async () => {
    const state = platformState();
    state.clonePreview = { status: 503, code: 'UNAVAILABLE' };
    const { user, backend } = await toPreview(state);
    expect(await screen.findByText('Loại dữ liệu này chưa hỗ trợ xem trước phụ thuộc.')).toBeInTheDocument();
    // POST without Idempotency-Key: not retried by the apiClient
    expect(backend.calls('POST', '/admin/tenant-clones:preview')).toHaveLength(1);
    expect(next()).toBeEnabled();
    await user.click(next());
    expect(await screen.findByRole('button', { name: 'Chạy clone' })).toBeInTheDocument();
  });

  it('403: the Problem is shown and the wizard stays on step 3', async () => {
    const state = platformState();
    state.clonePreview = { status: 403, code: 'PERMISSION_DENIED' };
    const { backend } = await toPreview(state);
    expect(await screen.findByText('Chưa xem trước được nên chưa thể chạy clone. Kiểm tra quyền hoặc bấm “Xem trước lại”.')).toBeInTheDocument();
    expect(screen.getByText('Bạn không có quyền thực hiện thao tác này.')).toBeInTheDocument();
    expect(next()).toBeDisabled();
    expect(screen.queryByRole('button', { name: 'Chạy clone' })).toBeNull();
    expect(backend.calls('POST', '/admin/tenant-clones')).toHaveLength(0);
  });
});
