// PageHeader stories (F143, F050-AC-18): light / dark / compact.
import type { Meta, StoryObj } from '@storybook/react';
import { Button } from 'antd';
import { PageHeader } from './PageHeader';

const meta: Meta<typeof PageHeader> = {
  title: 'ops-ui/layout/PageHeader',
  component: PageHeader,
  render: () => <PageHeader title="Học sinh theo khối" description="Xem, tìm và hỗ trợ tài khoản học sinh của trường theo từng khối." extra={<Button type="primary">Nhập học sinh</Button>} />,
};
export default meta;

type Story = StoryObj<typeof PageHeader>;

export const Light: Story = { parameters: { opsTheme: { mode: 'light', density: 'default' } } };
export const Dark: Story = { parameters: { opsTheme: { mode: 'dark', density: 'default' } } };
export const Compact: Story = { parameters: { opsTheme: { mode: 'light', density: 'compact' } } };
