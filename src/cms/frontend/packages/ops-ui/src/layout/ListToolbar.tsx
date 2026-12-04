// ListToolbar (F143 T023, F143-AC-18, DESIGN_SYSTEM §4.3): the row above a list — search and filters on the left,
// list actions (export, bulk…) on the right; wraps on narrow screens. Layout only; values from tokens.
import { Flex } from 'antd';
import type { ReactNode } from 'react';

export interface ListToolbarProps {
  /** Search box and filters. */
  children?: ReactNode;
  /** Actions of the list (right side). */
  actions?: ReactNode;
  /** Accessible name of the toolbar ("Lọc danh sách…"). */
  label?: string;
}

export function ListToolbar({ children, actions, label }: ListToolbarProps) {
  return (
    <Flex justify="space-between" align="center" wrap="wrap" gap="small" role="toolbar" aria-label={label} data-testid="list-toolbar">
      <Flex gap="small" wrap="wrap" align="center" style={{ flex: '1 1 auto', minWidth: 0 }}>
        {children}
      </Flex>
      {actions ? (
        <Flex gap="small" wrap="wrap" align="center">
          {actions}
        </Flex>
      ) : null}
    </Flex>
  );
}
