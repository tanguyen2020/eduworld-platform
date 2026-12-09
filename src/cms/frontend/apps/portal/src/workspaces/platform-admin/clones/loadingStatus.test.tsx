// F057-AC-07 (DESIGN_SYSTEM §4.5): the clone job still running and the dependency preview still loading each expose a
// named status (LoadingStatus), never an unnamed spinner or an aria-label on the Spin div. The job query is a MOCK of
// the api hook (test only).
import { render, screen } from '@testing-library/react';
import type { ReactNode } from 'react';
import { I18nextProvider } from 'react-i18next';
import { describe, expect, it, vi } from 'vitest';
import { createI18n } from '../../../i18n';
import { registerPlatformI18n } from '../../../i18n/platform';
import type { TenantCloneJob } from '../api/clones';
import { CloneJobView } from './CloneJobPage';
import { ClonePreviewView } from './ClonePreviewStep';

const mock = vi.hoisted(() => ({ job: undefined as Partial<TenantCloneJob> | undefined }));
vi.mock('../api/clones', () => ({ useCloneJob: () => ({ data: mock.job, error: null }) }));

async function renderVi(node: ReactNode) {
  const i18n = await createI18n('vi-VN');
  registerPlatformI18n(i18n);
  render(<I18nextProvider i18n={i18n}>{node}</I18nextProvider>);
}

describe('clone loading states (DESIGN_SYSTEM §4.5)', () => {
  it('running job: status "Đang tải…" next to the job status tag; gone once the job is final', async () => {
    mock.job = { status: 'running', resource_type: 'question_set' };
    await renderVi(<CloneJobView jobId="job-1" />);
    expect(screen.getByRole('status', { name: 'Đang tải…' })).toHaveAttribute('aria-busy', 'true');
    expect(document.querySelector('.ant-spin[aria-label]')).toBeNull();
  });

  it('final job: no loading status', async () => {
    mock.job = { status: 'succeeded', resource_type: 'question_set' };
    await renderVi(<CloneJobView jobId="job-1" />);
    expect(screen.getByTestId('clone-status')).toBeInTheDocument();
    expect(screen.queryByRole('status')).toBeNull();
  });

  it('preview loading: status named after the visible preview text', async () => {
    await renderVi(<ClonePreviewView state={{ kind: 'loading' }} onBack={() => {}} onNext={() => {}} onRetry={() => {}} />);
    const status = screen.getByRole('status', { name: 'Đang xem trước đồ thị phụ thuộc…' });
    expect(status).toHaveAttribute('aria-busy', 'true');
    expect(document.querySelector('.ant-spin[aria-label]')).toBeNull();
  });
});
