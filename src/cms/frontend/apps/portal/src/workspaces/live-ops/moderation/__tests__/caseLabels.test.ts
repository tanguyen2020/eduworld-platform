// Labels of the case pickers (target student, message to hide, school to notify): a student is named by nickname only
// (R16: never real name, school or grade), a message by sender nickname + time + a short excerpt, a school by the tenant
// name of a one-school `school` tenant or by the nicknames of its students — never by a raw id.
import { describe, expect, it } from 'vitest';
import { caseLabels } from '../caseLabels';
import type { CaseMessage, ModerationCaseDetail } from '../api';

const S1 = '0193a4d2-4000-7000-8000-0000000000a1';
const S2 = '0193a4d2-4000-7000-8000-0000000000f2';
const S3 = '0193a4d2-4000-7000-8000-0000000000f3';
const SCH_A = '0193a4d2-2000-7000-8000-0000000000aa';
const SCH_B = '0193a4d2-2000-7000-8000-0000000000bb';
const M1 = '0193a4d2-d000-7000-8000-000000000001';
const M2 = '0193a4d2-d000-7000-8000-000000000002';

const t = (k: string, o?: Record<string, unknown>) => `${k}${o ? JSON.stringify(o) : ''}`;
const time = (iso?: string) => (iso ? 'TIME' : '');

function kase(over: Partial<ModerationCaseDetail> = {}): ModerationCaseDetail {
  return {
    case_id: '0193a4d2-c000-7000-8000-00000000000a',
    tenant_id: '0193a4d2-0000-7000-8000-0000000000a0',
    tenant_name: 'TH Demo A',
    tenant_type: 'unit',
    status: 'open',
    severity: 'p1',
    created_at: '2026-12-01T00:00:00Z',
    subject_user_ids: [S1, S2],
    evidence_message_ids: [M1],
    school_ids: [SCH_A, SCH_B],
    ...over,
  };
}

const msg = (over: Partial<CaseMessage>): CaseMessage => ({
  message_id: M1,
  channel_id: M1,
  sender_id: S1,
  kind: 'text',
  moderation_state: 'allowed',
  created_at: '2026-12-01T01:00:00Z',
  in_snapshot: true,
  ...over,
});

const messages = [
  msg({ message_id: M1, sender_id: S2, sender_nickname: 'MeoCon', sender_school_id: SCH_B, body: 'mot noi dung rat dai can duoc cat ngan de vua mot dong lua chon' }),
  msg({ message_id: M2, sender_id: S1, sender_nickname: 'CaVang', sender_school_id: SCH_A, body: 'ngan' }),
];

describe('caseLabels', () => {
  it('names a student by the nickname of their messages, never by id', () => {
    const l = caseLabels(kase(), messages, t, time);
    expect(l.student(S1)).toBe('CaVang');
    expect(l.student(S2)).toBe('MeoCon');
  });

  it('falls back to the reported nickname of a one-subject case, then to an ordinal — never the id', () => {
    const one = kase({ subject_user_ids: [S3], target_type: 'user', evidence: [{ evidence_id: M2, reported_nickname: 'GauNau', created_at: '2026-12-01T00:00:00Z' }] });
    expect(caseLabels(one, [], t, time).student(S3)).toBe('GauNau');
    const two = caseLabels(kase({ subject_user_ids: [S1, S3] }), [], t, time);
    expect(two.student(S3)).toBe('chatSafety.case.studentN{"n":2}');
    expect(two.student(S3)).not.toContain(S3);
  });

  it('keeps two students with the same nickname apart', () => {
    const same = [msg({ sender_id: S1, sender_nickname: 'Bong' }), msg({ message_id: M2, sender_id: S2, sender_nickname: 'Bong' })];
    const l = caseLabels(kase(), same, t, time);
    expect(l.student(S1)).not.toBe(l.student(S2));
    expect(l.student(S1)).toContain('Bong');
  });

  it('names a message by sender nickname, time and a short excerpt', () => {
    const l = caseLabels(kase(), messages, t, time);
    const label = l.message(M1);
    expect(label).toMatch(/^MeoCon · TIME · mot noi dung/);
    expect(label.length).toBeLessThanOrEqual(80);
    expect(label.endsWith('…')).toBe(true);
    expect(caseLabels(kase({ evidence_message_ids: [M1, M2] }), [], t, time).message(M2)).toBe('chatSafety.case.messageN{"n":2}');
  });

  it('names a school by the tenant of a one-school school tenant, else by the nicknames of its students, else an ordinal', () => {
    expect(caseLabels(kase({ tenant_type: 'school', school_ids: [SCH_A] }), [], t, time).school(SCH_A)).toBe('TH Demo A');
    const l = caseLabels(kase(), messages, t, time);
    expect(l.school(SCH_A)).toBe('chatSafety.case.schoolOf{"n":1,"students":"CaVang"}');
    expect(l.school(SCH_B)).toBe('chatSafety.case.schoolOf{"n":2,"students":"MeoCon"}');
    expect(caseLabels(kase(), [], t, time).school(SCH_B)).toBe('chatSafety.case.schoolN{"n":2}');
    // a one-school unit case: a subject without a known school belongs to that school (as NotifySchoolDrawer decides)
    const noSchool = [msg({ sender_id: S1, sender_nickname: 'CaVang' }), msg({ message_id: M2, sender_id: S2, sender_nickname: 'MeoCon' })];
    expect(caseLabels(kase({ school_ids: [SCH_A] }), noSchool, t, time).school(SCH_A)).toBe('chatSafety.case.schoolOf{"n":1,"students":"CaVang, MeoCon"}');
    expect(caseLabels(kase({ school_ids: [SCH_A] }), noSchool, t, time).schoolOf(S2)).toBe(SCH_A);
  });
});
