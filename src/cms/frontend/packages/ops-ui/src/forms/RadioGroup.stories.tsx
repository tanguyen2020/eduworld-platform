// RadioGroup stories (F050-AC-18, TC-UI-005): a required group of a form, light / dark / compact.
import type { Meta, StoryObj } from '@storybook/react';
import { Form } from 'antd';
import { useTranslation } from 'react-i18next';
import { OPS_UI_NS } from '../i18n';
import { RadioGroup } from './RadioGroup';

function RequiredGroup() {
  const { t } = useTranslation(OPS_UI_NS);
  return (
    <Form layout="vertical" initialValues={{ language: 'en' }}>
      <Form.Item name="language" label={t('translations.target')} rules={[{ required: true }]}>
        <RadioGroup
          options={[
            { value: 'en', label: t('translations.lang.en') },
            { value: 'vi', label: t('translations.lang.vi') },
          ]}
        />
      </Form.Item>
    </Form>
  );
}

const meta: Meta<typeof RadioGroup> = {
  title: 'ops-ui/RadioGroup',
  component: RadioGroup,
  render: () => <RequiredGroup />,
};
export default meta;

type Story = StoryObj<typeof RadioGroup>;

export const Light: Story = { parameters: { opsTheme: { mode: 'light', density: 'default' } } };
export const Dark: Story = { parameters: { opsTheme: { mode: 'dark', density: 'default' } } };
export const Compact: Story = { parameters: { opsTheme: { mode: 'light', density: 'compact' } } };
