// Filters of a list (F144-AC-07/08, F143-AC-15): is a filter the viewer chose active? An empty list then says "no
// match" without a create action; otherwise it says nothing exists yet and offers the next action. Display only (R1).

const blank = (v: unknown) => v === undefined || v === null || v === false || (typeof v === 'string' && v.trim() === '') || (Array.isArray(v) && v.length === 0);
const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/**
 * True when at least one value differs from "no filter": not blank (undefined, null, false, a blank string, an empty
 * array) and not equal to its default (`defaults`, e.g. `{ assignee: 'any' }` for a select whose first option means
 * "all"). A blank value never narrows the list (an unticked "active only" shows more, not less), so it is no filter
 * even when it differs from the default.
 */
export function hasActiveFilters(values: object, defaults: Record<string, unknown> = {}): boolean {
  return Object.entries(values).some(([k, v]) => (k in defaults ? !same(v, defaults[k]) && !blank(v) : !blank(v)));
}
