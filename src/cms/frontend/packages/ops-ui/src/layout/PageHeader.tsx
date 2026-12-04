// PageHeader (F143 T023, F143-AC-18, DESIGN_SYSTEM §4.3): one h1 per page, an optional one-line description in plain
// language, and the page actions (at most one primary) on the right; wraps under the title on narrow screens. Values
// from tokens only.
import { Flex, Typography, theme } from 'antd';
import type { ReactNode } from 'react';

export interface PageHeaderProps {
  title: ReactNode;
  /** One sentence: what the page is for (plain words, no jargon). */
  description?: ReactNode;
  /** Page actions; the primary one last. */
  extra?: ReactNode;
  /** id of the h1 (landmarks and tables point at it with aria-labelledby). */
  titleId?: string;
}

export function PageHeader({ title, description, extra, titleId }: PageHeaderProps) {
  const { token } = theme.useToken();
  return (
    <Flex justify="space-between" align={description ? 'flex-start' : 'center'} wrap="wrap" gap="small" data-testid="page-header">
      <div style={{ minWidth: 0, flex: '1 1 auto' }}>
        <Typography.Title level={1} id={titleId} style={description ? { marginBlockEnd: token.marginXXS } : undefined}>
          {title}
        </Typography.Title>
        {description ? (
          <Typography.Paragraph type="secondary" style={{ marginBlockEnd: token.marginSM, maxWidth: token.screenMD }} data-testid="page-description">
            {description}
          </Typography.Paragraph>
        ) : null}
      </div>
      {extra ? (
        <Flex gap="small" wrap="wrap" align="center">
          {extra}
        </Flex>
      ) : null}
    </Flex>
  );
}
