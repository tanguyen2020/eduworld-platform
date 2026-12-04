// F143 T004 — F143-AC-03: the icon-rail sidebar choice is a per-viewer preference read back safely (only `true` counts).
import { afterEach, describe, expect, it } from 'vitest';
import { PREFS_KEY, readPreferences, writePreferences } from './preferences';

afterEach(() => window.localStorage.clear());

describe('preferences: siderCollapsed (F143-AC-03)', () => {
  it('is absent by default and read back after a write', () => {
    expect(readPreferences().siderCollapsed).toBeUndefined();
    writePreferences({ ...readPreferences(), siderCollapsed: true });
    expect(readPreferences().siderCollapsed).toBe(true);
  });

  it('ignores a value that is not true', () => {
    window.localStorage.setItem(PREFS_KEY, JSON.stringify({ siderCollapsed: 'yes' }));
    expect(readPreferences().siderCollapsed).toBeUndefined();
  });
});
