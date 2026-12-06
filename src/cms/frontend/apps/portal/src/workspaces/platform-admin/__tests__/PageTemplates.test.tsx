// F144 T008, T014, T016 — page template of workspace D (Quản trị nền tảng): every menu has one PageHeader h1 + its
// description (F144-AC-01), the filters of a list in a labelled toolbar (AC-05), an empty list shows an EmptyState with
// its own title instead of "Không có dữ liệu" (AC-07). Backend = MOCK (test/platform-backend.ts, test only, AGENTS R17).
import { configure, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { tenantFilterStore } from '../../../shell/tenantFilterStore';
import { expectEmptyState, expectPageHeader, menuCases } from '../../../test/page-template';
import { platformState, renderPlatform } from '../../../test/platform-backend';
import { stopPortals } from '../../../test/portal-harness';

vi.setConfig({ testTimeout: 600_000, hookTimeout: 120_000 });
configure({ asyncUtilTimeout: 60_000 });
afterEach(() => {
  stopPortals();
  tenantFilterStore.reset();
});

describe('workspace D page header (F144-AC-01)', () => {
  it.each(menuCases('platform_admin').map((m) => [m.label, m] as const))('%s: one h1 + description', async (_, m) => {
    await renderPlatform(m.path);
    await expectPageHeader(m.label, m.description);
  });
});

describe('workspace D lists (F144-AC-05, AC-07)', () => {
  it('Thùng rác, nothing deleted: filters in the toolbar, an empty state without action', async () => {
    const state = platformState();
    state.trash.length = 0;
    await renderPlatform('/platform-admin/trash', { state });
    await expectPageHeader('Thùng rác');
    const bar = screen.getByRole('toolbar', { name: 'Lọc thùng rác' });
    expect(within(bar).getByRole('combobox', { name: 'Loại dữ liệu' })).toBeInTheDocument();
    const empty = await expectEmptyState('Thùng rác trống', 0);
    expect(empty).not.toHaveTextContent('Không có dữ liệu');
  });

  it('Bật/tắt menu & action: filters in the toolbar', async () => {
    await renderPlatform('/platform-admin/feature-toggles');
    await expectPageHeader('Bật/tắt menu & action');
    expect(screen.getByRole('toolbar', { name: 'Lọc menu & action' })).toBeInTheDocument();
  });

  it('Bật/tắt menu & action, empty with no filter chosen: says nothing exists yet, not "no match" (F144 review fix)', async () => {
    const state = platformState();
    state.featureFlags.length = 0;
    await renderPlatform('/platform-admin/feature-toggles', { state });
    const empty = await expectEmptyState('Chưa có menu/action nào', 0);
    expect(empty).not.toHaveTextContent('phù hợp bộ lọc');
  });

  it('Nhật ký toàn hệ thống: the search form is the toolbar', async () => {
    await renderPlatform('/platform-admin/audit-logs');
    await expectPageHeader('Nhật ký toàn hệ thống');
    expect(await screen.findByRole('toolbar', { name: 'Lọc nhật ký' })).toBeInTheDocument();
  });
});
