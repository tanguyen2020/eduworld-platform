// Readable labels of the moderation case pickers (target student, message to hide, nickname reset target, school to
// notify). A student is named by NICKNAME only (R16: never real name, school or grade) — the sender nickname of the case
// messages, else the reported nickname snapshot of a one-subject case, else "Học sinh n"; a message by sender nickname,
// time and a short excerpt of the evidence; a school by its tenant name when the case belongs to a one-school `school`
// tenant (the tenant IS the school, MULTITENANCY), else by the nicknames of its students ("Trường n · học sinh …"), else
// "Trường n". Module chat projects no school name, so no school id is ever shown instead. Pure: display only (R1).
import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { useAllCaseMessages, type CaseMessage, type ModerationCaseDetail } from './api';
import { formatTime } from './CasesScreen';

type T = (key: string, opts?: Record<string, unknown>) => string;

/** Longest excerpt of a message body in an option label (characters, before "…"). */
export const MESSAGE_EXCERPT_LENGTH = 40;

export interface CaseLabels {
  student: (id: string) => string;
  message: (id: string) => string;
  school: (id: string) => string;
  /** School of a subject: `sender_school_id` of their messages, else the only school of a one-school case. */
  schoolOf: (studentId: string) => string | undefined;
}

function excerpt(text: string): string {
  const flat = text.replace(/\s+/g, ' ').trim();
  return flat.length > MESSAGE_EXCERPT_LENGTH ? `${flat.slice(0, MESSAGE_EXCERPT_LENGTH).trimEnd()}…` : flat;
}

export function caseLabels(c: ModerationCaseDetail, messages: readonly CaseMessage[], t: T, time: (iso?: string) => string): CaseLabels {
  const subjects = c.subject_user_ids ?? [];
  const schools = c.school_ids ?? [];
  const known = new Map<string, { nickname?: string; school?: string }>();
  for (const m of messages) {
    const k = known.get(m.sender_id);
    if (!k) known.set(m.sender_id, { nickname: m.sender_nickname, school: m.sender_school_id });
    else {
      k.nickname ??= m.sender_nickname;
      k.school ??= m.sender_school_id;
    }
  }
  const reported = subjects.length === 1 ? (c.evidence ?? []).find((e) => !!e.reported_nickname)?.reported_nickname : undefined;
  const nicknameOf = (id: string) => known.get(id)?.nickname ?? (subjects.length === 1 && id === subjects[0] ? reported : undefined);
  const counts = new Map<string, number>();
  for (const id of new Set([...subjects, ...known.keys()])) {
    const n = nicknameOf(id);
    if (n) counts.set(n, (counts.get(n) ?? 0) + 1);
  }
  const ordinal = (list: readonly string[], id: string) => (list.indexOf(id) >= 0 ? list.indexOf(id) + 1 : list.length + 1);
  const student = (id: string) => {
    const n = nicknameOf(id);
    if (!n) return t('chatSafety.case.studentN', { n: ordinal(subjects, id) });
    return (counts.get(n) ?? 0) > 1 ? `${n} (${ordinal(subjects, id)})` : n;
  };
  const onlySchool = schools.length === 1 ? schools[0] : undefined;
  const schoolOf = (id: string) => (known.get(id)?.school ? known.get(id)!.school : onlySchool);
  const byId = new Map(messages.map((m) => [m.message_id, m]));
  return {
    student,
    schoolOf,
    message: (id) => {
      const m = byId.get(id);
      if (!m) return t('chatSafety.case.messageN', { n: ordinal(c.evidence_message_ids ?? [], id) });
      const who = m.sender_nickname ?? student(m.sender_id);
      return [who, time(m.created_at), excerpt(m.body ?? m.body_display ?? '')].filter(Boolean).join(' · ');
    },
    school: (id) => {
      if (c.tenant_type === 'school' && onlySchool === id && c.tenant_name) return c.tenant_name;
      const n = ordinal(schools, id);
      const names = subjects.filter((s) => schoolOf(s) === id && nicknameOf(s)).map(student);
      return names.length ? t('chatSafety.case.schoolOf', { n, students: names.join(', ') }) : t('chatSafety.case.schoolN', { n });
    },
  };
}

/** caseLabels over every message page of the case; `truncated` / `loading` go to SearchSelect. */
export function useCaseLabels(c: ModerationCaseDetail) {
  const { t } = useTranslation();
  const all = useAllCaseMessages(c.case_id);
  const labels = useMemo(() => caseLabels(c, all.items, t, formatTime), [c, all.items, t]);
  return { labels, messages: all.items, truncated: all.truncated, loading: all.isLoading };
}
