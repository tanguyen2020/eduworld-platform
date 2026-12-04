// Home of workspace C (F143 T017, F143-AC-08, F143-AC-09, F143-AC-11, F143-AC-13; ADMIN_PORTAL §1.3): greeting,
// "Bắt đầu" (schools checked, students in, a second staff member, a first assignment — each from a `limit=1` read of
// the real API) and 4 numbers of the school dashboard (first school of the tenant, default range of F056). A System
// Admin in cross-tenant scope gets the shortcuts only (no tenant of the session). Display only (AGENTS R1).
import { DashboardMetric, DashboardQueueProvider } from '@eduworld/ops-ui/dashboard';
import { useQuery } from '@tanstack/react-query';
import { Button, Card, Col, Flex, Row, Typography, theme } from 'antd';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import { menuByKey, menuStatus } from '../../../permissions/menuRegistry';
import { usePermissions } from '../../../permissions/usePermissions';
import { useSession } from '../../../session/SessionProvider';
import { DASHBOARD_CONFIG } from '../../../shared/dashboard/limits';
import { hasAny, type OnboardingStepDef } from '../../../shell/home/onboarding';
import { OnboardingChecklist } from '../../../shell/home/OnboardingChecklist';
import { useOnboardingSteps } from '../../../shell/home/useOnboarding';
import { WorkspaceHome } from '../../../shell/home/WorkspaceHome';
import { useApi } from '../common/api';
import { useSchoolLmsScope } from '../common/scope';
import { useSchoolDashboard } from '../dashboard/api/dashboardApi';
import { defaultRange, todayIso } from '../dashboard/model/filters';

const ONE = { limit: 1 } as const;

/** Steps of workspace C (F143-AC-09); action = the portal action of the operation each check reads (ADR-0090). */
export const SCHOOL_STEPS: readonly OnboardingStepDef[] = [
  {
    key: 'schools',
    labelKey: 'portal.school_lms.home.start.schools.title',
    hintKey: 'portal.school_lms.home.start.schools.hint',
    ctaKey: 'portal.school_lms.home.start.schools.cta',
    actionKey: 'action.school_lms.schools.view',
    menuKey: 'menu.school_lms.schools',
    check: async (api, headers) => {
      const [any, pending] = await Promise.all([
        api.call(api.client.GET('/tenant/schools', { params: { query: ONE }, headers })),
        api.call(api.client.GET('/tenant/schools', { params: { query: { ...ONE, status: 'pending_review' } }, headers })),
      ]);
      return hasAny(any) && !hasAny(pending);
    },
  },
  {
    key: 'students',
    labelKey: 'portal.school_lms.home.start.students.title',
    hintKey: 'portal.school_lms.home.start.students.hint',
    ctaKey: 'portal.school_lms.home.start.students.cta',
    actionKey: 'action.school_lms.access_control.view_users',
    menuKey: 'menu.school_lms.students',
    check: async (api, headers) => hasAny(await api.call(api.client.GET('/tenant/users', { params: { query: { ...ONE, user_type: 'student' } }, headers }))),
  },
  {
    key: 'staff',
    labelKey: 'portal.school_lms.home.start.staff.title',
    hintKey: 'portal.school_lms.home.start.staff.hint',
    ctaKey: 'portal.school_lms.home.start.staff.cta',
    actionKey: 'action.school_lms.access_control.view_users',
    menuKey: 'menu.school_lms.access_control',
    // ≥ 2 staff accounts: the viewer plus one more (limit=2, the page is never summed)
    check: async (api, headers) => {
      const page = await api.call(api.client.GET('/tenant/users', { params: { query: { limit: 2, user_type: 'staff' } }, headers }));
      return (page.items?.length ?? 0) >= 2;
    },
  },
  {
    key: 'assignment',
    labelKey: 'portal.school_lms.home.start.assignment.title',
    hintKey: 'portal.school_lms.home.start.assignment.hint',
    ctaKey: 'portal.school_lms.home.start.assignment.cta',
    actionKey: 'action.school_lms.assignments.view',
    menuKey: 'menu.school_lms.assignments',
    check: async (api, headers) => hasAny(await api.call(api.client.GET('/lms/assignments', { params: { query: ONE }, headers } as never))),
  },
];

/** First school of the tenant (`limit=1`): the school of the summary numbers. */
function useFirstSchoolId(enabled: boolean): string | undefined {
  const api = useApi();
  const scope = useSchoolLmsScope();
  const q = useQuery({
    queryKey: ['school-lms', 'home', 'first-school', scope.key],
    queryFn: () => api.call(api.client.GET('/tenant/schools', { params: { query: ONE }, headers: scope.headers })),
    enabled: enabled && scope.ready,
  });
  return q.data?.items?.[0]?.school_id;
}

function SchoolSummary({ schoolId }: { schoolId: string }) {
  const { t, i18n } = useTranslation();
  const { token } = theme.useToken();
  const navigate = useNavigate();
  const q = useSchoolDashboard({ schoolId, range: defaultRange(todayIso()) });
  const w = q.data?.widgets;
  const partial = !!q.data?.is_partial;
  const asOf = q.data?.data_as_of ? new Date(q.data.data_as_of).toLocaleString(i18n.language) : null;
  return (
    <Card
      data-testid="home-summary"
      title={
        <Typography.Title level={2} style={{ margin: 0, fontSize: token.fontSizeHeading4 }}>
          {t('shell.home.summary.title')}
        </Typography.Title>
      }
      extra={
        <Button type="link" onClick={() => navigate(menuByKey('menu.school_lms.school_dashboard')?.path ?? '')}>
          {t('shell.home.summary.open')}
        </Button>
      }
      loading={q.isPending}
    >
      <Row gutter={[token.margin, token.margin]}>
        <Col xs={12} lg={6}>
          <DashboardMetric label={t('dashboard.assignments.open')} value={w?.assignments_open} partial={partial} testId="home-metric-open" />
        </Col>
        <Col xs={12} lg={6}>
          <DashboardMetric label={t('dashboard.assignments.dueSoon')} value={w?.assignments_due_soon} partial={partial} testId="home-metric-due-soon" />
        </Col>
        <Col xs={12} lg={6}>
          <DashboardMetric label={t('dashboard.assignments.completion')} value={w?.assignment_completion_rate} format="percent" partial={partial} testId="home-metric-completion" />
        </Col>
        <Col xs={12} lg={6}>
          <DashboardMetric label={t('dashboard.safety.pending')} value={w?.safety_notifications_unacknowledged} testId="home-metric-safety" />
        </Col>
      </Row>
      {asOf ? (
        <Flex justify="flex-end">
          <Typography.Text type="secondary">{t('shell.home.summary.asOf', { time: asOf })}</Typography.Text>
        </Flex>
      ) : null}
    </Card>
  );
}

export function SchoolHome() {
  const { state } = useSession();
  const { view } = usePermissions();
  const scope = useSchoolLmsScope();
  // "Bắt đầu" and the numbers belong to the tenant of the session; a System Admin (cross-tenant) gets shortcuts only
  const sessionTenant = state.scope?.kind === 'tenant';
  const steps = useOnboardingSteps(SCHOOL_STEPS, scope.key, scope.headers, sessionTenant && scope.ready);
  const summaryVisible = sessionTenant && !!view && menuStatus('menu.school_lms.school_dashboard', view) === 'visible';
  const schoolId = useFirstSchoolId(summaryVisible);
  return (
    <WorkspaceHome workspace="school_lms" start={<OnboardingChecklist workspace="school_lms" steps={steps} />}>
      {summaryVisible && schoolId ? (
        <DashboardQueueProvider limit={DASHBOARD_CONFIG.dashboard_max_concurrent_per_user}>
          <SchoolSummary schoolId={schoolId} />
        </DashboardQueueProvider>
      ) : null}
    </WorkspaceHome>
  );
}
