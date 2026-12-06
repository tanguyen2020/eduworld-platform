// authorshipOf (reviewer ≠ author): the decision is offered only once the principal is known and is not the author.
import { describe, expect, it } from 'vitest';
import { authorshipOf } from './authorship';

const ME = '0193a4d2-1111-7000-8000-0000000000e0';
const OTHER = '0193a4d2-1111-7000-8000-000000000900';

describe('authorshipOf', () => {
  it('principal loading or failed → unknown: no decision, no "your own version" notice', () => {
    expect(authorshipOf(ME, { status: 'pending' })).toEqual({ isAuthor: false, mayReview: false });
    expect(authorshipOf(OTHER, { status: 'pending' })).toEqual({ isAuthor: false, mayReview: false });
    expect(authorshipOf(ME, { status: 'error' })).toEqual({ isAuthor: false, mayReview: false });
    // a failed refetch keeps the old data: still treated as unknown
    expect(authorshipOf(OTHER, { status: 'error', data: { user_id: ME } })).toEqual({ isAuthor: false, mayReview: false });
  });

  it('principal known: the author may not review, anybody else may', () => {
    expect(authorshipOf(ME, { status: 'success', data: { user_id: ME } })).toEqual({ isAuthor: true, mayReview: false });
    expect(authorshipOf(OTHER, { status: 'success', data: { user_id: ME } })).toEqual({ isAuthor: false, mayReview: true });
    // no author on the version (new item): not the author
    expect(authorshipOf(undefined, { status: 'success', data: { user_id: ME } })).toEqual({ isAuthor: false, mayReview: true });
  });
});
