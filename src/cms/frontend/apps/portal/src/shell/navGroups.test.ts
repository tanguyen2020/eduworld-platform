// F143-AC-01 (accordion sidebar, coordinator review 2026-12-05): open groups = the group of the current page + the
// groups the viewer toggled by hand; toggles are remembered per viewer and workspace, storage errors are ignored.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { openGroups, readGroupToggles, withToggled, writeGroupToggles } from './navGroups';

afterEach(() => {
  window.localStorage.clear();
  vi.restoreAllMocks();
});

const GROUPS = ['a', 'b', 'c'];

describe('openGroups', () => {
  it('only the group of the current page by default; none on the workspace home', () => {
    expect(openGroups(GROUPS, 'b', {})).toEqual(['b']);
    expect(openGroups(GROUPS, undefined, {})).toEqual([]);
  });

  it("a viewer's toggle wins over the default, both ways", () => {
    expect(openGroups(GROUPS, 'b', { a: true, b: false })).toEqual(['a']);
  });
});

describe('withToggled', () => {
  it('records only the groups whose state changed', () => {
    expect(withToggled(['b'], ['a', 'b'], {})).toEqual({ a: true });
    expect(withToggled(['a', 'b'], ['a'], { a: true })).toEqual({ a: true, b: false });
  });
});

describe('storage', () => {
  it('per viewer and workspace; nothing without a viewer', () => {
    writeGroupToggles('u1', 'school_lms', { a: true });
    expect(readGroupToggles('u1', 'school_lms')).toEqual({ a: true });
    expect(readGroupToggles('u2', 'school_lms')).toEqual({});
    expect(readGroupToggles('u1', 'content_studio')).toEqual({});
    writeGroupToggles(null, 'school_lms', { b: true });
    expect(readGroupToggles(null, 'school_lms')).toEqual({});
  });

  it('ignores a broken or foreign value and a blocked storage', () => {
    window.localStorage.setItem('ew.portal.nav.u1.school_lms', '{"a":true,"b":"yes"}');
    expect(readGroupToggles('u1', 'school_lms')).toEqual({ a: true });
    window.localStorage.setItem('ew.portal.nav.u1.school_lms', 'not json');
    expect(readGroupToggles('u1', 'school_lms')).toEqual({});
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('blocked');
    });
    expect(readGroupToggles('u1', 'school_lms')).toEqual({});
  });
});
