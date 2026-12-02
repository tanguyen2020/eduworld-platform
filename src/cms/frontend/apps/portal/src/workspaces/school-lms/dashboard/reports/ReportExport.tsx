// Export control of workspace C (F056 T036/T037; F056-AC-14, AC-15, AC-16, AC-23): the ops-ui ExportButton driven by
// useReportExport (Idempotency-Key per intent, job polling, link + expiry). Refusals by `code` through
// useExportErrorMessage (shared with workspace D). Hidden when the catalog action is not granted or turned off.
import { ExportButton } from '@eduworld/ops-ui/dashboard';
import type { ReactNode } from 'react';
import { ActionGate } from '../../../../permissions/ActionGate';
import { useExportErrorMessage } from '../../../../shared/dashboard/errors';
import type { LmsReportRequest, ReportRequest } from '../../../../shared/dashboard/reports';
import { useReportExport } from '../api/reportsApi';

export function LmsReportExport({ request, label, disabled }: { request: LmsReportRequest | null; label?: ReactNode; disabled?: boolean }) {
  const exp = useReportExport<LmsReportRequest>('lms');
  const message = useExportErrorMessage(exp.error);
  return (
    <ActionGate actionKey="action.school_lms.reports.export">
      <ExportButton label={label} onExport={() => request && exp.create(request)} pending={exp.pending} job={exp.job} errorMessage={message} disabled={disabled || !request} />
    </ActionGate>
  );
}

export function TenantReportExport({ request, label }: { request: ReportRequest; label?: ReactNode }) {
  const exp = useReportExport<ReportRequest>('tenant');
  const message = useExportErrorMessage(exp.error);
  return (
    <ActionGate actionKey="action.school_lms.reports.export">
      <ExportButton label={label} onExport={() => exp.create(request)} pending={exp.pending} job={exp.job} errorMessage={message} />
    </ActionGate>
  );
}
