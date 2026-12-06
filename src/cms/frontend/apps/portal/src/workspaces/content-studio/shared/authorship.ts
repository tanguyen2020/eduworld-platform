// Authorship of a content version for the reviewer decision (F053-AC-10, F054-AC-13, F058-AC-12; reviewer ≠ author):
// Duyệt / Từ chối are offered only once the principal (getMe, query key ['me', 'principal']) has loaded and is not the
// author of the version. While /auth/me is loading or has failed the author is unknown, so the decision stays hidden
// (never shown, then removed). Shared by the question / activity / document editors and the review task page.
// Display only: the server refuses a decision of the author anyway (AGENTS R20).
import { useMe, type Principal } from '../../../shared/api/hooks/useMe';

export interface Authorship {
  /** The signed-in user authored this version (false while the principal is unknown). */
  isAuthor: boolean;
  /** The principal is known and is not the author: the reviewer decision may be shown. */
  mayReview: boolean;
}

const UNKNOWN: Authorship = { isAuthor: false, mayReview: false };

export function authorshipOf(authorId: string | null | undefined, me: { status: 'pending' | 'error' | 'success'; data?: Pick<Principal, 'user_id'> }): Authorship {
  const userId = me.status === 'success' ? me.data?.user_id : undefined;
  if (!userId) return UNKNOWN;
  const isAuthor = !!authorId && authorId === userId;
  return { isAuthor, mayReview: !isAuthor };
}

export function useAuthorship(authorId: string | null | undefined): Authorship {
  return authorshipOf(authorId, useMe());
}
