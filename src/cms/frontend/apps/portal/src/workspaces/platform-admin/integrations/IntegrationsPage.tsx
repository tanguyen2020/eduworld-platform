// Menu "Tích hợp — Keycloak · APISIX (tham chiếu)" (F059 US7, F059-AC-22/23, FR-AUTH-012, ADMIN_PORTAL §10): read only.
// Tab "Keycloak · APISIX" (action integrations.view) shows getIntegrationOverview (OQ F059-2); configuration changes go
// through realm-as-code / route-as-code (F004). The "SIS" tab (action tenants.sis_connections: SIS connections of every
// tenant with their schools and sync runs) is deferred out of this version (ADR-0110) and hidden unless the runtime key sisContractEnabled is true;
// SisConnectionsTab stays in the repo. No input that writes anything, no secret, credential or token: only schema fields.
import { Tabs, Typography } from 'antd';
import { useTranslation } from 'react-i18next';
import { actionStatus } from '../../../permissions/menuRegistry';
import { usePermissions } from '../../../permissions/usePermissions';
import { usePortalRuntime } from '../../../app/runtime';
import { sisContractEnabled } from '../../../shared/deferred';
import { PageTitle } from '../ui';
import { IntegrationOverviewTab } from './IntegrationOverviewTab';
import { SisConnectionsTab } from './SisConnectionsTab';

export function IntegrationsPage({ title, description }: { title: string; description?: string }) {
  const { t } = useTranslation();
  const { view } = usePermissions();
  const { config } = usePortalRuntime();
  const canOverview = !!view && actionStatus('action.platform_admin.integrations.view', view) === 'enabled';
  const canSis = sisContractEnabled(config) && !!view && actionStatus('action.platform_admin.tenants.sis_connections', view) === 'enabled';
  const items = [
    { key: 'reference', label: t('platform.integrations.tabReference'), children: <IntegrationOverviewTab enabled={canOverview} /> },
    ...(canSis ? [{ key: 'sis', label: t('platform.integrations.tabSis'), children: <SisConnectionsTab /> }] : []),
  ];
  return (
    <section>
      <PageTitle title={title} description={description} />
      <Typography.Paragraph type="secondary">{t('platform.integrations.readOnly')}</Typography.Paragraph>
      <Tabs items={items} destroyOnHidden />
    </section>
  );
}
