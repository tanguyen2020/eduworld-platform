// Errors of dashboard reads and report exports, shared by the F056 screens of workspace C and the platform reports of
// workspace D (ADR-0027 §3: a workspace never imports another workspace's code). 403 PERMISSION_DENIED → "Ngoài phạm vi
// quyền" without any data (F056-AC-19); 404 → "Không tìm thấy" without telling whether the resource exists
// (F056-AC-21); DASHBOARD_* → the widget hints of ops-ui (F056-AC-04). Export refusals by `code`: 429
// EXPORT_LIMIT_REACHED (dashboard_export_max_concurrent_per_user) → wait for a running export; 403 FEATURE_DISABLED →
// "tính năng tạm tắt" (the shell reloads getMyPermissions).
import type { DashboardWidgetError } from '@eduworld/ops-ui/dashboard';
import { Typography } from 'antd';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../api/middleware/problem';

export const isOutOfScope = (e: unknown) => e instanceof ApiError && e.status === 403 && e.code !== 'FEATURE_DISABLED';
export const isNotFound = (e: unknown) => e instanceof ApiError && e.status === 404;

/** Widget error of a dashboard read (ops-ui shows the hint of DASHBOARD_* codes itself). */
export function useWidgetError(error: unknown): DashboardWidgetError | null {
  const { t } = useTranslation();
  if (!error) return null;
  if (!(error instanceof ApiError)) return { code: 'UNKNOWN', message: t('error.generic') };
  if (isOutOfScope(error)) return { code: error.code, message: t('dashboard.outOfScope') };
  if (isNotFound(error)) return { code: error.code, message: t('dashboard.notFound') };
  return {
    code: error.code,
    message: (
      <>
        {t(error.i18nKey)}
        {error.traceId ? (
          <Typography.Text type="secondary" copyable={{ text: error.traceId }}>
            {' '}
            {t('shell.problem.traceId', { traceId: error.traceId })}
          </Typography.Text>
        ) : null}
      </>
    ),
  };
}

/** Error message of a refused or failed report export (ops-ui ExportButton `errorMessage`). */
export function useExportErrorMessage(error: unknown): ReactNode {
  const { t } = useTranslation();
  if (!error) return null;
  if (!(error instanceof ApiError)) return t('error.generic');
  if (error.code === 'EXPORT_LIMIT_REACHED' || (error.status === 429 && error.code !== 'DASHBOARD_BUSY')) return t('dashboard.export.limit');
  if (error.code === 'FEATURE_DISABLED') return t('dashboard.featureDisabled');
  if (error.status === 403) return t('dashboard.outOfScope');
  return t(error.i18nKey);
}
