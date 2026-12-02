// Shared pieces of the F056 screens: dashboard base path from the catalog (ADR-0090), the whole-page error of a
// drill-down (the widget errors live in shared/dashboard/errors, also used by workspace D), the attention reason tags
// (neutral wording, F056-AC-05) and links to the F055 wizard with prefilled parameters (F056-AC-10).
import { Result, Tag } from 'antd';
import { useTranslation } from 'react-i18next';
import { menuByKey } from '../../../permissions/menuRegistry';
import { isNotFound, isOutOfScope } from '../../../shared/dashboard/errors';
import { ProblemMessage } from '../../../shell/ProblemMessage';
import { NotFoundResult } from '../common/errors';
import type { AttentionReason } from './api/dashboardApi';

/** Absolute paths of the menus F056 links between (from the generated catalog, never typed by hand). */
export const DASHBOARD_BASE = menuByKey('menu.school_lms.school_dashboard')!.path;
export const RESULTS_BASE = menuByKey('menu.school_lms.results')!.path;
export const ASSIGNMENTS_BASE = menuByKey('menu.school_lms.assignments')!.path;
export const SAFETY_BASE = menuByKey('menu.school_lms.safety_notifications')!.path;

/** Whole-page error of a drill-down (class, student): out of scope / not found never show data. */
export function DashboardPageError({ error }: { error: unknown }) {
  const { t } = useTranslation();
  if (isNotFound(error)) return <NotFoundResult />;
  if (isOutOfScope(error))
    return (
      <div data-testid="dashboard-out-of-scope">
        <Result status="403" title={t('dashboard.outOfScope')} />
      </div>
    );
  return <ProblemMessage error={error} />;
}

/** Neutral label of an attention reason (F056-AC-05): "cần hỗ trợ", never "kém"; rapid_guess → "làm quá nhanh". */
export function ReasonTag({ reason }: { reason: AttentionReason }) {
  const { t } = useTranslation();
  return <Tag data-testid={`reason-${reason}`}>{t(`dashboard.reason.${reason}`)}</Tag>;
}

/**
 * Link of the F055 wizard prefilled for a practice on one LO
 * (`?mode=practice&objective_id=&school_id=&subject_id=&grade=&student_ids=` — a grade of a school, ADR-0095).
 */
export function practiceWizardHref(p: { objectiveId?: string; schoolId?: string; subjectId?: string; grade?: number; studentIds?: string[] }): string {
  const q = new URLSearchParams({ mode: 'practice' });
  if (p.objectiveId) q.set('objective_id', p.objectiveId);
  if (p.schoolId) q.set('school_id', p.schoolId);
  if (p.subjectId) q.set('subject_id', p.subjectId);
  if (p.grade) q.set('grade', String(p.grade));
  if (p.studentIds?.length) q.set('student_ids', p.studentIds.join(','));
  return `${ASSIGNMENTS_BASE}/new?${q.toString()}`;
}
