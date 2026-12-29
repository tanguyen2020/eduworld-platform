// SearchSelect — the only dropdown of the Admin Portal (owner rule 2026-11-22, ADMIN_PORTAL §1.6, ADR-0047). A plain
// antd Select with: `showSearch`, client-side filtering that ignores case and Vietnamese diacritics (viFilterOption),
// a clear empty state, and a visible warning when the option list was cut by the safety cap of `fetchAllPages`
// (`truncated`). Options are the WHOLE list (portal `fetchAllPages`); never feed it a single API page. Props given by the
// caller win (e.g. `filterOption={false}` + `onSearch` for a server-side search). A multiple select with a controlled
// `searchValue` clears its search text after a pick, as antd does by itself when the text is not controlled.
import { Alert, Empty, Select, type SelectProps } from 'antd';
import type { RefSelectProps } from 'antd/es/select';
import { forwardRef, useImperativeHandle, useLayoutEffect, useRef, type ReactElement, type Ref } from 'react';
import { useTranslation } from 'react-i18next';
import { OPS_UI_NS } from '../i18n';
import { viFilterOption } from './viSearch';

export type SearchSelectProps<V = unknown> = SelectProps<V> & {
  /** The option list was cut by the safety cap of `fetchAllPages`: warn instead of pretending it is complete. */
  truncated?: boolean;
};

function SearchSelectInner<V = unknown>(
  { truncated, popupRender, dropdownRender, 'aria-required': ariaRequired, onSelect, ...props }: SearchSelectProps<V>,
  ref: Ref<RefSelectProps>,
) {
  const { t } = useTranslation(OPS_UI_NS);
  const select = useRef<RefSelectProps>(null);
  useImperativeHandle(ref, () => select.current!, []);
  // Form.Item gives a required control `aria-required`; rc-select would put it on the combobox input AND on the wrapper
  // div, where a role-less element may not carry it (axe aria-allowed-attr, critical — F122 T047). It is set on the
  // combobox only.
  const required = ariaRequired === true || ariaRequired === 'true';
  useLayoutEffect(() => {
    const input = select.current?.nativeElement?.querySelector('input[role="combobox"]');
    if (!input) return;
    if (required) input.setAttribute('aria-required', 'true');
    else input.removeAttribute('aria-required');
  });
  const { mode, searchValue, onSearch, autoClearSearchValue } = props;
  const clearSearch = mode === 'multiple' && searchValue !== undefined && autoClearSearchValue !== false;
  const render = popupRender ?? dropdownRender;
  const withNotice = (menu: ReactElement): ReactElement => {
    const inner = render ? (render(menu) as ReactElement) : menu;
    if (!truncated) return inner;
    return (
      <>
        {inner}
        <Alert type="warning" showIcon banner role="status" data-testid="select-truncated" message={t('select.truncated')} />
      </>
    );
  };
  return (
    <Select<V>
      ref={select}
      showSearch
      filterOption={viFilterOption}
      notFoundContent={<Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('select.empty')} />}
      status={truncated ? 'warning' : undefined}
      {...props}
      onSelect={(value, option) => {
        onSelect?.(value, option);
        if (clearSearch) onSearch?.('');
      }}
      {...(render || truncated ? { popupRender: withNotice } : {})}
    />
  );
}

export const SearchSelect = forwardRef(SearchSelectInner) as <V = unknown>(
  props: SearchSelectProps<V> & { ref?: Ref<RefSelectProps> },
) => ReactElement;
