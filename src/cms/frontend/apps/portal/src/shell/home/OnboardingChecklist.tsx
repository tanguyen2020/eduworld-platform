// "Bắt đầu" card of a workspace home (F143 T016, F143-AC-09..12): the visible steps with their status from the API,
// "x/y bước", one button per step to the menu doing it, "Ẩn hướng dẫn". When every step is done the card shrinks to
// "Đã hoàn tất các bước đầu". Display only: steps and their checks come from the workspace home (onboarding.ts).
import { CheckCircleFilled, ExclamationCircleOutlined } from '@ant-design/icons';
import { LoadingStatus } from '@eduworld/ops-ui';
import { Button, Card, Flex, Progress, Tag, Typography, theme } from 'antd';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import type { WorkspaceKey } from '../../generated/menu-catalog';
import { menuByKey } from '../../permissions/menuRegistry';
import { progress, type StepStatus } from './onboarding';
import { useOnboardingHidden, type OnboardingStepView } from './useOnboarding';

function StepIcon({ status, index }: { status: StepStatus; index: number }) {
  const { t } = useTranslation();
  const { token } = theme.useToken();
  const circle = {
    width: token.controlHeight,
    height: token.controlHeight,
    borderRadius: '50%',
    flex: 'none',
    display: 'inline-flex',
    alignItems: 'center',
    justifyContent: 'center',
    fontWeight: token.fontWeightStrong,
    background: 'var(--ew-ops-color-bg-brand-subtle)',
    color: 'var(--ew-ops-color-text-on-brand-subtle)',
  } as const;
  if (status === 'done') return <CheckCircleFilled aria-hidden style={{ fontSize: token.controlHeight, color: token.colorSuccess, flex: 'none' }} />;
  if (status === 'loading') return <span style={circle}><LoadingStatus size="small" label={t('shell.home.start.checking')} /></span>;
  if (status === 'unknown') return <span style={circle}><ExclamationCircleOutlined aria-hidden /></span>;
  return (
    <span aria-hidden style={circle}>
      {index + 1}
    </span>
  );
}

export function OnboardingChecklist({ workspace, steps }: { workspace: WorkspaceKey; steps: readonly OnboardingStepView[] }) {
  const { t } = useTranslation();
  const { token } = theme.useToken();
  const navigate = useNavigate();
  const [hidden, setHidden] = useOnboardingHidden(workspace);
  if (hidden || steps.length === 0) return null;
  const p = progress(steps.map((s) => s.status));
  const firstTodo = steps.findIndex((s) => s.status === 'todo');
  return (
    <Card
      data-testid="onboarding"
      title={
        <Flex align="center" gap="small" wrap>
          <Typography.Title level={2} style={{ margin: 0, fontSize: token.fontSizeHeading4 }} id="ew-onboarding-title">
            {t('shell.home.start.title')}
          </Typography.Title>
          <Tag color={p.complete ? 'success' : 'processing'} data-testid="onboarding-progress">
            {t('shell.home.start.progress', { done: p.done, total: p.total })}
          </Tag>
        </Flex>
      }
      extra={
        <Button type="link" onClick={() => setHidden(true)} data-testid="onboarding-hide">
          {t('shell.home.start.hide')}
        </Button>
      }
      aria-labelledby="ew-onboarding-title"
      role="region"
    >
      {p.complete ? (
        <Typography.Text type="secondary">{t('shell.home.start.complete')}</Typography.Text>
      ) : (
        <Flex vertical gap="middle">
          <Progress percent={Math.round((p.done / p.total) * 100)} showInfo={false} aria-hidden />
          <ol style={{ listStyle: 'none', margin: 0, padding: 0, display: 'flex', flexDirection: 'column', gap: token.marginSM }}>
            {steps.map((s, i) => (
              <li key={s.def.key} data-testid={`onboarding-step-${s.def.key}`} data-status={s.status}>
                <Flex align="center" gap="middle" wrap>
                  <StepIcon status={s.status} index={i} />
                  <Flex vertical style={{ flex: 1, minWidth: token.screenXS / 2 }}>
                    <Typography.Text strong delete={s.status === 'done'}>
                      {t(s.def.labelKey)}
                    </Typography.Text>
                    <Typography.Text type="secondary">
                      {s.status === 'done' ? t('shell.home.start.done') : s.status === 'unknown' ? t('shell.home.start.unknown') : t(s.def.hintKey)}
                    </Typography.Text>
                  </Flex>
                  {s.status === 'unknown' ? (
                    <Button onClick={s.retry}>{t('shell.home.start.retry')}</Button>
                  ) : s.status !== 'done' ? (
                    <Button type={i === firstTodo ? 'primary' : 'default'} onClick={() => navigate(menuByKey(s.def.menuKey)?.path ?? '')}>
                      {t(s.def.ctaKey)}
                    </Button>
                  ) : null}
                </Flex>
              </li>
            ))}
          </ol>
        </Flex>
      )}
    </Card>
  );
}
