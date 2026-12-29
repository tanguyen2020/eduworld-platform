// RadioGroup — the radio group of a form (ADR-0047, DESIGN_SYSTEM §4.5). antd's Radio.Group renders a div without a role; a
// required Form.Item puts `aria-required` on it, which is allowed only on role radiogroup (axe aria-allowed-attr, critical).
// The role also makes a screen reader announce the group. Every other prop is antd's. antd forwards `role` (rc-util
// pickAttrs) but its props do not type it.
import { Radio, type RadioGroupProps } from 'antd';

const ROLE = { role: 'radiogroup' } as const;

export function RadioGroup(props: RadioGroupProps) {
  return <Radio.Group {...ROLE} {...props} />;
}
