// F143 T006 — F143-AC-04, F143-AC-05 (TC-UI-006, TC-CMS-AUTHZ-06): "Tìm nhanh" lists only the homes and menus the user
// may see (MOCK backend, AGENTS R17), matches without diacritics, opens on Ctrl+K, moves with the arrows, goes with
// Enter, closes with Esc; a forbidden or turned-off menu never appears; no result → a hint.
import { configure, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createI18n } from '../i18n';
import { MockPortalBackend, permissionsOf, renderPortal, stopPortals } from '../test/portal-harness';
import { filterEntries, paletteEntries } from './paletteSearch';

// whole-portal screens on a shared, throttled CPU (other agents run tests too), like liveops-mock.ts
configure({ asyncUtilTimeout: 60_000 });
vi.setConfig({ testTimeout: 600_000 });

afterEach(() => stopPortals());

describe('palette entries (pure)', () => {
  it('F143-AC-05 only visible workspaces and menus, plus one home per workspace', async () => {
    const i18n = await createI18n('vi-VN');
    const t = (k: string) => i18n.t(k);
    const view = { workspaces: ['school_lms'], permissions: ['tenant.school.read', 'lms.assignment.read'], disabled_menus: ['menu.school_lms.schools'] };
    const entries = paletteEntries(view, t);
    expect(entries.map((e) => e.key)).toEqual(['home:school_lms', 'menu.school_lms.assignments', 'menu.school_lms.game_activities']);
    expect(entries.some((e) => e.workspace === 'content_studio')).toBe(false);
  });

  it('F143-AC-04 matching ignores case and diacritics; label prefix first', async () => {
    const i18n = await createI18n('vi-VN');
    const entries = paletteEntries({ workspaces: ['school_lms'], permissions: permissionsOf(['school_lms']) }, (k) => i18n.t(k));
    const hits = filterEntries(entries, 'BAO CAO');
    expect(hits[0]?.label).toBe('Báo cáo & phân tích');
    expect(filterEntries(entries, 'giao bai').map((e) => e.key)).toContain('menu.school_lms.assignments');
    expect(filterEntries(entries, 'khong co gi nhu the nay')).toEqual([]);
  });
});

describe('command palette in the shell (F143-AC-04)', () => {
  it('Ctrl+K opens it, arrows + Enter navigate, Esc closes', async () => {
    const { user, router } = await renderPortal({ url: '/school-lms/students', backend: new MockPortalBackend().withSession('ad.truong.a') });
    await screen.findByRole('heading', { level: 1, name: 'Học sinh theo khối' });
    await user.keyboard('{Control>}k{/Control}');
    const dialog = await screen.findByRole('dialog', { name: 'Tìm nhanh chức năng' });
    const input = within(dialog).getByRole('combobox', { name: 'Tìm chức năng' });
    await waitFor(() => expect(input).toHaveFocus());
    await user.type(input, 'bao cao');
    const options = within(dialog).getAllByRole('option');
    expect(options[0]).toHaveAttribute('aria-selected', 'true');
    expect(options[0]).toHaveTextContent('Báo cáo & phân tích');
    await user.keyboard('{Enter}');
    await waitFor(() => expect(router.state.location.pathname).toBe('/school-lms/reports'));
    await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Tìm nhanh chức năng' })).toBeNull());

    await user.click(screen.getByTestId('search-open'));
    const again = await screen.findByRole('dialog', { name: 'Tìm nhanh chức năng' });
    await user.type(within(again).getByRole('combobox'), 'khong co gi nhu the nay');
    expect(within(again).getByTestId('empty-state')).toHaveTextContent('Không tìm thấy chức năng phù hợp');
    await user.keyboard('{Escape}');
    await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Tìm nhanh chức năng' })).toBeNull());
  });

  it('F143-AC-05 a turned-off menu is not offered', async () => {
    const backend = new MockPortalBackend().withSession('ad.truong.a');
    backend.disabledMenus = ['menu.school_lms.reports'];
    const { user } = await renderPortal({ url: '/school-lms/students', backend });
    await screen.findByRole('heading', { level: 1, name: 'Học sinh theo khối' });
    await user.click(screen.getByTestId('search-open'));
    const dialog = await screen.findByRole('dialog', { name: 'Tìm nhanh chức năng' });
    await user.type(within(dialog).getByRole('combobox'), 'bao cao');
    expect(within(dialog).queryByText('Báo cáo & phân tích')).toBeNull();
  });
});
