// F059-AC-04 (DESIGN_SYSTEM §4.5): while the edited role loads, the editor dialog shows a named status ("Đang tải…",
// LoadingStatus), never an unnamed spinner or an aria-label on the Spin div. The role queries are MOCKS of the api
// hooks (test only).
import { render, screen } from '@testing-library/react';
import { App as AntApp } from 'antd';
import { I18nextProvider } from 'react-i18next';
import { describe, expect, it, vi } from 'vitest';
import { createI18n } from '../../../i18n';
import { registerPlatformI18n } from '../../../i18n/platform';
import { PlatformRoleEditor } from './PlatformRoleEditor';

vi.mock('../api/roles', async (importOriginal) => {
  const mutation = { isPending: false, variables: undefined, error: null, mutate: () => {} };
  return {
    ...(await importOriginal<typeof import('../api/roles')>()),
    usePermissionCatalog: () => ({ data: undefined, refetch: () => Promise.resolve() }),
    useRole: () => ({ data: undefined, isLoading: true, error: null }),
    useCreateRole: () => mutation,
    useUpdateRole: () => mutation,
  };
});

describe('PlatformRoleEditor loading (DESIGN_SYSTEM §4.5)', () => {
  it('edit while the role loads: role="status" named "Đang tải…", no form yet', async () => {
    const i18n = await createI18n('vi-VN');
    registerPlatformI18n(i18n);
    render(
      <I18nextProvider i18n={i18n}>
        <AntApp>
          <PlatformRoleEditor target={{ mode: 'edit', roleId: 'role-1' }} onClose={() => {}} />
        </AntApp>
      </I18nextProvider>,
    );
    const dialog = await screen.findByRole('dialog');
    expect(screen.getByRole('status', { name: 'Đang tải…' })).toHaveAttribute('aria-busy', 'true');
    expect(dialog.querySelector('form')).toBeNull();
    expect(document.querySelector('.ant-spin[aria-label]')).toBeNull();
  });

  it('required scope choice is a radiogroup: aria-required is not allowed on a role-less div (axe aria-allowed-attr, F059 T053)', async () => {
    const i18n = await createI18n('vi-VN');
    registerPlatformI18n(i18n);
    render(
      <I18nextProvider i18n={i18n}>
        <AntApp>
          <PlatformRoleEditor target={{ mode: 'create' }} onClose={() => {}} />
        </AntApp>
      </I18nextProvider>,
    );
    await screen.findByRole('dialog');
    expect(document.querySelector('.ant-radio-group[aria-required]')).toHaveAttribute('role', 'radiogroup');
  });
});
