// ListToolbar stories (F143, F050-AC-18): light / dark / compact.
import type { Meta, StoryObj } from '@storybook/react';
import { Button, Input } from 'antd';
import { SearchSelect } from '../select/SearchSelect';
import { ListToolbar } from './ListToolbar';

const meta: Meta<typeof ListToolbar> = {
  title: 'ops-ui/layout/ListToolbar',
  component: ListToolbar,
  render: () => (
    <ListToolbar label="Lọc danh sách" actions={<Button>Xuất tệp</Button>}>
      <Input.Search placeholder="Tìm theo tên" aria-label="Tìm theo tên" style={{ maxWidth: 'var(--ew-layout-sider-expanded)' }} />
      <SearchSelect aria-label="Khối" placeholder="Khối" options={[{ value: 3, label: 'Khối 3' }]} />
    </ListToolbar>
  ),
};
export default meta;

type Story = StoryObj<typeof ListToolbar>;

export const Light: Story = { parameters: { opsTheme: { mode: 'light', density: 'default' } } };
export const Dark: Story = { parameters: { opsTheme: { mode: 'dark', density: 'default' } } };
export const Compact: Story = { parameters: { opsTheme: { mode: 'light', density: 'compact' } } };
