// LoadingStatus (DESIGN_SYSTEM §4.5): an inline/section loading spinner with an accessible name. antd `Spin` renders
// a plain `div`, on which `aria-label` is prohibited (axe aria-prohibited-attr), so the name sits on a `role="status"`
// wrapper (polite live region) and the spinner itself is decorative. Use `PageSkeleton` for the first load of a page;
// this is for a section, a card or a short wait. Default name "Đang tải" (ops-ui namespace unless `label` is given).
import { Spin } from 'antd';
import type { SpinProps } from 'antd';
import { useTranslation } from 'react-i18next';
import { OPS_UI_NS } from '../i18n';

export interface LoadingStatusProps {
  /** Accessible name (default: "Đang tải"). */
  label?: string;
  /** Spinner size (antd Spin). */
  size?: SpinProps['size'];
  /** Test id of the status wrapper (default `loading-status`). */
  'data-testid'?: string;
}

export function LoadingStatus({ label, size, 'data-testid': testId = 'loading-status' }: LoadingStatusProps) {
  const { t } = useTranslation(OPS_UI_NS);
  return (
    <span role="status" aria-busy="true" aria-label={label ?? t('states.loading')} data-testid={testId} style={{ display: 'inline-flex' }}>
      <Spin size={size} aria-hidden />
    </span>
  );
}
