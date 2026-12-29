// "Nhà trường giao trong game" (F141-AC-14, FR-LMS-014, SCHOOL_LMS §4.6): the feature flag
// learning.school_assignments_in_game — off in every tenant until a System Admin turns it on for a tenant integrated
// through SIS. No tenant picked = the platform default (Bật/Tắt); a tenant picked = its effective value and override
// (Bật / Tắt / Theo mặc định platform → state inherit). Reason mandatory, a confirmation, putFeatureFlag with If-Match
// (version of the row) and X-Tenant-Id of the target tenant; 412 reloads the row and says "Đã có người sửa". Display
// only: the backend authorizes (platform.feature_flag.write) and audits every write (AGENTS R7, R20).
import { Alert, App as AntApp, Button, Card, Descriptions, Flex, Form, Radio, Tag } from 'antd';
import { LoadingStatus } from '@eduworld/ops-ui';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionGate } from '../../../permissions/ActionGate';
import { ApiError } from '../../../shared/api/middleware/problem';
import { ProblemMessage } from '../../../shell/ProblemMessage';
import { useFeatureFlags, usePutFeatureFlag, type FeatureFlagState } from '../api/featureFlags';
import { LIMITS } from '../limits';
import { applyFieldErrors, RADIOGROUP, ReasonField, TenantSelect } from '../ui';

/** The flag key (CONFIG_DEFAULTS `learning.school_assignments_in_game`). */
const SCHOOL_ASSIGNMENTS_FLAG = 'learning.school_assignments_in_game';

interface Values {
  state: FeatureFlagState;
  reason: string;
}

const onOff = (v: boolean) => (v ? 'platform.settings.schoolTasksOn' : 'platform.settings.schoolTasksOff');

export function SchoolAssignmentsInGameCard({ canEdit }: { canEdit: boolean }) {
  const { t, i18n } = useTranslation();
  const { modal, message } = AntApp.useApp();
  const [tenantId, setTenantId] = useState<string | undefined>();
  const list = useFeatureFlags('feature', tenantId);
  const put = usePutFeatureFlag();
  const [form] = Form.useForm<Values>();
  const [stale, setStale] = useState(false);
  const flag = list.rows.find((f) => f.flag_key === SCHOOL_ASSIGNMENTS_FLAG);
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = list;

  // The flag list is paged: load the next pages until the row is found (feature flags are few).
  useEffect(() => {
    if (!flag && hasNextPage && !isFetchingNextPage) void fetchNextPage();
  }, [flag, hasNextPage, isFetchingNextPage, fetchNextPage]);

  const current: FeatureFlagState | undefined = !flag
    ? undefined
    : tenantId
      ? flag.tenant_override == null
        ? 'inherit'
        : flag.tenant_override
          ? 'enabled'
          : 'disabled'
      : flag.default_enabled
        ? 'enabled'
        : 'disabled';
  useEffect(() => {
    if (current) form.setFieldValue('state', current);
  }, [current, tenantId, form]);

  const states: FeatureFlagState[] = tenantId ? ['enabled', 'disabled', 'inherit'] : ['enabled', 'disabled'];
  const stateLabel = (s: FeatureFlagState) => t(s === 'inherit' ? 'platform.settings.schoolTasksInherit' : onOff(s === 'enabled'));

  const save = (v: Values) => {
    if (!flag) return;
    const goesOn = v.state === 'enabled' || (v.state === 'inherit' && flag.default_enabled);
    modal.confirm({
      title: t('platform.settings.schoolTasksConfirmTitle'),
      content: t(goesOn ? 'platform.settings.schoolTasksConfirmOn' : 'platform.settings.schoolTasksConfirmOff'),
      okText: t('platform.common.confirm'),
      cancelText: t('platform.common.cancel'),
      onOk: () => {
        setStale(false);
        return put
          .mutateAsync({ flag, body: { scope: tenantId ? 'tenant' : 'platform', state: v.state, reason: v.reason.trim() }, tenantId })
          .then(() => (message.success(t('platform.common.saved')), form.setFieldValue('reason', '')))
          .catch((e: unknown) => {
            if (e instanceof ApiError && e.status === 412) setStale(true);
            applyFieldErrors(form, e, ['state', 'reason'], t, (k) => i18n.exists(k));
          });
      },
    });
  };

  return (
    <Card title={t('platform.settings.schoolTasksTitle')}>
      <Flex vertical gap="middle">
      <Alert type="info" showIcon message={t('platform.settings.schoolTasksHint')} />
      {list.isPending ? <LoadingStatus label={t('app.loading')} /> : null}
      {list.error ? <ProblemMessage error={list.error} /> : null}
      {!list.isPending && !list.error && !flag && !hasNextPage ? <Alert type="warning" showIcon message={t('platform.settings.schoolTasksMissing')} /> : null}
      <Descriptions size="small" column={1}>
        <Descriptions.Item label={t('platform.settings.schoolTasksPlatformDefault')}>
          <span data-testid="school-tasks-default">{flag ? <Tag color={flag.default_enabled ? 'success' : 'default'}>{t(onOff(flag.default_enabled))}</Tag> : '—'}</span>
        </Descriptions.Item>
        {tenantId ? (
          <Descriptions.Item label={t('platform.settings.schoolTasksEffective')}>
            <span data-testid="school-tasks-effective">{flag ? <Tag color={flag.effective_enabled ? 'success' : 'default'}>{t(onOff(flag.effective_enabled))}</Tag> : '—'}</span>
          </Descriptions.Item>
        ) : null}
      </Descriptions>
      <Form layout="vertical" name="school_assignments_in_game_tenant">
        <Form.Item label={t('platform.settings.schoolTasksTenant')} extra={t('platform.settings.schoolTasksTenantHint')}>
          <TenantSelect
            allowClear
            ariaLabel={t('platform.settings.schoolTasksTenant')}
            value={tenantId}
            onChange={(v) => {
              setStale(false);
              setTenantId((v as string | undefined) || undefined);
            }}
          />
        </Form.Item>
      </Form>
      <Form form={form} name="school_assignments_in_game" layout="vertical" disabled={!canEdit || !flag} onFinish={save}>
        <Form.Item name="state" label={t('platform.settings.schoolTasksState')} rules={[{ required: true }]}>
          <Radio.Group {...RADIOGROUP} options={states.map((s) => ({ value: s, label: stateLabel(s) }))} />
        </Form.Item>
        <ReasonField limit={LIMITS.flagReason} />
        {put.error && !stale ? <ProblemMessage error={put.error} /> : null}
        {stale ? <Alert type="warning" showIcon message={t('platform.featureFlags.stale', { version: flag?.version ?? '' })} /> : null}
        {canEdit ? (
          <ActionGate actionKey="action.platform_admin.feature_toggles.update">
            <Button type="primary" htmlType="submit" loading={put.isPending}>
              {t('platform.common.save')}
            </Button>
          </ActionGate>
        ) : null}
      </Form>
      </Flex>
    </Card>
  );
}
