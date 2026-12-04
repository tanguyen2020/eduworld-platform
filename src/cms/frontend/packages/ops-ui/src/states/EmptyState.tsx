// EmptyState (F143 T020, F143-AC-14/15, DESIGN_SYSTEM §4.3): a friendly "nothing here yet" — a decorative icon in a soft
// brand circle (hidden from screen readers), a title, a plain-language description and AT MOST ONE next action (the
// caller passes it only when the user may do it, ADR-0090). Values from tokens only; no API calls (ADMIN_PORTAL §1.1).
import { Flex, Typography, theme } from 'antd';
import type { ReactNode } from 'react';

/** Tray icon (decorative, currentColor): ops-ui has no icon dependency. */
const trayIcon = (
  <svg width="1em" height="1em" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.8} strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
    <path d="M3 13h5l1.5 3h5L16 13h5" />
    <path d="M5.5 5h13L21 13v5a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1v-5z" />
  </svg>
);

export interface EmptyStateProps {
  title: ReactNode;
  description?: ReactNode;
  /** The one next action (a Button or Link); omit when the user may not act. */
  action?: ReactNode;
  /** Decorative icon (default: inbox). */
  icon?: ReactNode;
  /** Smaller paddings for tables, lists and dialogs. */
  compact?: boolean;
}

export function EmptyState({ title, description, action, icon, compact = false }: EmptyStateProps) {
  const { token } = theme.useToken();
  const circle = compact ? token.controlHeightLG : token.controlHeightLG * 1.5;
  return (
    <Flex vertical align="center" gap="small" data-testid="empty-state" style={{ paddingBlock: compact ? token.paddingMD : token.paddingXL, textAlign: 'center' }}>
      <span
        aria-hidden="true"
        style={{
          display: 'inline-flex',
          alignItems: 'center',
          justifyContent: 'center',
          width: circle,
          height: circle,
          borderRadius: '50%',
          background: 'var(--ew-ops-color-bg-brand-subtle)',
          color: 'var(--ew-ops-color-text-on-brand-subtle)',
          fontSize: compact ? token.fontSizeHeading4 : token.fontSizeHeading2,
        }}
      >
        {icon ?? trayIcon}
      </span>
      <Typography.Text strong style={{ fontSize: compact ? token.fontSize : token.fontSizeLG }}>
        {title}
      </Typography.Text>
      {description ? (
        <Typography.Text type="secondary" style={{ maxWidth: token.screenSM }}>
          {description}
        </Typography.Text>
      ) : null}
      {action ? <div style={{ marginBlockStart: token.marginXS }}>{action}</div> : null}
    </Flex>
  );
}
