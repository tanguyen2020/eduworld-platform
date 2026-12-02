// Date range and subject label helpers shared by the dashboards of workspace C and the platform reports of workspace D.
import { presetRange, type DashboardRange } from '@eduworld/ops-ui/dashboard';
import dayjs from 'dayjs';
import type { components } from '../api/schema.gen';

export type Subject = components['schemas']['Subject'];

export const todayIso = () => dayjs().format('YYYY-MM-DD');

/** Default range: the last 7 days ("Tuần này" of the quickstart). */
export function defaultRange(today: string): DashboardRange {
  return { preset: '7d', ...presetRange('7d', today)! };
}

/** Display name of a subject (LearningName: vi/en optional) in the UI language, else its code. */
export function subjectLabel(s: Pick<Subject, 'name' | 'code'>, locale: string): string {
  return (locale.startsWith('en') ? s.name.en || s.name.vi : s.name.vi || s.name.en) || s.code;
}
