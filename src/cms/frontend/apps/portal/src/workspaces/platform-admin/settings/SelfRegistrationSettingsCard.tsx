// Self-registration switch (F135-AC-25, ADR-0104): self_registration_enabled — on: the game shows "Tạo tài khoản" and
// students can create an account in the common tenant; off (incident): the button disappears and registerStudent answers
// 403 REGISTRATION_DISABLED, password recovery keeps working. Saving needs a reason (audit) and a confirmation.
import { App as AntApp, Button, Card, Form, Switch, Tag } from 'antd';
import { LoadingStatus } from '@eduworld/ops-ui';
import { useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionGate } from '../../../permissions/ActionGate';
import { ProblemMessage } from '../../../shell/ProblemMessage';
import { usePutSelfRegistrationSettings, useSelfRegistrationSettings } from '../api/selfRegistration';
import { LIMITS } from '../limits';
import { applyFieldErrors, ReasonField } from '../ui';

interface Values {
  enabled: boolean;
  reason: string;
}

export function SelfRegistrationSettingsCard({ canEdit }: { canEdit: boolean }) {
  const { t, i18n } = useTranslation();
  const { modal, message } = AntApp.useApp();
  const current = useSelfRegistrationSettings();
  const put = usePutSelfRegistrationSettings();
  const [form] = Form.useForm<Values>();

  useEffect(() => {
    if (current.data) form.setFieldsValue({ enabled: current.data.enabled });
  }, [current.data, form]);

  const save = (v: Values) =>
    modal.confirm({
      title: t('platform.settings.selfRegConfirmTitle'),
      content: t(v.enabled ? 'platform.settings.selfRegConfirmOn' : 'platform.settings.selfRegConfirmOff'),
      okText: t('platform.common.confirm'),
      cancelText: t('platform.common.cancel'),
      onOk: () =>
        put
          .mutateAsync({ enabled: v.enabled, reason: v.reason.trim() })
          .then(() => (message.success(t('platform.common.saved')), form.setFieldValue('reason', '')))
          .catch((e: unknown) => {
            applyFieldErrors(form, e, ['enabled', 'reason'], t, (k) => i18n.exists(k));
          }),
    });

  const d = current.data;
  return (
    <Card title={t('platform.settings.selfRegTitle')} extra={d?.is_default ? <Tag>{t('platform.settings.curfewDefault')}</Tag> : null}>
      {current.isPending ? <LoadingStatus label={t('app.loading')} /> : null}
      {current.error ? <ProblemMessage error={current.error} /> : null}
      <Form form={form} name="self_registration" layout="vertical" disabled={!canEdit || !d} onFinish={save}>
        <Form.Item name="enabled" label={t('platform.settings.selfRegEnabled')} valuePropName="checked" extra={t('platform.settings.selfRegHint')}>
          <Switch aria-label={t('platform.settings.selfRegEnabled')} />
        </Form.Item>
        <ReasonField limit={LIMITS.selfRegistrationReason} />
        {put.error ? <ProblemMessage error={put.error} /> : null}
        <ActionGate actionKey="action.platform_admin.system_settings.edit">
          <Button type="primary" htmlType="submit" loading={put.isPending}>
            {t('platform.common.save')}
          </Button>
        </ActionGate>
      </Form>
    </Card>
  );
}
