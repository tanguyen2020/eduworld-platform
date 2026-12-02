// F141 T014 — F141-AC-16, F141-AC-17 (FR-LMS-014, SCHOOL_LMS §4.6): while getMyPermissions.feature_flags
// ["learning.school_assignments_in_game"] is not true for the working tenant, the assignment wizard and the assignment
// detail page say "Học sinh chưa thấy bài trong game vì tính năng đang tắt" — display only, nothing is blocked; on →
// no notice. Backend = MOCK (shell MOCK feature_flags + LMS MOCK).
import { cleanup, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { lmsAssignment, renderLms, stopPortals } from '../../../../test/lms-harness';

vi.setConfig({ testTimeout: 300_000 });

afterEach(() => {
  stopPortals();
  cleanup();
});

const NOTICE = 'Học sinh chưa thấy bài trong game vì tính năng đang tắt';
const FLAG = 'learning.school_assignments_in_game';

const seed = () => {
  const a = lmsAssignment({});
  return { a, setup: (s: { assignments: Map<string, typeof a> }) => s.assignments.set(String(a.assignment_id), a) };
};

describe('Thông báo "chưa thấy bài trong game" (F141-AC-16, F141-AC-17)', () => {
  it('wizard: notice while the flag is off (the mock default, as the platform seed), the wizard still works', async () => {
    await renderLms('/school-lms/assignments/new');
    const wizard = await screen.findByTestId('assignment-wizard');
    const notice = await within(wizard).findByTestId('game-visibility-notice');
    expect(notice).toHaveTextContent(NOTICE);
    expect(notice).toHaveTextContent('System Admin');
    expect(within(wizard).getByRole('button', { name: 'Tiếp' })).toBeEnabled();
  });

  it('wizard: no notice when the flag is on for the tenant', async () => {
    await renderLms('/school-lms/assignments/new', { featureFlags: { [FLAG]: true } });
    const wizard = await screen.findByTestId('assignment-wizard');
    await within(wizard).findByRole('button', { name: 'Tiếp' });
    expect(within(wizard).queryByTestId('game-visibility-notice')).toBeNull();
  });

  it('detail: notice while off; none when on; the actions stay', async () => {
    const off = seed();
    await renderLms(`/school-lms/assignments/${off.a.assignment_id}`, { setup: off.setup });
    const detail = await screen.findByTestId('assignment-detail');
    expect(await within(detail).findByTestId('game-visibility-notice')).toHaveTextContent(NOTICE);
    expect(within(detail).getByRole('button', { name: 'Nhắc học sinh chưa làm' })).toBeEnabled();
    stopPortals();
    cleanup();

    const on = seed();
    await renderLms(`/school-lms/assignments/${on.a.assignment_id}`, { setup: on.setup, featureFlags: { [FLAG]: true } });
    const detailOn = await screen.findByTestId('assignment-detail');
    await within(detailOn).findByRole('button', { name: 'Nhắc học sinh chưa làm' });
    expect(within(detailOn).queryByTestId('game-visibility-notice')).toBeNull();
  });
});
