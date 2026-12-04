// PageSkeleton (F143 T020, F143-AC-16, DESIGN_SYSTEM §4.3): first load of a page, a workspace chunk or the shell — a
// skeleton shaped like the page (title + toolbar + rows, or cards) instead of a lone spinner. `aria-busy` and the
// accessible name "Đang tải" (ops-ui namespace unless `label` is given). Values from tokens only.
import { Flex, Skeleton, theme } from 'antd';
import { useTranslation } from 'react-i18next';
import { OPS_UI_NS } from '../i18n';

export interface PageSkeletonProps {
  /** `list`: title, toolbar, table rows · `cards`: title and a grid of cards (home, dashboards). */
  variant?: 'list' | 'cards';
  /** Accessible name (default: "Đang tải"). */
  label?: string;
}

export function PageSkeleton({ variant = 'list', label }: PageSkeletonProps) {
  const { t } = useTranslation(OPS_UI_NS);
  const { token } = theme.useToken();
  return (
    <div role="status" aria-busy="true" aria-label={label ?? t('states.loading')} data-testid="page-skeleton">
      <Flex vertical gap="large">
        <Skeleton active title={{ width: '40%' }} paragraph={{ rows: 1, width: '60%' }} />
        {variant === 'cards' ? (
          <Flex gap="middle" wrap>
            {[0, 1, 2, 3].map((i) => (
              <div key={i} style={{ flex: `1 1 ${token.screenXS / 2}px`, padding: token.paddingMD, borderRadius: token.borderRadiusLG, border: `${token.lineWidth}px ${token.lineType} ${token.colorBorderSecondary}` }}>
                <Skeleton active title={false} paragraph={{ rows: 2 }} />
              </div>
            ))}
          </Flex>
        ) : (
          <>
            <Flex gap="small">
              <Skeleton.Input active />
              <Skeleton.Button active />
            </Flex>
            <Skeleton active title={false} paragraph={{ rows: 6 }} />
          </>
        )}
      </Flex>
    </div>
  );
}
