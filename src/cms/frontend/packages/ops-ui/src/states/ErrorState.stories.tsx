// ErrorState stories (F143, F050-AC-18): light / dark / compact.
import type { Meta, StoryObj } from '@storybook/react';
import { ErrorState } from './ErrorState';

const meta: Meta<typeof ErrorState> = { title: 'ops-ui/states/ErrorState', component: ErrorState, render: () => <ErrorState traceId="trace-0193a4d2" onRetry={() => undefined} /> };
export default meta;

type Story = StoryObj<typeof ErrorState>;

export const Light: Story = { parameters: { opsTheme: { mode: 'light', density: 'default' } } };
export const Dark: Story = { parameters: { opsTheme: { mode: 'dark', density: 'default' } } };
export const Compact: Story = { parameters: { opsTheme: { mode: 'light', density: 'compact' } } };
