// Reviewer ≠ author while the principal loads (F053-AC-10, F054-AC-13, F058-AC-12; whole portal + MOCK backend, AGENTS
// R17): /auth/me (query ['me', 'principal']) is held back. Until it answers nobody gets Duyệt / Từ chối on the question,
// activity and document editors and on the review task page — an author must never see them, not even for a moment.
// Once it answers the author still has none, a reviewer gets both.
import { screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import { clearUnsavedChangesForTest } from '../../../session/unsavedChangesGuard';
import { MockActivities } from '../../../test/mock-activities';
import { MockContentBackend, U } from '../../../test/mock-content';
import { MockPortalBackend, renderPortal } from '../../../test/portal-harness';
import { findInPage, P, pageContent, preloadWorkspaces, renderPublishing, stopPortals, TENANT_CONTENT_PERMS, TENANTS, tenantUser, type MockPublishing } from '../../../test/publishing-harness';

beforeAll(() => preloadWorkspaces('content_studio'));

afterEach(() => {
  stopPortals();
  clearUnsavedChangesForTest();
  vi.unstubAllGlobals();
});

const A = TENANTS.thDemoA.tenant_id;
const ME = '0193a4d2-1111-7000-8000-0000000000e0'; // sub of tenantUser()
const OTHER = P(900);
const CM = '0193a4d2-1111-7000-8000-000000000004'; // sub of cm.noidung
const DECISIONS = ['Duyệt', 'Từ chối'];

/** Holds GET /auth/me until the returned function is called; the request then gets the normal MOCK answer. */
function holdMe(backend: MockPortalBackend): () => void {
  let release!: () => void;
  const gate = new Promise<void>((r) => (release = r));
  backend.overrides.unshift((r) => (r.method === 'GET' && r.path === '/auth/me' ? gate.then(() => undefined) : undefined));
  return release;
}

const decisionButtons = () => DECISIONS.flatMap((name) => pageContent().queryAllByRole('button', { name }));
/** The user menu shows the display name once getMe has answered (same notification as the page). */
const meLoaded = (displayName: string) => waitFor(() => expect(screen.getAllByText(displayName).length).toBeGreaterThan(0));
/** The status bar of an editor with the version in review (the actions render in the same commit). */
async function statusBarInReview() {
  const bar = await findInPage('region', { name: 'Trạng thái và thao tác' });
  expect(within(bar).getByText('Đang duyệt')).toBeInTheDocument();
}

const activityContent = {
  activity_type: 'quiz',
  title: { vi: 'Luyện bảng nhân 7' },
  grade_levels: [4],
  subject_id: P(10),
  objective_ids: [P(31)],
  difficulty: 2,
  content_language: 'vi',
  config: {
    content: { question_source: { kind: 'questions', questions: [{ question_version_id: P(101) }] }, allowed_question_types: ['single_choice'] },
    evaluation: { strategies: ['auto'], max_score: 10 },
    feedback: { timing: 'immediate' },
    completion_rule: { mode: 'submit' },
  },
};
const questionSetContent = { title: { vi: 'Luyện nhân' }, definition: { kind: 'rule_based', purpose: 'exercise', selection_rules: [{ filters: {}, count: 5 }] } };
const p = (s: string) => ({ blocks: [{ type: 'paragraph', text: s }] });
const questionBody = {
  type: 'single_choice',
  stem: p('7 × 8 = ?'),
  render_payload: { options: [{ id: 'o_aaaa', content: p('56') }, { id: 'o_bbbb', content: p('54') }], shuffle_options: true },
  answer_key: { correct_option_id: 'o_aaaa' },
  scoring_rule: { mode: 'all_or_nothing' },
  grade_levels: [4],
  hints: [],
};

/** learning_content.activity.review gates Duyệt / Từ chối of an activity; the catalog-derived set lacks it. */
const reviewer = () => tenantUser([...TENANT_CONTENT_PERMS, 'learning_content.activity.review']);

type Page = 'review task' | 'activity editor' | 'question set editor' | 'question editor';

/** Renders the page with the version in review authored by `author`, /auth/me held; resolves once the page is ready. */
async function open(page: Page, author: 'me' | 'other'): Promise<{ release: () => void; displayName: string }> {
  let release = () => {};
  if (page === 'question editor') {
    const backend = new MockPortalBackend().withSession('cm.noidung');
    const content = new MockContentBackend();
    content.addQuestion({ id: U(1), tenant_id: null, owner_scope: 'platform', versions: [{ status: 'in_review', body: questionBody, author_id: author === 'me' ? CM : U(900) }] });
    backend.overrides.push(content.handler);
    release = holdMe(backend);
    await renderPortal({ url: `/content-studio/question-bank/${U(1)}`, backend });
    await statusBarInReview();
    return { release, displayName: 'Content Admin' };
  }
  const authorId = author === 'me' ? ME : OTHER;
  const before = (b: MockPortalBackend) => (release = holdMe(b));
  if (page === 'review task') {
    const id = P(101);
    const setup = (m: MockPublishing) => {
      m.add({ id, type: 'question', tenant_id: A, title: { vi: 'Câu 1' }, current: 1, versions: [{ status: 'published' }, { status: 'in_review', author_id: authorId, content: { answer_key: { correct_option_id: 'o_a' } } }] });
    };
    await renderPublishing(`/content-studio/reviews/question/${id}/2`, { account: tenantUser(), setup, before });
    await waitFor(() => expect(pageContent().getByTestId('review-task')).toBeInTheDocument());
  } else if (page === 'activity editor') {
    const id = P(330);
    const setup = (m: MockPublishing) => void new MockActivities(m).add(id, [{ status: 'in_review', author_id: authorId, content: activityContent }], { tenant_id: A });
    await renderPublishing(`/content-studio/activities/${id}`, { account: reviewer(), setup, before });
    await statusBarInReview();
  } else {
    const id = P(501);
    const setup = (m: MockPublishing) => void m.add({ id, type: 'question_set', tenant_id: A, title: { vi: 'Luyện nhân' }, versions: [{ status: 'in_review', author_id: authorId, content: questionSetContent }] });
    await renderPublishing(`/content-studio/question-sets/${id}`, { account: tenantUser(), setup, before });
    await statusBarInReview();
  }
  return { release, displayName: 'gv.noidung.a' };
}

const PAGES: Page[] = ['review task', 'activity editor', 'question set editor', 'question editor'];

describe('Duyệt / Từ chối wait for the principal (reviewer ≠ author)', () => {
  it.each(PAGES)('%s: the author never sees them — not while /auth/me loads, not after', async (page) => {
    const { release, displayName } = await open(page, 'me');
    expect(decisionButtons()).toEqual([]);
    release();
    await meLoaded(displayName);
    expect(decisionButtons()).toEqual([]);
    if (page === 'review task') expect(pageContent().getByText('Bạn là tác giả của phiên bản này nên không thể duyệt.')).toBeInTheDocument();
  });

  it.each(PAGES)('%s: a reviewer gets them once /auth/me has answered', async (page) => {
    const { release, displayName } = await open(page, 'other');
    expect(decisionButtons()).toEqual([]);
    release();
    await meLoaded(displayName);
    await waitFor(() => {
      for (const name of DECISIONS) expect(pageContent().queryAllByRole('button', { name }).length).toBeGreaterThan(0);
    });
  });
});
