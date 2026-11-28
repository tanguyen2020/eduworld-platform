// F135 T038 — F135-AC-31, AC-32 (TC-AUTH-107): the account list of the System Admin shows the "Tự đăng ký" tag and filters by
// `account_source`; the detail drawer of a self-registered student shows the consent evidence (masked parent email only)
// from getSelfRegistrationEvidence with X-Tenant-Id = the home (common) tenant. Backend = MOCK (TEST DOUBLE).
import { configure, fireEvent, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { tenantFilterStore } from '../../../shell/tenantFilterStore';
import { MockPortalBackend, stopPortals, TENANTS } from '../../../test/portal-harness';
import { withAccessMock } from '../../../test/platform-access-backend';
import { withPlatformMock } from '../../../test/platform-backend';

vi.setConfig({ testTimeout: 600_000 });
configure({ asyncUtilTimeout: 30_000 });

afterEach(() => {
  stopPortals();
  tenantFilterStore.reset();
});

const COMMON = TENANTS.thDemoA.tenant_id; // the tenant of the filter stands for the common tenant in the MOCK
const SELF = {
  user_id: '0193a4d2-9100-7000-8000-000000000f35',
  user_type: 'student',
  primary_tenant_id: COMMON,
  status: 'active',
  username: 'lan.choi',
  display_name: '',
  source: 'manual',
  account_source: 'self_registration',
  tenant_ids: [COMMON],
  user_roles: [],
  version: 1,
};

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

async function render() {
  const { renderPortal } = await import('../../../test/portal-harness');
  const backend = new MockPortalBackend().withSession('sa.admin');
  backend.overrides.push((rec) => {
    if (rec.method === 'GET' && rec.path === '/admin/users' && new URLSearchParams(rec.search).getAll('tenant_ids').length) {
      return json(200, { items: [SELF], page: { has_more: false, next_cursor: null, limit: 100 } });
    }
    if (rec.method === 'GET' && rec.path === `/admin/common-tenant/students/${SELF.user_id}/self-registration`) {
      return json(200, {
        student_id: SELF.user_id,
        terms_version: '2026-11-28',
        terms_locale: 'vi',
        consented_at: '2026-11-28T09:15:00Z',
        platform: 'android',
        client_version: '0.9.0',
        parent_email_masked: 'm***@g***.com',
        parent_email_confirmed_at: null,
      });
    }
    return undefined;
  });
  withPlatformMock(backend);
  withAccessMock(backend);
  const rendered = await renderPortal({ url: '/platform-admin/access-control?tab=users', backend });
  return { ...rendered, backend };
}

describe('Tự đăng ký (F135-AC-31, AC-32)', () => {
  it('tag + account_source filter + evidence with the masked email', async () => {
    const { backend, user } = await render();
    tenantFilterStore.set([COMMON]);
    const row = (await screen.findByText('lan.choi')).closest('tr')!;
    expect(within(row).getByText('Tự đăng ký')).toBeInTheDocument();

    await user.click(screen.getByRole('combobox', { name: 'Nguồn tài khoản' }));
    const option = await waitFor(() => {
      const found = screen.getAllByTitle('Tự đăng ký').filter((e) => e.classList.contains('ant-select-item-option')).at(-1);
      if (!found) throw new Error('no option');
      return found;
    });
    fireEvent.click(option);
    await waitFor(() => expect(new URLSearchParams(backend.calls('GET', '/admin/users').at(-1)!.search).get('account_source')).toBe('self_registration'));

    await user.click(within((await screen.findByText('lan.choi')).closest('tr')!).getByRole('button', { name: 'Chi tiết' }));
    expect(await screen.findByText('Bằng chứng đồng ý của phụ huynh')).toBeInTheDocument();
    expect(await screen.findByText('m***@g***.com')).toBeInTheDocument();
    expect(screen.getByText('Chưa xác nhận')).toBeInTheDocument();
    const ev = backend.calls('GET', `/admin/common-tenant/students/${SELF.user_id}/self-registration`);
    expect(ev).toHaveLength(1);
    expect(ev[0]!.headers['x-tenant-id']).toBe(COMMON);
  });
});
