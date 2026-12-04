// PageSkeleton stories (F143, F050-AC-18): light / dark / compact (static: no animation for the visual baseline).
import type { Meta, StoryObj } from '@storybook/react';
import { PageSkeleton } from './PageSkeleton';

const meta: Meta<typeof PageSkeleton> = { title: 'ops-ui/states/PageSkeleton', component: PageSkeleton, render: () => <PageSkeleton variant="cards" /> };
export default meta;

type Story = StoryObj<typeof PageSkeleton>;

export const Light: Story = { parameters: { opsTheme: { mode: 'light', density: 'default' } } };
export const Dark: Story = { parameters: { opsTheme: { mode: 'dark', density: 'default' } } };
export const Compact: Story = { parameters: { opsTheme: { mode: 'light', density: 'compact' } } };
