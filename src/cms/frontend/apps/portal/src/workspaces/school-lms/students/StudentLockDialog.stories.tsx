// Lock confirmation of "Học sinh theo khối" (F052 T065, F052-AC-33; TC-UI-004): Light / Dark / Compact. MOCK story data
// only (no API, not a real student).
import type { Meta, StoryObj } from '@storybook/react';
import { withPortal } from '../../../shell/storyDecorator';
import { StudentLockDialogView } from './StudentLockDialog';

// MOCK story data
const STUDENT = { student_id: '0193a4d2-4000-7000-8000-0000000000a1', display_name: 'Nguyễn An', username: 'hs.an.3a' };

const meta: Meta<typeof StudentLockDialogView> = {
  title: 'portal/SchoolLms/StudentLockDialog',
  component: StudentLockDialogView,
  decorators: [withPortal],
  render: () => <StudentLockDialogView action="lock" student={STUDENT} open onClose={() => {}} onConfirm={() => {}} />,
};
export default meta;
type Story = StoryObj<typeof StudentLockDialogView>;

export const Light: Story = { parameters: { opsTheme: { mode: 'light', density: 'default' } } };
export const Dark: Story = { parameters: { opsTheme: { mode: 'dark', density: 'default' } } };
export const Compact: Story = { parameters: { opsTheme: { mode: 'light', density: 'compact' } } };
