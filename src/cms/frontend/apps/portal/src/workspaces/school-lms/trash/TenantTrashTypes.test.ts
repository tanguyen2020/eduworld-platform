// F147-AC-09 (AGENTS R34): a school assignment is not assignable to tenants (F147), but the trash filter of workspace B
// keeps `assignment` — only "gán" changes, never the trash.
import { describe, expect, it } from 'vitest';
import { TENANT_TRASH_TYPES } from './TenantTrashPage';

describe('Thùng rác workspace B giữ "Bài giao" (F147-AC-09)', () => {
  it('TENANT_TRASH_TYPES contains assignment', () => {
    expect(TENANT_TRASH_TYPES as readonly string[]).toContain('assignment');
  });
});
