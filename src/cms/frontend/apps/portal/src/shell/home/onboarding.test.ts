// F143 T013 — F143-AC-11, F143-AC-12: pure model of the "Bắt đầu" list — a step shows only when its view action is
// enabled and its menu visible; status comes from the query (error → unknown, never done); "x/y" counts the shown steps;
// "Ẩn hướng dẫn" is a per-viewer, per-workspace browser flag.
import { afterEach, describe, expect, it } from 'vitest';
import { permissionsOf } from '../../test/mock-backend';
import { greetingOf, hasAny, isOnboardingHidden, progress, setOnboardingHidden, stepStatus, visibleSteps, type OnboardingStepDef } from './onboarding';

const step = (key: string, actionKey: OnboardingStepDef['actionKey'], menuKey: OnboardingStepDef['menuKey']): OnboardingStepDef => ({
  key,
  labelKey: key,
  hintKey: key,
  ctaKey: key,
  actionKey,
  menuKey,
  check: async () => true,
});

const DEFS = [
  step('schools', 'action.school_lms.schools.view', 'menu.school_lms.schools'),
  step('assignment', 'action.school_lms.assignments.view', 'menu.school_lms.assignments'),
];

afterEach(() => window.localStorage.clear());

describe('onboarding model (F143-AC-11)', () => {
  it('a step shows only when its action is enabled and its menu visible', () => {
    const base = { workspaces: ['school_lms'], permissions: permissionsOf(['school_lms']) };
    expect(visibleSteps(DEFS, base).map((s) => s.key)).toEqual(['schools', 'assignment']);
    expect(visibleSteps(DEFS, { ...base, disabled_actions: ['action.school_lms.assignments.view'] }).map((s) => s.key)).toEqual(['schools']);
    expect(visibleSteps(DEFS, { ...base, disabled_menus: ['menu.school_lms.schools'] }).map((s) => s.key)).toEqual(['assignment']);
    expect(visibleSteps(DEFS, { workspaces: ['school_lms'], permissions: ['tenant.school.read'] }).map((s) => s.key)).toEqual(['schools']);
    expect(visibleSteps(DEFS, undefined)).toEqual([]);
  });

  it('status from the API answer only: error → unknown, never done', () => {
    expect(stepStatus({ isPending: true, isError: false })).toBe('loading');
    expect(stepStatus({ isPending: false, isError: true })).toBe('unknown');
    expect(stepStatus({ isPending: false, isError: false, data: true })).toBe('done');
    expect(stepStatus({ isPending: false, isError: false, data: false })).toBe('todo');
  });

  it('"x/y bước" over the shown steps; complete only when all are done', () => {
    expect(progress(['done', 'todo', 'unknown'])).toEqual({ done: 1, total: 3, complete: false });
    expect(progress(['done', 'done'])).toEqual({ done: 2, total: 2, complete: true });
    expect(progress([])).toEqual({ done: 0, total: 0, complete: false });
  });

  it('hasAny reads identity (`items`) and learning (`data`) pages', () => {
    expect(hasAny({ items: [1] })).toBe(true);
    expect(hasAny({ data: [] })).toBe(false);
    expect(hasAny(undefined)).toBe(false);
  });

  it('greeting by local hour', () => {
    expect([8, 12, 15, 20].map(greetingOf)).toEqual(['morning', 'noon', 'afternoon', 'evening']);
  });
});

describe('"Ẩn hướng dẫn" flag (F143-AC-12)', () => {
  it('per viewer and per workspace; reopened by clearing it', () => {
    setOnboardingHidden('u1', 'school_lms', true);
    expect(isOnboardingHidden('u1', 'school_lms')).toBe(true);
    expect(isOnboardingHidden('u2', 'school_lms')).toBe(false);
    expect(isOnboardingHidden('u1', 'content_studio')).toBe(false);
    setOnboardingHidden('u1', 'school_lms', false);
    expect(isOnboardingHidden('u1', 'school_lms')).toBe(false);
    expect(isOnboardingHidden(null, 'school_lms')).toBe(false);
  });
});
