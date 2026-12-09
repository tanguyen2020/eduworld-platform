// LoadingStatus stories (DESIGN_SYSTEM §4.5, F050-AC-18): light / dark / compact; the three spinner sizes, default
// name and a caller label. Spinners do not animate in the visual baseline (`animations: 'disabled'`).
import type { Meta, StoryObj } from '@storybook/react';
import { Flex } from 'antd';
import { LoadingStatus } from './LoadingStatus';

const meta: Meta<typeof LoadingStatus> = {
  title: 'ops-ui/states/LoadingStatus',
  component: LoadingStatus,
  render: () => (
    <Flex gap="large" align="center">
      <LoadingStatus size="small" label="Đang chờ kết quả" />
      <LoadingStatus />
      <LoadingStatus size="large" label="Đang khôi phục phiên làm việc" />
    </Flex>
  ),
};
export default meta;

type Story = StoryObj<typeof LoadingStatus>;

export const Light: Story = { parameters: { opsTheme: { mode: 'light', density: 'default' } } };
export const Dark: Story = { parameters: { opsTheme: { mode: 'dark', density: 'default' } } };
export const Compact: Story = { parameters: { opsTheme: { mode: 'light', density: 'compact' } } };
