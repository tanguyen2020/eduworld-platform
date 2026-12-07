// F052 T065 — F052-AC-33 (F016-AC-05/06, F124-AC-05): the "Học sinh theo khối" page has "Khóa" (active/pending) and
// "Mở khóa" (locked) per student (ActionGate action.school_lms.students.lock, display only — module identity decides with
// tenant.user.lock and the school scope) opening a confirmation that names the student, explains the effect, requires a
// reason (3–500) → lockTenantUser / unlockTenantUser with X-Tenant-Id and one Idempotency-Key per confirmation (reused on
// retry); success message and the list reloads the status; an unlock that leaves the account locked (409
// ACCOUNT_LOCK_HELD_BY_SAFETY / CONFLICT) is explained. Backend = MOCK (test/school-lms-mock.ts, test only, AGENTS R17).
import { cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { accountWith, IDS, problem, READ_ONLY_PERMS, renderSchoolLms, SCHOOL_PERMS, stopPortals, TENANTS } from '../../../test/school-lms-harness';
import { lockActionFor } from './StudentsScreen';

afterEach(() => stopPortals());

const URL = '/school-lms/students';
const lockPath = `/tenant/users/${IDS.studentAn}:lock`;
const unlockPath = `/tenant/users/${IDS.studentAn}:unlock`;

/** Picks grade 3 of the (only, auto-selected) school and searches "An". */
async function searchStudents(q = 'An') {
  const page = await screen.findByTestId('students-by-grade');
  await waitFor(() => expect(within(page).getByText('TH Demo A')).toBeInTheDocument());
  fireEvent.mouseDown(within(page).getByRole('combobox', { name: 'Khối' }));
  const option = () => screen.queryAllByTitle('Khối 3').filter((e) => e.classList.contains('ant-select-item-option'));
  await waitFor(() => expect(option().length).toBeGreaterThan(0));
  fireEvent.click(option().at(-1)!);
  const box = within(page).getByRole('searchbox', { name: 'Tìm kiếm' });
  fireEvent.change(box, { target: { value: q } });
  fireEvent.keyDown(box, { key: 'Enter', code: 'Enter', keyCode: 13 });
}

const rowOf = async (name = 'Nguyễn An') => (await screen.findByText(name)).closest('tr')!;

describe('lock action per account status', () => {
  it('Khóa for active/pending, Mở khóa for locked, nothing for deactivated', () => {
    expect(lockActionFor('active')).toBe('lock');
    expect(lockActionFor('pending')).toBe('lock');
    expect(lockActionFor('locked')).toBe('unlock');
    expect(lockActionFor('deactivated')).toBeNull();
  });
});

describe('Khóa/mở khóa học sinh (F052-AC-33)', () => {
  it('lock: reason required (3–500); X-Tenant-Id + Idempotency-Key reused on retry; body {reason}; status reloads; then unlock', async () => {
    const { backend } = await renderSchoolLms(URL);
    await searchStudents();
    let fail = true;
    backend.overrides.unshift((r) => (r.path === lockPath && fail ? ((fail = false), problem(409, 'CONFLICT')) : undefined));
    fireEvent.click(within(await rowOf()).getByRole('button', { name: 'Khóa' }));
    const dialog = await screen.findByRole('dialog', { name: 'Khóa tài khoản của Nguyễn An' });
    expect(within(dialog).getByText(/hs\.an\.3a/)).toBeInTheDocument();
    expect(within(dialog).getByText(/không thấy lý do/)).toBeInTheDocument();
    const reason = within(dialog).getByLabelText('Lý do');
    expect(reason).toHaveAttribute('maxlength', '500');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Khóa tài khoản' }));
    await waitFor(() => expect(within(dialog).getByText('Trường này bắt buộc.')).toBeInTheDocument());
    fireEvent.change(reason, { target: { value: 'ab' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Khóa tài khoản' }));
    await waitFor(() => expect(within(dialog).getByText('Tối thiểu 3 ký tự.')).toBeInTheDocument());
    expect(backend.calls('POST', lockPath)).toHaveLength(0);
    fireEvent.change(reason, { target: { value: 'Phụ huynh yêu cầu tạm khóa' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Khóa tài khoản' }));
    // 409 → explained by code (not retried automatically), dialog stays open
    expect(await within(dialog).findByText('Không khóa được: trạng thái tài khoản đã thay đổi. Danh sách đã được tải lại.')).toBeInTheDocument();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Khóa tài khoản' }));
    expect(await screen.findByText('Đã khóa tài khoản của Nguyễn An.')).toBeInTheDocument();
    const calls = backend.calls('POST', lockPath);
    expect(calls).toHaveLength(2);
    expect(calls[0]!.headers['idempotency-key']).toMatch(/^[0-9a-f-]{36}$/);
    expect(calls[0]!.headers['idempotency-key']).toBe(calls[1]!.headers['idempotency-key']);
    expect(calls.every((c) => c.headers['x-tenant-id'] === TENANTS.thDemoA.tenant_id)).toBe(true);
    expect(calls[1]!.body).toEqual({ reason: 'Phụ huynh yêu cầu tạm khóa' });
    await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Khóa tài khoản của Nguyễn An' })).toBeNull());
    // the list reloads: status "Đã khóa", the action becomes "Mở khóa"
    await waitFor(async () => expect(within(await rowOf()).getByText('Đã khóa')).toBeInTheDocument());
    fireEvent.click(within(await rowOf()).getByRole('button', { name: 'Mở khóa' }));
    const unlock = await screen.findByRole('dialog', { name: 'Mở khóa tài khoản của Nguyễn An' });
    fireEvent.change(within(unlock).getByLabelText('Lý do'), { target: { value: 'Đã xác minh với phụ huynh' } });
    fireEvent.click(within(unlock).getByRole('button', { name: 'Mở khóa' }));
    expect(await screen.findByText('Đã mở khóa tài khoản của Nguyễn An.')).toBeInTheDocument();
    const u = backend.calls('POST', unlockPath);
    expect(u).toHaveLength(1);
    expect(u[0]!.headers['x-tenant-id']).toBe(TENANTS.thDemoA.tenant_id);
    expect(u[0]!.headers['idempotency-key']).not.toBe(calls[0]!.headers['idempotency-key']);
    await waitFor(async () => expect(within(await rowOf()).getByRole('button', { name: 'Khóa' })).toBeInTheDocument());
  });

  it('unlock while the Safety Team lock remains: 409 ACCOUNT_LOCK_HELD_BY_SAFETY explained, account stays locked (F124-AC-05)', async () => {
    const { backend, state } = await renderSchoolLms(URL);
    // MOCK: the account is locked by the school and by a Safety Team sanction (account_lock)
    state.studentStatus[IDS.studentAn] = 'locked';
    state.safetyLocked.push(IDS.studentAn);
    await searchStudents();
    fireEvent.click(within(await rowOf()).getByRole('button', { name: 'Mở khóa' }));
    const dialog = await screen.findByRole('dialog', { name: 'Mở khóa tài khoản của Nguyễn An' });
    fireEvent.change(within(dialog).getByLabelText('Lý do'), { target: { value: 'Đã xác minh với phụ huynh' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Mở khóa' }));
    expect(await within(dialog).findByText(/vẫn bị khóa do xử lý của đội An toàn nền tảng/)).toBeInTheDocument();
    expect(within(dialog).getByRole('button', { name: 'Mở khóa' })).toBeDisabled();
    expect(screen.queryByText('Đã mở khóa tài khoản của Nguyễn An.')).toBeNull();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Hủy' }));
    expect(within(await rowOf()).getByText('Đã khóa')).toBeInTheDocument();
    expect(backend.calls('POST', unlockPath)).toHaveLength(1);
  });

  it('button hidden without tenant.user.lock, when the action is turned off, and for read-only staff', async () => {
    await renderSchoolLms(URL, { account: accountWith('qlcm.truong.a', TENANTS.thDemoA, SCHOOL_PERMS.filter((p) => p !== 'tenant.user.lock')) });
    await searchStudents();
    expect(await screen.findByText('Nguyễn An')).toBeInTheDocument();
    expect(screen.getAllByRole('button', { name: 'Đặt lại mật khẩu' }).length).toBeGreaterThan(0);
    expect(screen.queryByRole('button', { name: 'Khóa' })).toBeNull();
    stopPortals();
    cleanup();
    await renderSchoolLms(URL, { disabledActions: ['action.school_lms.students.lock'] });
    await searchStudents();
    expect(await screen.findByText('Nguyễn An')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Khóa' })).toBeNull();
    stopPortals();
    cleanup();
    await renderSchoolLms(URL, { account: accountWith('gv.truong.a', TENANTS.thDemoA, READ_ONLY_PERMS) });
    await searchStudents();
    expect(await screen.findByText('Nguyễn An')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Khóa' })).toBeNull();
  });
});
