// EmptyState stories (F143, F050-AC-18): light / dark / compact.
import type { Meta, StoryObj } from '@storybook/react';
import { Button } from 'antd';
import { EmptyState } from './EmptyState';

const meta: Meta<typeof EmptyState> = {
  title: 'ops-ui/states/EmptyState',
  component: EmptyState,
  render: () => <EmptyState title="Chưa có bài giao nào" description="Giao bài cho một khối để học sinh thấy nhiệm vụ trong game." action={<Button type="primary">Tạo bài giao</Button>} />,
};
export default meta;

type Story = StoryObj<typeof EmptyState>;

export const Light: Story = { parameters: { opsTheme: { mode: 'light', density: 'default' } } };
export const Dark: Story = { parameters: { opsTheme: { mode: 'dark', density: 'default' } } };
export const Compact: Story = { parameters: { opsTheme: { mode: 'light', density: 'compact' } } };
