// F143 T021 — F143-AC-18: PageHeader has exactly one h1, the description and the actions; ListToolbar is a named
// toolbar with filters left and actions right.
import { render, screen, within } from '@testing-library/react';
import { Button, Input } from 'antd';
import { describe, expect, it } from 'vitest';
import { ListToolbar } from './ListToolbar';
import { PageHeader } from './PageHeader';

describe('page template (F143-AC-18)', () => {
  it('PageHeader: one h1, description, actions', () => {
    render(<PageHeader title="Học sinh" titleId="t1" description="Mô tả ngắn." extra={<Button type="primary">Nhập</Button>} />);
    const header = screen.getByTestId('page-header');
    expect(within(header).getAllByRole('heading', { level: 1 })).toHaveLength(1);
    expect(within(header).getByRole('heading', { level: 1 })).toHaveAttribute('id', 't1');
    expect(within(header).getByTestId('page-description')).toHaveTextContent('Mô tả ngắn.');
    expect(within(header).getByRole('button', { name: 'Nhập' })).toBeInTheDocument();
  });

  it('PageHeader without description renders no paragraph', () => {
    render(<PageHeader title="Học sinh" />);
    expect(screen.queryByTestId('page-description')).toBeNull();
  });

  it('ListToolbar: named toolbar with filters and actions', () => {
    render(
      <ListToolbar label="Lọc danh sách" actions={<Button>Xuất</Button>}>
        <Input aria-label="Tìm" />
      </ListToolbar>,
    );
    const bar = screen.getByRole('toolbar', { name: 'Lọc danh sách' });
    expect(within(bar).getByRole('textbox', { name: 'Tìm' })).toBeInTheDocument();
    expect(within(bar).getByRole('button', { name: 'Xuất' })).toBeInTheDocument();
  });
});
