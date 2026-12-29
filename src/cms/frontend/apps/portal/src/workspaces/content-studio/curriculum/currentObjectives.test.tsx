// F054 Clarifications 2026-12-30 (follow-up of F053 Clarifications 2026-12-10): every LO picker and LO filter of the
// Content Studio asks listCmsObjectives with a topic or with the current curriculum version for subject × grade
// (useCurrentObjectives, the T066 rule), never with a subject alone, which the server refuses with 422. Callers:
// QuestionActivityEditor (selection rule of a quiz), BlueprintEditorPage (matrix LOs), ContentFilters (list filter;
// topics too) and SelectionRuleEditor (rule of a question set; topics too). Whole portal + MOCK backend (AGENTS R17):
// the mock answers 422 to a contract-invalid topic/LO query, like the server.
import { fireEvent, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import { MockActivities } from '../../../test/mock-activities';
import { P, PAGE_LOAD, preloadWorkspaces, renderPublishing, stopPortals, TENANTS, tenantUser, type MockPublishing } from '../../../test/publishing-harness';
import type { MockPortalBackend } from '../../../test/portal-harness';

beforeAll(() => preloadWorkspaces('content_studio'));

afterEach(() => {
  stopPortals();
  vi.unstubAllGlobals();
});

const MATH = P(10);
const CURRICULUM = P(700);
const VERSION = P(711);
const TENANT = TENANTS.thDemoA.tenant_id;

/** One platform curriculum whose current version 2 covers Toán khối 3. */
function withCurrentVersion(m: MockPublishing) {
  m.curricula = [{ curriculum_id: CURRICULUM, code: 'C-700', name: { vi: 'Chương trình 700' }, owner_scope: 'platform', latest_version_no: 2, current_version: { curriculum_version_id: VERSION, version: 2, version_label: '2.0', status: 'published' } }];
  m.curriculumVersions = [{ curriculum_version_id: VERSION, curriculum_id: CURRICULUM, version: 2, version_label: '2.0', status: 'published', subject_grades: [{ subject_id: MATH, grade_level: 3 }] }];
}

const gets = (backend: MockPortalBackend, path: string) => backend.requests.filter((r) => r.method === 'GET' && r.path === path).map((r) => new URLSearchParams(r.search));

/** Waits for an LO request of the current version, then checks no LO request was sent without a version or topic. */
async function expectVersionScopedObjectives(backend: MockPortalBackend) {
  await waitFor(() => expect(gets(backend, '/cms/learning/objectives').some((q) => q.get('curriculum_version_id') === VERSION)).toBe(true), { timeout: 60_000 });
  for (const q of gets(backend, '/cms/learning/objectives')) expect(q.get('curriculum_version_id') ?? q.get('topic_id'), q.toString()).toBeTruthy();
  const scoped = gets(backend, '/cms/learning/objectives').find((q) => q.get('curriculum_version_id') === VERSION)!;
  expect(scoped.get('subject_id')).toBe(MATH);
}

async function expectVersionScopedTopics(backend: MockPortalBackend) {
  await waitFor(() => expect(gets(backend, '/cms/learning/topics').some((q) => q.get('curriculum_version_id') === VERSION)).toBe(true), { timeout: 60_000 });
  for (const q of gets(backend, '/cms/learning/topics')) expect(q.get('curriculum_version_id'), q.toString()).toBeTruthy();
}

/** Opens an Ant Design select by its accessible name and clicks the option titled `option` (jsdom). */
async function pickOption(label: string, option: string) {
  fireEvent.mouseDown(await screen.findByRole('combobox', { name: label }, PAGE_LOAD));
  const options = () => screen.queryAllByTitle(option).filter((e) => e.classList.contains('ant-select-item-option'));
  await waitFor(() => expect(options().length).toBeGreaterThan(0));
  fireEvent.click(options().at(-1)!);
}

describe('LO pickers and filters ask for the current curriculum version, never a subject alone', () => {
  it('QuestionActivityEditor (selection rule of a quiz) and DocMetaFields', async () => {
    const ID = P(801);
    const { backend } = await renderPublishing(`/content-studio/activities/${ID}`, {
      account: tenantUser(),
      setup: (m) => {
        withCurrentVersion(m);
        new MockActivities(m).add(
          ID,
          [{ status: 'draft', content: { activity_type: 'quiz', title: { vi: 'Luyện chọn câu' }, grade_levels: [3], subject_id: MATH, objective_ids: [], difficulty: 2, content_language: 'vi', config: { content: { question_source: { kind: 'selection', selection: { count: 10 } }, allowed_question_types: ['single_choice'] }, evaluation: { strategies: ['auto'], max_score: 10 }, feedback: { timing: 'immediate' }, completion_rule: { mode: 'submit' } } } }],
          { tenant_id: TENANT },
        );
      },
    });
    await expectVersionScopedObjectives(backend);
    // one grade on the activity: the current version of subject × that grade (grade_level 3)
    await waitFor(() => expect(gets(backend, '/cms/learning/objectives').some((q) => q.get('curriculum_version_id') === VERSION && q.get('grade_level') === '3')).toBe(true), PAGE_LOAD);
  });

  it('BlueprintEditorPage (LOs of the matrix)', async () => {
    const BP = P(601);
    const { backend } = await renderPublishing(`/content-studio/assessments/${BP}`, {
      setup: (m) => {
        withCurrentVersion(m);
        m.add({ id: BP, type: 'assessment_blueprint', tenant_id: null, title: { vi: 'Kiểm tra chương' }, versions: [{ status: 'draft', content: { title: { vi: 'Kiểm tra chương' }, subject_id: MATH, grade_levels: [3], objective_ids: [], definition: { duration_sec: 2700, total_points: 10, sections: [{ id: 'sec_main', title: { vi: 'P1' }, rules: [{ objective_ids: [P(31)], difficulty: { min: 1, max: 1 }, count: 4, points_each: 1 }] }], attempt_policy: { max_attempts: 1, score_policy: 'best' }, result_release: { mode: 'after_close' } } } }] });
      },
    });
    await expectVersionScopedObjectives(backend);
  });

  it('SelectionRuleEditor (rule of a question set): topics and LOs of the set subject × grade', async () => {
    const QS = P(501);
    const { backend } = await renderPublishing(`/content-studio/question-sets/${QS}`, {
      setup: (m) => {
        withCurrentVersion(m);
        m.add({ id: QS, type: 'question_set', tenant_id: null, title: { vi: 'Luyện nhân' }, versions: [{ status: 'draft', content: { title: { vi: 'Luyện nhân' }, subject_id: MATH, grade_levels: [3], definition: { kind: 'rule_based', purpose: 'exercise', selection_rules: [{ filters: {}, count: 5 }] } } }] });
      },
    });
    await expectVersionScopedObjectives(backend);
    await expectVersionScopedTopics(backend);
  });

  it('ContentFilters (question bank list): subject + grade → topics and LOs of the current version; nothing before', async () => {
    const { backend } = await renderPublishing('/content-studio/question-bank', { setup: withCurrentVersion });
    await screen.findByTestId('content-filters', undefined, PAGE_LOAD);
    await pickOption('Môn học', 'Toán');
    await pickOption('Khối', 'Khối 3');
    await expectVersionScopedObjectives(backend);
    await expectVersionScopedTopics(backend);
    // the subject alone already lists the current version; the grade narrows it (grade_level 3)
    await waitFor(() => expect(gets(backend, '/cms/learning/objectives').some((q) => q.get('curriculum_version_id') === VERSION && q.get('grade_level') === '3')).toBe(true), PAGE_LOAD);
  });
});
