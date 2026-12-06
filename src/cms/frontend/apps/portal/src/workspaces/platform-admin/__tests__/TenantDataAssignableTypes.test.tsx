// F146 T004 — F146-AC-01…06: the type picker of "Dữ liệu tenant" (workspace D) offers learning_material, activity,
// shop_item, event_template and sticker_pack with their vi labels; type + id lists the assigned tenants
// (listTenantAssignments with that resource_type); a deep link fills the form and shows the tab, an unknown type or a
// non-UUID id calls nothing; "Gán cho tenant" sends assignToTenants and "Gỡ gán" unassignFromTenants (after the
// confirmation), each with an Idempotency-Key; backend refusals (409/422/403) show their translated message and the
// portal never decides on its own (AGENTS R1); without action.platform_admin.tenant_data.assign the buttons are hidden.
// Backend = MOCK (src/test/platform-backend.ts).
import { configure, fireEvent, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import en from '../../../i18n/platform/en.json';
import viLabels from '../../../i18n/platform/vi.json';
import { problem, stopPortals, TENANTS } from '../../../test/portal-harness';
import { renderPlatform } from '../../../test/platform-backend';

// whole-portal flows with Ant Design selects and dialogs are slow on the throttled shared CPU (2 workers max)
vi.setConfig({ testTimeout: 300_000 });
configure({ asyncUtilTimeout: 30_000 });

afterEach(() => stopPortals());

// first find after a whole-portal render: generous on the throttled shared CPU (2 workers max)
const FIRST = { timeout: 90_000 };
const UUIDV7 = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;
// Any UUID works against the MOCK backend.
const ID = '0193a5f4-6c1e-7b2a-9d1f-000000146001';
const url = (rt: string, id = ID) => `/platform-admin/tenant-data?resource_type=${rt}&resource_id=${id}`;

const TYPES = [
  ['learning_material', 'Học liệu', 'Learning material'],
  ['activity', 'Hoạt động học tập', 'Learning activity'],
  ['shop_item', 'Mặt hàng Shop', 'Shop item'],
  ['event_template', 'Template sự kiện', 'Event template'],
  ['sticker_pack', 'Sticker pack', 'Sticker pack'],
] as const;

describe('Dữ liệu tenant — năm loại còn thiếu (F146-AC-01, F146-AC-02)', () => {
  it.each(TYPES)('labels %s "%s" (vi) / "%s" (en)', (rt, viLabel, enLabel) => {
    expect((viLabels.resourceType as Record<string, string>)[rt]).toBe(viLabel);
    expect((en.resourceType as Record<string, string>)[rt]).toBe(enLabel);
  });

  it.each(TYPES)('the picker offers %s ("%s"); type + id lists its assigned tenants', async (rt, viLabel) => {
    const { backend, user } = await renderPlatform('/platform-admin/tenant-data');
    const picker = await screen.findByRole('combobox', { name: 'Loại dữ liệu' }, FIRST);
    await user.click(picker);
    await user.type(picker, viLabel);
    await user.click((await screen.findAllByTitle(viLabel)).at(-1)!);
    await user.type(screen.getByRole('textbox', { name: 'Mã bản ghi (UUID)' }), ID);
    await user.click(screen.getByRole('button', { name: 'Xem tenant được gán' }));
    await waitFor(() => expect(backend.calls('GET', '/admin/tenant-assignments')).toHaveLength(1));
    const list = new URLSearchParams(backend.calls('GET', '/admin/tenant-assignments')[0]!.search);
    expect([list.get('resource_type'), list.get('resource_id')]).toEqual([rt, ID]);
    expect(await screen.findByRole('region', { name: 'Tenant được gán' })).toBeInTheDocument();
  });
});

describe('Dữ liệu tenant — link sâu, gán và gỡ gán (F146-AC-03, F146-AC-04)', () => {
  it.each(TYPES)('deep link %s fills the form; assign then unassign, each with an Idempotency-Key', async (rt, viLabel) => {
    const { backend, user } = await renderPlatform(url(rt));
    const tab = await screen.findByRole('region', { name: 'Tenant được gán' }, FIRST);
    // the form is pre-filled from the link (F057 behaviour, now for the type too)
    expect(screen.getByRole('textbox', { name: 'Mã bản ghi (UUID)' })).toHaveValue(ID);
    expect(screen.getAllByTitle(viLabel).length).toBeGreaterThan(0);
    await waitFor(() => expect(backend.calls('GET', '/admin/tenant-assignments')).toHaveLength(1));
    expect(new URLSearchParams(backend.calls('GET', '/admin/tenant-assignments')[0]!.search).get('resource_type')).toBe(rt);

    await user.click(within(tab).getByRole('button', { name: 'Gán cho tenant' }));
    const dialog = await screen.findByRole('dialog');
    await user.click(within(dialog).getByRole('combobox', { name: 'Tenant' }));
    await user.click((await screen.findAllByTitle('TH Demo A (th-demo-a)')).at(-1)!);
    await user.click(within(dialog).getByRole('button', { name: 'Xác nhận' }));
    await waitFor(() => expect(backend.calls('POST', '/admin/tenant-assignments')).toHaveLength(1));
    const post = backend.calls('POST', '/admin/tenant-assignments')[0]!;
    expect(post.headers['idempotency-key']).toMatch(UUIDV7);
    expect(post.body).toMatchObject({ resource_type: rt, resource_id: ID, tenant_ids: [TENANTS.thDemoA.tenant_id] });
    const row = (await within(tab).findByText('TH Demo A')).closest('tr')!;

    await user.click(within(row).getByRole('button', { name: 'Gỡ gán' }));
    const confirm = await screen.findByRole('dialog', { name: /TH Demo A/ });
    expect(backend.calls('DELETE', '/admin/tenant-assignments')).toHaveLength(0); // nothing before the confirmation
    fireEvent.change(within(confirm).getByLabelText('Lý do'), { target: { value: 'Hết hợp đồng nội dung' } });
    await user.click(within(confirm).getByRole('button', { name: 'Xác nhận' }));
    await waitFor(() => expect(backend.calls('DELETE', '/admin/tenant-assignments')).toHaveLength(1));
    const del = backend.calls('DELETE', '/admin/tenant-assignments')[0]!;
    expect(del.headers['idempotency-key']).toMatch(UUIDV7);
    expect(del.headers['idempotency-key']).not.toBe(post.headers['idempotency-key']);
    expect(del.body).toEqual({ resource_type: rt, resource_id: ID, tenant_ids: [TENANTS.thDemoA.tenant_id], reason: 'Hết hợp đồng nội dung' });
    // the list is refreshed after the unassign
    await waitFor(() => expect(within(tab).queryByText('TH Demo A')).toBeNull());
  });

  it.each([
    ['an identity type', url('user')],
    ['a non-UUID id', url('event_template', 'not-a-uuid')],
  ])('a deep link with %s calls nothing and shows no tab (F057 behaviour)', async (_name, link) => {
    const { backend } = await renderPlatform(link);
    // the first whole-portal render can take long on the throttled shared CPU
    expect(await screen.findByRole('textbox', { name: 'Mã bản ghi (UUID)' }, FIRST)).toBeInTheDocument();
    expect(screen.queryByRole('region', { name: 'Tenant được gán' })).toBeNull();
    expect(backend.calls('GET', '/admin/tenant-assignments')).toHaveLength(0);
  });
});

describe('Dữ liệu tenant — lỗi backend và quyền (F146-AC-05, F146-AC-06)', () => {
  it.each([
    ['shop_item', 409, 'CONTENT_NOT_PUBLISHED', {}, 'Nội dung chưa được xuất bản.'],
    ['activity', 422, 'VALIDATION_FAILED', { errors: [{ field: 'resource_id', code: 'invalid' }] }, 'Dữ liệu nhập chưa hợp lệ. Kiểm tra các trường được đánh dấu.'],
    ['sticker_pack', 403, 'PERMISSION_DENIED', {}, 'Bạn không có quyền thực hiện thao tác này.'],
  ] as const)('%s refused with %i %s shows the translated message, nothing listed', async (rt, status, code, extra, text) => {
    const { backend, user } = await renderPlatform(url(rt));
    backend.overrides.unshift((r) => (r.method === 'POST' && r.path === '/admin/tenant-assignments' ? problem(status, code, extra) : undefined));
    await user.click(await screen.findByRole('button', { name: 'Gán cho tenant' }, FIRST));
    const dialog = await screen.findByRole('dialog');
    await user.click(within(dialog).getByRole('combobox', { name: 'Tenant' }));
    await user.click((await screen.findAllByTitle('TH Demo A (th-demo-a)')).at(-1)!);
    await user.click(within(dialog).getByRole('button', { name: 'Xác nhận' }));
    expect(await within(dialog).findByText(text)).toBeInTheDocument();
    expect(backend.calls('POST', '/admin/tenant-assignments')).toHaveLength(1); // sent as is: the backend decides
    expect(within(screen.getByRole('region', { name: 'Tenant được gán' })).queryByText('TH Demo A')).toBeNull();
  });

  it.each(TYPES)('%s: without action.platform_admin.tenant_data.assign the list shows but no assign/unassign button', async (rt) => {
    const state = (await import('../../../test/platform-backend')).platformState();
    state.assignments.set(`${rt}:${ID}`, [{ tenant_id: TENANTS.thDemoA.tenant_id, tenant_name: 'TH Demo A', assigned_at: '2026-12-06T08:00:00Z' }]);
    await renderPlatform(url(rt), { state, disabledActions: ['action.platform_admin.tenant_data.assign'] });
    expect(await screen.findByText('TH Demo A', {}, FIRST)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Gán cho tenant' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Gỡ gán' })).toBeNull();
  });

  it('without action.platform_admin.tenant_data.view the tab "Gán cho tenant" is hidden', async () => {
    const { backend } = await renderPlatform(url('sticker_pack'), { disabledActions: ['action.platform_admin.tenant_data.view'] });
    expect(await screen.findByRole('tab', { name: 'Clone giữa tenant' }, FIRST)).toBeInTheDocument();
    expect(screen.queryByRole('tab', { name: 'Gán cho tenant' })).toBeNull();
    // the assign panel (record id field) is not rendered; the clone wizard has its own type picker
    expect(screen.queryByRole('textbox', { name: 'Mã bản ghi (UUID)' })).toBeNull();
    expect(backend.calls('GET', '/admin/tenant-assignments')).toHaveLength(0);
  });
});
