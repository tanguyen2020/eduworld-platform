// F141 T011 — F141-AC-14 (FR-LMS-014): card "Nhà trường giao trong game" of Cấu hình hệ thống — platform default
// (seeded off), a searchable tenant picker showing that tenant's effective value and override (Bật / Tắt / Theo mặc
// định platform), mandatory reason, confirmation, putFeatureFlag with If-Match (+ X-Tenant-Id for a tenant override),
// 412 → reload + "Đã có người sửa", read-only without the edit action. Backend = MOCK (src/test/platform-backend.ts).
import { configure, fireEvent, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { stopPortals, TENANTS } from '../../../test/portal-harness';
import { renderPlatform } from '../../../test/platform-backend';

vi.setConfig({ testTimeout: 300_000 });
configure({ asyncUtilTimeout: 30_000 });

afterEach(() => stopPortals());

const KEY = 'learning.school_assignments_in_game';
const PUT_PATH = `/admin/feature-flags/${KEY}`;
const TITLE = 'Nhà trường giao trong game';
const card = () => screen.getByText(TITLE, { selector: '.ant-card-head-title' }).closest('.ant-card') as HTMLElement;

async function open(opts: Parameters<typeof renderPlatform>[1] = {}) {
  const r = await renderPlatform('/platform-admin/system-settings', opts);
  await screen.findByRole('heading', { level: 1, name: 'Cấu hình hệ thống' });
  await screen.findByText(TITLE, { selector: '.ant-card-head-title' });
  await waitFor(() => expect(within(card()).getByTestId('school-tasks-default')).toHaveTextContent('Tắt'));
  return r;
}

async function pickTenant(user: Awaited<ReturnType<typeof renderPlatform>>['user'], title: string) {
  await user.click(within(card()).getByRole('combobox', { name: 'Tenant' }));
  await user.click((await screen.findAllByTitle(title)).at(-1)!);
}

describe('Nhà trường giao trong game (F141-AC-14)', () => {
  it('shows the platform default off; a tenant override needs a reason and a confirmation, then putFeatureFlag with If-Match + X-Tenant-Id', async () => {
    const { backend, user } = await open();
    const c = card();
    expect(within(c).getByRole('radio', { name: 'Tắt' })).toBeChecked();
    expect(within(c).getByRole('radiogroup')).toBeInTheDocument(); // aria-required needs a role (axe aria-allowed-attr, F057 T046)
    expect(within(c).queryByRole('radio', { name: 'Theo mặc định platform' })).toBeNull(); // platform scope: no inherit

    await pickTenant(user, 'TH Demo A (th-demo-a)');
    await waitFor(() => expect(within(c).getByTestId('school-tasks-effective')).toHaveTextContent('Tắt'));
    expect(within(c).getByRole('radio', { name: 'Theo mặc định platform' })).toBeChecked();
    await user.click(within(c).getByRole('radio', { name: 'Bật' }));
    await user.click(within(c).getByRole('button', { name: 'Lưu' }));
    expect(await within(c).findByText('Trường này bắt buộc.')).toBeInTheDocument();
    expect(backend.calls('PUT', PUT_PATH)).toHaveLength(0);

    fireEvent.change(within(c).getByLabelText('Lý do'), { target: { value: 'Trường đã tích hợp SIS' } });
    await user.click(within(c).getByRole('button', { name: 'Lưu' }));
    const confirm = await screen.findByRole('dialog');
    expect(within(confirm).getAllByText('Đổi cấu hình "Nhà trường giao" trong game?').length).toBeGreaterThan(0);
    await user.click(within(confirm).getByRole('button', { name: 'Xác nhận' }));
    await waitFor(() => expect(backend.calls('PUT', PUT_PATH)).toHaveLength(1));
    const req = backend.calls('PUT', PUT_PATH)[0]!;
    expect(req.headers['if-match']).toBe('W/"1"');
    expect(req.headers['x-tenant-id']).toBe(TENANTS.thDemoA.tenant_id);
    expect(req.body).toEqual({ scope: 'tenant', state: 'enabled', reason: 'Trường đã tích hợp SIS' });
    await waitFor(() => expect(within(c).getByTestId('school-tasks-effective')).toHaveTextContent('Bật'));
    expect(within(c).getByTestId('school-tasks-default')).toHaveTextContent('Tắt');
  });

  it('platform default: no X-Tenant-Id, state enabled/disabled only', async () => {
    const { backend, user } = await open();
    const c = card();
    await user.click(within(c).getByRole('radio', { name: 'Bật' }));
    fireEvent.change(within(c).getByLabelText('Lý do'), { target: { value: 'Mọi trường đã tích hợp' } });
    await user.click(within(c).getByRole('button', { name: 'Lưu' }));
    await user.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Xác nhận' }));
    await waitFor(() => expect(backend.calls('PUT', PUT_PATH)).toHaveLength(1));
    const req = backend.calls('PUT', PUT_PATH)[0]!;
    expect(req.headers['x-tenant-id']).toBeUndefined();
    expect(req.body).toEqual({ scope: 'platform', state: 'enabled', reason: 'Mọi trường đã tích hợp' });
    await waitFor(() => expect(within(c).getByTestId('school-tasks-default')).toHaveTextContent('Bật'));
  });

  it('412 → the row is reloaded and "Đã có người sửa" is shown', async () => {
    const { backend, user, state } = await open();
    const c = card();
    state.featureFlags[0]!.version = 7; // someone else saved meanwhile
    await user.click(within(c).getByRole('radio', { name: 'Bật' }));
    fireEvent.change(within(c).getByLabelText('Lý do'), { target: { value: 'Bật thử' } });
    await user.click(within(c).getByRole('button', { name: 'Lưu' }));
    await user.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Xác nhận' }));
    expect(await within(c).findByText(/Đã có người sửa/)).toBeInTheDocument();
    expect(backend.calls('PUT', PUT_PATH)[0]!.headers['if-match']).toBe('W/"1"');
    await waitFor(() => expect(backend.calls('GET', '/admin/feature-flags').length).toBeGreaterThan(1));
  });

  it('without the system settings edit action: view only (no Lưu, radios disabled)', async () => {
    await open({ disabledActions: ['action.platform_admin.system_settings.edit'] });
    const c = card();
    expect(within(c).queryByRole('button', { name: 'Lưu' })).toBeNull();
    expect(within(c).getByRole('radio', { name: 'Bật' })).toBeDisabled();
  });
});
