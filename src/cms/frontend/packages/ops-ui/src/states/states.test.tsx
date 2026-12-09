// F143 T019 — F143-AC-14, F143-AC-16, F143-AC-17 (TC-UI-005): EmptyState (decorative icon hidden, title, description,
// at most one action), the default empty state of tables via OpsThemeProvider, PageSkeleton (aria-busy + "Đang tải"),
// ErrorState (plain text, trace id, retry).
import { fireEvent, screen } from '@testing-library/react';
import { Button, Table } from 'antd';
import { describe, expect, it, vi } from 'vitest';
import { renderOps } from '../test/render';
import { EmptyState } from './EmptyState';
import { ErrorState } from './ErrorState';
import { LoadingStatus } from './LoadingStatus';
import { PageSkeleton } from './PageSkeleton';

describe('page states (F143)', () => {
  it('F143-AC-14 EmptyState: title, description, one action; the icon is decorative', async () => {
    await renderOps(<EmptyState title="Chưa có bài giao nào" description="Giao bài cho một khối." action={<Button>Tạo bài giao</Button>} />);
    const box = screen.getByTestId('empty-state');
    expect(box).toHaveTextContent('Chưa có bài giao nào');
    expect(box).toHaveTextContent('Giao bài cho một khối.');
    expect(screen.getAllByRole('button')).toHaveLength(1);
    expect(box.querySelector('[aria-hidden="true"]')).not.toBeNull();
  });

  it('F143-AC-14 an empty table shows the friendly default instead of a bare "Trống"', async () => {
    await renderOps(<Table columns={[{ title: 'Tên', dataIndex: 'name' }]} dataSource={[]} />);
    expect(screen.getByTestId('empty-state')).toHaveTextContent('Chưa có dữ liệu');
  });

  it('F143-AC-16 PageSkeleton is busy and named "Đang tải"', async () => {
    await renderOps(<PageSkeleton />);
    const s = screen.getByRole('status', { name: 'Đang tải' });
    expect(s).toHaveAttribute('aria-busy', 'true');
  });

  it('LoadingStatus is a named status; the Spin div carries no aria-label (axe aria-prohibited-attr)', async () => {
    const { container } = await renderOps(<LoadingStatus />);
    const s = screen.getByRole('status', { name: 'Đang tải' });
    expect(s).toHaveAttribute('aria-busy', 'true');
    expect(s.querySelector('.ant-spin')).not.toBeNull();
    expect(container.querySelector('.ant-spin[aria-label]')).toBeNull();
  });

  it('LoadingStatus takes the caller label and spinner size', async () => {
    await renderOps(<LoadingStatus label="Đang khôi phục phiên làm việc" size="large" />);
    expect(screen.getByRole('status', { name: 'Đang khôi phục phiên làm việc' }).querySelector('.ant-spin-lg')).not.toBeNull();
  });

  it('F143-AC-17 ErrorState: plain text, trace id and a retry button', async () => {
    const retry = vi.fn();
    await renderOps(<ErrorState traceId="trace-1" onRetry={retry} />);
    const alert = screen.getByRole('alert');
    expect(alert).toHaveTextContent('Chưa tải được trang');
    expect(alert).toHaveTextContent('Mã theo dõi: trace-1');
    fireEvent.click(screen.getByRole('button', { name: 'Thử lại' }));
    expect(retry).toHaveBeenCalledTimes(1);
  });
});
