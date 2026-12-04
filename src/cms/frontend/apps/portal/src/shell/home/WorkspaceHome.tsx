// Home of a workspace (F143 T016, F143-AC-08, ADMIN_PORTAL §1.3): the index route of every workspace shows this page
// instead of jumping to the first menu — a greeting by the viewer's local hour, what the workspace is for, the optional
// "Bắt đầu" list and summary (given by the workspace), and shortcuts to every visible menu by navigation group.
// Display only (AGENTS R1): menus come from the catalog filtered by getMyPermissions; numbers from the workspace's API.
import { Card, Col, Flex, Row, Typography, theme } from 'antd';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { Link } from 'react-router-dom';
import type { WorkspaceKey } from '../../generated/menu-catalog';
import { workspaceByKey } from '../../permissions/menuRegistry';
import { usePermissions } from '../../permissions/usePermissions';
import { useMe } from '../../shared/api/hooks/useMe';
import { navTree, workspaceDescriptionKey } from '../navigation';
import { greetingOf } from './onboarding';

export interface WorkspaceHomeProps {
  workspace: WorkspaceKey;
  /** "Bắt đầu" list (OnboardingChecklist) of the workspace, if any. */
  start?: ReactNode;
  /** Summary of the workspace (KPIs), if any. */
  children?: ReactNode;
}

export function WorkspaceHome({ workspace, start, children }: WorkspaceHomeProps) {
  const { t } = useTranslation();
  const { token } = theme.useToken();
  const { view } = usePermissions();
  const me = useMe();
  const ws = workspaceByKey(workspace);
  const groups = view ? navTree(ws, view) : [];
  const name = me.data?.display_name;
  const greeting = t(`shell.home.greeting.${greetingOf(new Date().getHours())}`);
  return (
    <Flex vertical gap="large" data-testid="workspace-home">
      <header>
        <Typography.Title level={1} style={{ marginBlockEnd: token.marginXXS }}>
          {name ? t('shell.home.greetingNamed', { greeting, name }) : greeting}
        </Typography.Title>
        <Typography.Text type="secondary">{t('shell.home.lead', { workspace: t(ws.labelKey), description: t(workspaceDescriptionKey(workspace)) })}</Typography.Text>
      </header>
      {start}
      {children}
      <section aria-labelledby="ew-home-shortcuts">
        <Typography.Title level={2} id="ew-home-shortcuts" style={{ fontSize: token.fontSizeHeading4 }}>
          {t('shell.home.shortcuts')}
        </Typography.Title>
        <Row gutter={[token.margin, token.margin]}>
          {groups.map((g) => {
            const Icon = g.icon;
            return (
              <Col key={g.key} xs={24} md={12} xl={8}>
                <Card
                  size="small"
                  style={{ height: '100%' }}
                  data-testid={`home-group-${g.key}`}
                  title={
                    <Flex align="center" gap="small">
                      <Icon aria-hidden />
                      <Typography.Title level={3} style={{ margin: 0, fontSize: token.fontSizeHeading5 }}>
                        {t(g.labelKey)}
                      </Typography.Title>
                    </Flex>
                  }
                >
                  <ul style={{ listStyle: 'none', margin: 0, padding: 0, display: 'flex', flexDirection: 'column', gap: token.marginXS }}>
                    {g.menus.map((m) => (
                      <li key={m.key}>
                        <Link to={m.path}>{t(m.labelKey)}</Link>
                      </li>
                    ))}
                  </ul>
                </Card>
              </Col>
            );
          })}
        </Row>
      </section>
    </Flex>
  );
}
