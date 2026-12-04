// ErrorState (F143 T020, F143-AC-17, DESIGN_SYSTEM §4.3): a page could not load — plain-language title and description,
// the trace id (if any) for support, and one "Thử lại" button. Never shows technical details beyond the trace id
// (AGENTS R14). Strings default to the ops-ui namespace; values from tokens only.
import { Button, Flex, Typography, theme } from 'antd';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { OPS_UI_NS } from '../i18n';

/** Alert icon (decorative, currentColor): ops-ui has no icon dependency. */
const alertIcon = (
  <svg width="1em" height="1em" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.8} strokeLinecap="round" aria-hidden="true">
    <circle cx="12" cy="12" r="9" />
    <path d="M12 7.5v5.5M12 16.5v.01" />
  </svg>
);

export interface ErrorStateProps {
  title?: ReactNode;
  description?: ReactNode;
  traceId?: string | null;
  /** Retry the failed load; omit when retrying makes no sense. */
  onRetry?: () => void;
}

export function ErrorState({ title, description, traceId, onRetry }: ErrorStateProps) {
  const { t } = useTranslation(OPS_UI_NS);
  const { token } = theme.useToken();
  return (
    <Flex vertical align="center" gap="small" role="alert" data-testid="error-state" style={{ paddingBlock: token.paddingXL, textAlign: 'center' }}>
      <span style={{ display: 'inline-flex', fontSize: token.fontSizeHeading2, color: token.colorError }}>{alertIcon}</span>
      <Typography.Text strong style={{ fontSize: token.fontSizeLG }}>
        {title ?? t('states.error.title')}
      </Typography.Text>
      <Typography.Text type="secondary" style={{ maxWidth: token.screenSM }}>
        {description ?? t('states.error.description')}
      </Typography.Text>
      {traceId ? <Typography.Text type="secondary">{t('states.error.trace', { id: traceId })}</Typography.Text> : null}
      {onRetry ? (
        <Button type="primary" onClick={onRetry} style={{ marginBlockStart: token.marginXS }}>
          {t('states.error.retry')}
        </Button>
      ) : null}
    </Flex>
  );
}
