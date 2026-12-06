// F145 T014 — F145-AC-11, F145-AC-12: the type picker of "Dữ liệu tenant" (workspace D) offers "Boss" (vi/en from the
// translation files); boss + id lists its tenants (listTenantAssignments resource_type = boss); "Gán cho tenant" sends
// assignToTenants boss with an Idempotency-Key; without action.platform_admin.tenant_data.assign the assign/unassign
// buttons are hidden; a backend 409 CONTENT_NOT_PUBLISHED shows its translated message (the backend decides, AGENTS R1).
// Backend = MOCK (src/test/platform-backend.ts).
import { configure, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import en from '../../../i18n/platform/en.json';
import viLabels from '../../../i18n/platform/vi.json';
import { problem, stopPortals, TENANTS } from '../../../test/portal-harness';
import { renderPlatform } from '../../../test/platform-backend';

// whole-portal flows with Ant Design selects and dialogs are slow on the throttled shared CPU (2 workers max)
vi.setConfig({ testTimeout: 300_000 });
configure({ asyncUtilTimeout: 30_000 });

afterEach(() => stopPortals());

// "[DEV] Hộ Vệ Đèn Lồng" of the F110 seed (any UUID works against the MOCK backend).
const BOSS = '0193a5f4-6c1e-7b2a-9d1f-000000110101';
const URL_ = `/platform-admin/tenant-data?resource_type=boss&resource_id=${BOSS}`;
// first find after a whole-portal render: generous on the throttled shared CPU
const FIRST = { timeout: 90_000 };
const UUIDV7 = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;

describe('Dữ liệu tenant — Boss (F145-AC-11)', () => {
  it('labels boss "Boss" in vi and en', () => {
    expect((viLabels.resourceType as Record<string, string>).boss).toBe('Boss');
    expect((en.resourceType as Record<string, string>).boss).toBe('Boss');
  });

  it('the type picker offers Boss; boss + id lists its assigned tenants', async () => {
    const { backend, user } = await renderPlatform('/platform-admin/tenant-data');
    // F146: the picker lists 19 types, more than the virtual list renders at once — search like a user does
    const picker = await screen.findByRole('combobox', { name: 'Loại dữ liệu' }, FIRST);
    await user.click(picker);
    await user.type(picker, 'Boss');
    await user.click((await screen.findAllByTitle('Boss')).at(-1)!);
    await user.type(screen.getByRole('textbox', { name: 'Mã bản ghi (UUID)' }), BOSS);
    await user.click(screen.getByRole('button', { name: 'Xem tenant được gán' }));
    await waitFor(() => expect(backend.calls('GET', '/admin/tenant-assignments')).toHaveLength(1));
    const list = new URLSearchParams(backend.calls('GET', '/admin/tenant-assignments')[0]!.search);
    expect([list.get('resource_type'), list.get('resource_id')]).toEqual(['boss', BOSS]);
    expect(await screen.findByRole('region', { name: 'Tenant được gán' })).toBeInTheDocument();
  });

  it('"Gán cho tenant" sends assignToTenants boss with an Idempotency-Key; the tab lists the tenant', async () => {
    const { backend, user } = await renderPlatform(URL_);
    await user.click(await screen.findByRole('button', { name: 'Gán cho tenant' }, FIRST));
    const dialog = await screen.findByRole('dialog');
    await user.click(within(dialog).getByRole('combobox', { name: 'Tenant' }));
    await user.click((await screen.findAllByTitle('TH Demo A (th-demo-a)')).at(-1)!);
    await user.click(within(dialog).getByRole('button', { name: 'Xác nhận' }));
    await waitFor(() => expect(backend.calls('POST', '/admin/tenant-assignments')).toHaveLength(1));
    const req = backend.calls('POST', '/admin/tenant-assignments')[0]!;
    expect(req.headers['idempotency-key']).toMatch(UUIDV7);
    expect(req.body).toMatchObject({ resource_type: 'boss', resource_id: BOSS, tenant_ids: [TENANTS.thDemoA.tenant_id] });
    const tab = screen.getByRole('region', { name: 'Tenant được gán' });
    expect(await within(tab).findByText('TH Demo A')).toBeInTheDocument();
  });
});

describe('Dữ liệu tenant — Boss, quyền và lỗi backend (F145-AC-12)', () => {
  it('hides "Gán cho tenant" and "Gỡ gán" without action.platform_admin.tenant_data.assign', async () => {
    const state = (await import('../../../test/platform-backend')).platformState();
    state.assignments.set(`boss:${BOSS}`, [{ tenant_id: TENANTS.thDemoA.tenant_id, tenant_name: 'TH Demo A', assigned_at: '2026-12-06T08:00:00Z' }]);
    await renderPlatform(URL_, { state, disabledActions: ['action.platform_admin.tenant_data.assign'] });
    expect(await screen.findByText('TH Demo A')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Gán cho tenant' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Gỡ gán' })).toBeNull();
  });

  it('a boss not published (409 CONTENT_NOT_PUBLISHED) shows the translated message, nothing listed', async () => {
    const { backend, user } = await renderPlatform(URL_);
    backend.overrides.unshift((r) => (r.method === 'POST' && r.path === '/admin/tenant-assignments' ? problem(409, 'CONTENT_NOT_PUBLISHED') : undefined));
    await user.click(await screen.findByRole('button', { name: 'Gán cho tenant' }, FIRST));
    const dialog = await screen.findByRole('dialog');
    await user.click(within(dialog).getByRole('combobox', { name: 'Tenant' }));
    await user.click((await screen.findAllByTitle('TH Demo A (th-demo-a)')).at(-1)!);
    await user.click(within(dialog).getByRole('button', { name: 'Xác nhận' }));
    expect(await within(dialog).findByText('Nội dung chưa được xuất bản.')).toBeInTheDocument();
    expect(within(screen.getByRole('region', { name: 'Tenant được gán' })).queryByText('TH Demo A')).toBeNull();
  });
});
