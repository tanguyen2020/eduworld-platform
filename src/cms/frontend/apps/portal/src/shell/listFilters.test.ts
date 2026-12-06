// F144 (review fix 2026-12-06) — F144-AC-07/08, F143-AC-15: an empty list says "no match" (no create action) only when
// a filter the viewer chose is active; a default value (status "any", tenants "all", an empty multi-select) is no filter.
import { describe, expect, it } from 'vitest';
import { hasActiveFilters } from './listFilters';

describe('hasActiveFilters', () => {
  it('nothing chosen: no filter', () => {
    expect(hasActiveFilters({})).toBe(false);
    expect(hasActiveFilters({ q: undefined, status: null, type: '', tags: [], search: '   ' })).toBe(false);
  });

  it('a chosen value is a filter', () => {
    expect(hasActiveFilters({ q: 'phân số' })).toBe(true);
    expect(hasActiveFilters({ status: 'draft' })).toBe(true);
    expect(hasActiveFilters({ grade_level: 3 })).toBe(true);
    expect(hasActiveFilters({ difficulty: [1] })).toBe(true);
    expect(hasActiveFilters({ mine: true })).toBe(true);
  });

  it('a value equal to its default is no filter', () => {
    expect(hasActiveFilters({ tenantIds: [], assignee: 'any' }, { assignee: 'any' })).toBe(false);
    expect(hasActiveFilters({ tenantIds: [], assignee: 'me' }, { assignee: 'any' })).toBe(true);
    expect(hasActiveFilters({ state: 'all' }, { state: 'all' })).toBe(false);
  });

  it('false and 0 count only when they differ from the default', () => {
    expect(hasActiveFilters({ mine: false })).toBe(false);
    expect(hasActiveFilters({ grade_level: 0 })).toBe(true);
    expect(hasActiveFilters({ grade_level: 0 }, { grade_level: 0 })).toBe(false);
  });
});
