// Presentational helpers shared by the screens of workspace D (F057): page heading, reason field with the OpenAPI
// limits and a character counter (F057-AC-21), Tenant cell (name + type, "Platform" for platform data), large-screen
// switch (ADMIN_PORTAL §1.5), timestamps, mapping of `422 VALIDATION_FAILED` to form fields. No business rule here.
import { openapiInputProps, openapiRules, OPS_UI_NS, PageHeader } from '@eduworld/ops-ui';
import { Form, Input, Tag, theme, type FormInstance } from 'antd';
import dayjs from 'dayjs';
import { type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { mapValidationErrors } from '../../shared/api/mapValidationErrors';
import { ApiError } from '../../shared/api/middleware/problem';
import { IdLabel } from '../../shared/ui/IdLabel';
import { useMediaQuery } from '../../shell/useMediaQuery';
import type { FieldLimit } from './limits';
import type { TenantSummary } from './api/tenants';

/** Header of a workspace D screen: the ops-ui page template (F143-AC-18) — one h1, optional description, actions. */
export function PageTitle({ title, description, extra }: { title: string; description?: ReactNode; extra?: ReactNode }) {
  return <PageHeader title={title} description={description} extra={extra} />;
}

/** Text field limited by an OpenAPI string schema: hard cap, counter, translated rules (ops-ui F050-AC-09). */
export function LimitedField({ name, label, limit, required, textarea, help, extraRules = [] }: {
  name: string | (string | number)[];
  label: string;
  limit: FieldLimit;
  required?: boolean;
  textarea?: boolean;
  help?: string;
  extraRules?: Parameters<typeof Form.Item>[0]['rules'];
}) {
  const { t } = useTranslation(OPS_UI_NS);
  const schema = { type: 'string', maxLength: limit.maxLength, minLength: limit.minLength, pattern: 'pattern' in limit ? limit.pattern : undefined };
  return (
    <Form.Item name={name} label={label} extra={help} rules={[...openapiRules(schema, { required, t }), ...(extraRules ?? [])]}>
      {textarea ? <Input.TextArea autoSize={{ minRows: 2, maxRows: 6 }} {...openapiInputProps(schema)} /> : <Input {...openapiInputProps(schema)} />}
    </Form.Item>
  );
}

/** Hard cap + counter of a free-text filter input (search, action…) from an OpenAPI string limit (F059-AC-27). */
export function limitInputProps(limit: FieldLimit) {
  const schema = { type: 'string', maxLength: limit.maxLength };
  return openapiInputProps(schema);
}

/** Mandatory reason of a platform write (min/max of the operation's schema). */
export function ReasonField({ limit, required = true, name = 'reason' }: { limit: FieldLimit; required?: boolean; name?: string }) {
  const { t } = useTranslation();
  return <LimitedField name={name} label={t('platform.common.reason')} limit={limit} required={required} textarea />;
}

export function TenantCell({ tenantId, directory }: { tenantId?: string | null; directory: ReadonlyMap<string, TenantSummary> }) {
  const { t } = useTranslation();
  if (!tenantId) return <Tag>{t('platform.common.platformScope')}</Tag>;
  const x = directory.get(tenantId);
  if (!x) return <IdLabel kind="tenant" id={tenantId} />;
  return (
    <span>
      {x.name} <Tag>{t(`shell.tenantType.${x.tenant_type}`)}</Tag>
    </span>
  );
}

/** Tenant picker of workspace D dialogs (shared with the AssignToTenantsDialog of src/shared/assignments). */
export { TenantSelect } from '../../shared/tenancy/TenantSelect';

/** Props of a Radio.Group in a required Form.Item: it puts aria-required on the group's div, allowed only on a radiogroup (axe aria-allowed-attr). */
export const RADIOGROUP = { role: 'radiogroup' } as const;

/** ≥ md breakpoint: write tasks (assign, clone, tenant forms) need it; smaller screens are read only. */
export function useLargeScreen(): boolean {
  const { token } = theme.useToken();
  return useMediaQuery(`(min-width: ${token.screenMD}px)`);
}

export const formatTime = (ts?: string | null): string => (ts ? dayjs(ts).format('DD/MM/YYYY HH:mm') : '');

/** `422 VALIDATION_FAILED` errors[] → form fields; returns true when every error landed on a field. */
export function applyFieldErrors(form: FormInstance, error: unknown, fields: readonly string[], t: (k: string) => string, exists: (k: string) => boolean): boolean {
  if (!(error instanceof ApiError)) return false;
  const { fields: updates, unknown } = mapValidationErrors(error, fields, t, exists);
  if (updates.length) form.setFields(updates);
  return updates.length > 0 && unknown.length === 0;
}
