// createQuestion body (F053-AC-01/06): the real learning API refuses `null` for optional fields of a POST
// (422 VALIDATION_FAILED on audio_exempt_reason, change_note, explanation, worked_example_ref — found by the
// real-stack E2E, T024); the merge-patch PATCH keeps `null` to clear a field. A platform content admin (no session
// tenant) creates platform content (owner_scope defaults to tenant on the server → 422 tenant_id REQUIRED).
import { describe, expect, it } from 'vitest';
import { sessionOwner } from '../shared/OwnerScopeField';
import { withoutNulls } from './useQuestion';

describe('withoutNulls', () => {
  it('drops top-level null fields and keeps every other value', () => {
    const body = { type: 'single_choice', explanation: null, change_note: null, audio_exempt_reason: null, worked_example_ref: null, hints: [], tags: [], difficulty: 0, exam_only: false, stem: { vi: 'x' } };
    expect(withoutNulls(body)).toEqual({ type: 'single_choice', hints: [], tags: [], difficulty: 0, exam_only: false, stem: { vi: 'x' } });
  });
});

describe('sessionOwner', () => {
  it('platform staff without a session tenant create platform content; a tenant user sends no owner', () => {
    expect(sessionOwner(true)).toEqual({ body: { owner_scope: 'platform' }, headers: {} });
    expect(sessionOwner(false)).toEqual({ body: {}, headers: {} });
  });
});
