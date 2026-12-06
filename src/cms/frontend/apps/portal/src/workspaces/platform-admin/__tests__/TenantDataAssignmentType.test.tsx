// F147 T011 — F147-AC-07, F147-AC-08, F147-AC-09: a school assignment (`assignment`) is tenant data, never platform data
// (ADR-0029 §1), so the type picker of "Dữ liệu tenant" (workspace D) no longer offers "Bài giao mẫu"; a saved deep link
// to an assignment opens the empty form, lists nothing and shows no "Tenant được gán" tab (F057 behaviour for a type
// that cannot be assigned); the trash filter and the clone picker of workspace D keep `assignment` (workspace B:
// school-lms/trash/TenantTrashTypes.test.ts).
// Backend = MOCK (src/test/platform-backend.ts).
import { configure, screen } from '@testing-library/react';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import viLabels from '../../../i18n/platform/vi.json';
import { findInPage, pageContent, preloadWorkspaces, stopPortals } from '../../../test/portal-harness';
import { renderPlatform } from '../../../test/platform-backend';
import { CLONABLE_TYPES } from '../api/clones';
import { TRASH_TYPES } from '../api/trash';

// whole-portal flows with Ant Design selects are slow on the throttled shared CPU (2 workers max)
vi.setConfig({ testTimeout: 300_000 });
configure({ asyncUtilTimeout: 30_000 });

// the platform-admin chunk is imported once, before the first render (not inside its first findBy)
beforeAll(() => preloadWorkspaces('platform_admin'));
afterEach(() => stopPortals());

// first find after a whole-portal render, scoped to the page content (findInPage): generous on the shared CPU
const FIRST = { timeout: 90_000 };
// Any UUID works against the MOCK backend.
const ID = '0193a5f4-6c1e-7b2a-9d1f-000000147001';
const LABEL = viLabels.resourceType.assignment; // "Bài giao mẫu"

describe('Dữ liệu tenant — không còn "Bài giao" (F147-AC-07)', () => {
  it('the type picker offers no assignment', async () => {
    const { user } = await renderPlatform('/platform-admin/tenant-data');
    const picker = await findInPage('combobox', { name: 'Loại dữ liệu' }, FIRST);
    await user.click(picker);
    await user.type(picker, LABEL);
    // the search finds nothing: the empty state of SearchSelect, no option titled with the label
    expect(await screen.findByText('Không có mục phù hợp')).toBeInTheDocument();
    expect(screen.queryAllByTitle(LABEL)).toHaveLength(0);
  });
});

describe('Dữ liệu tenant — link sâu tới bài giao (F147-AC-08)', () => {
  it('a deep link with resource_type=assignment fills nothing, calls nothing and shows no tab', async () => {
    const { backend } = await renderPlatform(`/platform-admin/tenant-data?resource_type=assignment&resource_id=${ID}`);
    // the first whole-portal render can take long on the throttled shared CPU
    expect(await findInPage('textbox', { name: 'Mã bản ghi (UUID)' }, FIRST)).toHaveValue('');
    expect(screen.queryAllByTitle(LABEL)).toHaveLength(0);
    expect(pageContent().queryByRole('region', { name: 'Tenant được gán' })).toBeNull();
    expect(backend.calls('GET', '/admin/tenant-assignments')).toHaveLength(0);
  });
});

describe('Thùng rác và Clone giữ "Bài giao" (F147-AC-09)', () => {
  it('assignment stays in TRASH_TYPES and CLONABLE_TYPES (workspace B: school-lms/trash/TenantTrashTypes.test.ts)', () => {
    expect(TRASH_TYPES as readonly string[]).toContain('assignment');
    expect(CLONABLE_TYPES as readonly string[]).toContain('assignment');
  });
});
