// A required Form.Item puts aria-required on the group element: allowed only on role radiogroup (axe aria-allowed-attr).
import { render, screen } from '@testing-library/react';
import { Form } from 'antd';
import { describe, expect, it } from 'vitest';
import { RadioGroup } from './RadioGroup';

describe('RadioGroup', () => {
  it('is a radiogroup carrying the aria-required of its Form.Item; props and options pass through', () => {
    render(
      <Form initialValues={{ x: 'b' }}>
        <Form.Item name="x" label="scope" rules={[{ required: true }]}>
          <RadioGroup aria-label="scope" options={[{ value: 'a', label: 'A' }, { value: 'b', label: 'B' }]} />
        </Form.Item>
      </Form>,
    );
    expect(screen.getByRole('radiogroup', { name: 'scope' })).toHaveAttribute('aria-required', 'true');
    expect(screen.getByRole('radio', { name: 'B' })).toBeChecked();
  });
});
