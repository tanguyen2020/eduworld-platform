// Home of workspace B (F143 T017, F143-AC-08, F143-AC-10, F143-AC-11; ADMIN_PORTAL §1.3): greeting, "Bắt đầu"
// (a curriculum, a first question, a lesson, a first published question — each from a `limit=1` read of the real API)
// and the shortcuts. Display only (AGENTS R1).
import type { OnboardingStepDef } from '../../../shell/home/onboarding';
import { hasAny } from '../../../shell/home/onboarding';
import { OnboardingChecklist } from '../../../shell/home/OnboardingChecklist';
import { useOnboardingSteps } from '../../../shell/home/useOnboarding';
import { WorkspaceHome } from '../../../shell/home/WorkspaceHome';
import { useSession } from '../../../session/SessionProvider';

const ONE = { limit: 1 } as const;

/** Steps of workspace B (F143-AC-10); action = the portal action of the operation each check reads (ADR-0090). */
export const CONTENT_STEPS: readonly OnboardingStepDef[] = [
  {
    key: 'curriculum',
    labelKey: 'content_studio.home.start.curriculum.title',
    hintKey: 'content_studio.home.start.curriculum.hint',
    ctaKey: 'content_studio.home.start.curriculum.cta',
    actionKey: 'action.content_studio.curriculum.view',
    menuKey: 'menu.content_studio.curriculum',
    check: async (api) => hasAny(await api.call(api.client.GET('/cms/learning/curricula', { params: { query: ONE } }))),
  },
  {
    key: 'question',
    labelKey: 'content_studio.home.start.question.title',
    hintKey: 'content_studio.home.start.question.hint',
    ctaKey: 'content_studio.home.start.question.cta',
    actionKey: 'action.content_studio.question_bank.view',
    menuKey: 'menu.content_studio.question_bank',
    check: async (api) => hasAny(await api.call(api.client.GET('/cms/learning/questions', { params: { query: ONE } }))),
  },
  {
    key: 'lesson',
    labelKey: 'content_studio.home.start.lesson.title',
    hintKey: 'content_studio.home.start.lesson.hint',
    ctaKey: 'content_studio.home.start.lesson.cta',
    actionKey: 'action.content_studio.lessons.view',
    menuKey: 'menu.content_studio.lessons',
    check: async (api) => hasAny(await api.call(api.client.GET('/cms/learning/lessons', { params: { query: ONE } }))),
  },
  {
    key: 'publish',
    labelKey: 'content_studio.home.start.publish.title',
    hintKey: 'content_studio.home.start.publish.hint',
    ctaKey: 'content_studio.home.start.publish.cta',
    actionKey: 'action.content_studio.question_bank.view',
    menuKey: 'menu.content_studio.question_bank',
    check: async (api) => hasAny(await api.call(api.client.GET('/cms/learning/questions', { params: { query: { ...ONE, status: 'published' } } }))),
  },
];

export function ContentHome() {
  const { state } = useSession();
  // the tenant of the data is part of the query keys (platform content when the session has no tenant)
  const scopeKey = state.scope?.kind === 'tenant' ? state.scope.tenantId : 'platform';
  const steps = useOnboardingSteps(CONTENT_STEPS, scopeKey);
  return <WorkspaceHome workspace="content_studio" start={<OnboardingChecklist workspace="content_studio" steps={steps} />} />;
}
