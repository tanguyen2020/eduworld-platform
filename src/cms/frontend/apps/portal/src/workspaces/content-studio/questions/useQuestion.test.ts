// createQuestion body (F053-AC-01/06): the real learning API refuses `null` for optional fields of a POST
// (422 VALIDATION_FAILED on audio_exempt_reason, change_note, explanation, worked_example_ref — found by the
// real-stack E2E, T024); the merge-patch PATCH keeps `null` to clear a field. A platform content admin (no session
// tenant) creates platform content (owner_scope defaults to tenant on the server → 422 tenant_id REQUIRED).
import { describe, expect, it } from 'vitest';
import { sessionOwner } from '../shared/OwnerScopeField';
import { DRAFT_CLEARABLE_FIELDS, toAuthoringBody, toDraftPatch, withoutNulls } from './useQuestion';

describe('withoutNulls', () => {
  it('drops top-level null fields and keeps every other value', () => {
    const body = { type: 'single_choice', explanation: null, change_note: null, audio_exempt_reason: null, worked_example_ref: null, hints: [], tags: [], difficulty: 0, exam_only: false, stem: { vi: 'x' } };
    expect(withoutNulls(body)).toEqual({ type: 'single_choice', hints: [], tags: [], difficulty: 0, exam_only: false, stem: { vi: 'x' } });
  });
});

describe('toDraftPatch (updateQuestionDraft merge patch, F053 Clarifications 2026-12-10)', () => {
  it('keeps the null of a clearable optional field so the server removes it, drops every other null', () => {
    const body = { type: 'single_choice', explanation: null, change_note: null, audio_exempt_reason: null, worked_example_ref: null, min_response_ms: null, hints: null, curriculum_version_id: null, topic_id: null, difficulty: 0, tags: [], stem: { vi: 'x' } };
    expect(toDraftPatch(body)).toEqual({ type: 'single_choice', explanation: null, change_note: null, audio_exempt_reason: null, worked_example_ref: null, min_response_ms: null, hints: null, difficulty: 0, tags: [], stem: { vi: 'x' } });
  });

  it('a cleared explanation and change note of the editor reach the PATCH as null; createQuestion sends none', () => {
    const body = toAuthoringBody(
      { type: 'single_choice', stem: { vi: 'x' }, render_payload: {}, answer_key: {}, scoring_rule: {} } as never,
      { content_language: 'vi', change_note: '   ', audio_exempt_reason: '' } as never,
      [],
      [],
    );
    const patch = toDraftPatch(body) as Record<string, unknown>;
    for (const f of ['explanation', 'change_note', 'audio_exempt_reason', 'worked_example_ref'] as const) expect(patch).toHaveProperty(f, null);
    expect(patch).not.toHaveProperty('curriculum_version_id');
    expect(Object.values(withoutNulls(body))).not.toContain(null);
    expect(DRAFT_CLEARABLE_FIELDS).toEqual(['explanation', 'hints', 'worked_example_ref', 'audio_exempt_reason', 'min_response_ms', 'change_note']);
  });
});

describe('sessionOwner', () => {
  it('platform staff without a session tenant create platform content; a tenant user sends no owner', () => {
    expect(sessionOwner(true)).toEqual({ body: { owner_scope: 'platform' }, headers: {} });
    expect(sessionOwner(false)).toEqual({ body: {}, headers: {} });
  });
});
