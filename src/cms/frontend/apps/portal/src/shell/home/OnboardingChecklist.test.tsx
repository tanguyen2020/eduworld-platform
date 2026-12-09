// F143-AC-09 (DESIGN_SYSTEM §4.5): a step whose check is still loading shows a named status ("Đang kiểm tra bước này",
// LoadingStatus), never an unnamed spinner or an aria-label on the Spin div. The hidden flag of the card is a MOCK of
// the shell hook (test only).
import { render, screen, within } from '@testing-library/react';
import { I18nextProvider } from 'react-i18next';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import { createI18n } from '../../i18n';
import type { OnboardingStepDef } from './onboarding';
import { OnboardingChecklist } from './OnboardingChecklist';
import type { OnboardingStepView } from './useOnboarding';

vi.mock('./useOnboarding', () => ({ useOnboardingHidden: () => [false, () => {}] }));

const def = (key: string): OnboardingStepDef =>
  ({
    key,
    labelKey: 'shell.home.start.title',
    hintKey: 'shell.home.start.title',
    ctaKey: 'shell.home.start.retry',
    actionKey: 'action.school_lms.schools.view',
    menuKey: 'menu.school_lms.schools',
    check: async () => false,
  }) as OnboardingStepDef;

describe('OnboardingChecklist loading step (DESIGN_SYSTEM §4.5)', () => {
  it('a loading step exposes role="status" named "Đang kiểm tra bước này"; a done step none', async () => {
    const i18n = await createI18n('vi-VN');
    const steps: OnboardingStepView[] = [
      { def: def('a'), status: 'loading', retry: () => {} },
      { def: def('b'), status: 'done', retry: () => {} },
    ];
    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter>
          <OnboardingChecklist workspace="school_lms" steps={steps} />
        </MemoryRouter>
      </I18nextProvider>,
    );
    const status = within(screen.getByTestId('onboarding-step-a')).getByRole('status', { name: 'Đang kiểm tra bước này' });
    expect(status).toHaveAttribute('aria-busy', 'true');
    expect(within(screen.getByTestId('onboarding-step-b')).queryByRole('status')).toBeNull();
    expect(document.querySelector('.ant-spin[aria-label]')).toBeNull();
  });
});
