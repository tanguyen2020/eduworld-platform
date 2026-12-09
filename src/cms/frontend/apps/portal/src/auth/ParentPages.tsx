// Public parent pages of student self-registration (F135-AC-13, AC-20, ADR-0104): the links of the parent emails.
// - /phu-huynh/xac-nhan?token=…: confirmParentEmail once on open → "Cảm ơn phụ huynh đã xác nhận"; 410 LINK_EXPIRED (wrong,
//   expired or used link) → one generic sentence that never tells which account.
// - /phu-huynh/dat-lai-mat-khau?token=…: new password + confirmation → resetPasswordByParentLink (Idempotency-Key) → the
//   new recovery code, shown once (never stored).
// Like /reset-password the token is read then removed from the address bar at once (history.replaceState), kept in memory
// only, never sent to telemetry; no sign-in, no workspace chunk, the whole portal runs with Referrer-Policy: no-referrer.
import { LoadingStatus } from '@eduworld/ops-ui';
import { Alert, Button, Flex, Form, Input, Result, Typography } from 'antd';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { usePortalRuntime } from '../app/runtime';
import type { ApiError } from '../shared/api/middleware/problem';
import { AuthLayout } from './AuthLayout';
import type { PasswordRecoveryResult } from './authApi';
import { deviceId } from './deviceId';

/** `maxLength` of `new_password` of ParentPasswordReset. */
export const PARENT_PASSWORD_MAX_LENGTH = 128;
const LINK_TOKEN = /^[A-Za-z0-9_-]{16,128}$/;

let parentToken: string | null = null;

/** In-memory holder of the parent link token (cleared when used or when the page is left). */
export const parentTokenStore = {
  set(v: string): void {
    parentToken = v;
  },
  get(): string | null {
    return parentToken;
  },
  clear(): void {
    parentToken = null;
  },
};

/** Reads `?token=` once, keeps it in memory and removes it from the address bar and history entry at once. */
export function takeParentTokenFromUrl(win: Pick<Window, 'location' | 'history'> = window): string | null {
  const url = new URL(win.location.href);
  const token = url.searchParams.get('token');
  if (token !== null) {
    url.searchParams.delete('token');
    win.history.replaceState(null, '', `${url.pathname}${url.search}${url.hash}`);
    if (LINK_TOKEN.test(token)) parentTokenStore.set(token);
  }
  return parentTokenStore.get();
}

function Expired() {
  const { t } = useTranslation();
  return <Result status="warning" title={t('shell.parent.expiredTitle')} subTitle={t('shell.parent.expiredDescription')} />;
}

function errorText(t: (k: string) => string, e: ApiError): string {
  return t(e.i18nKey);
}

export function ParentConfirmPage() {
  const { t } = useTranslation();
  const rt = usePortalRuntime();
  const [token] = useState(() => takeParentTokenFromUrl());
  const [state, setState] = useState<'pending' | 'confirmed' | 'expired' | 'error'>(token ? 'pending' : 'expired');
  const [error, setError] = useState<string | null>(null);
  const sent = useRef(false);
  useEffect(() => {
    if (!token || sent.current) return;
    sent.current = true; // one call per link (React strict mode runs effects twice)
    void rt.authApi.confirmParentEmail({ token }).then((r) => {
      parentTokenStore.clear();
      if (r.ok) setState('confirmed');
      else if (r.error.code === 'LINK_EXPIRED' || r.status === 410) setState('expired');
      else {
        setError(errorText(t, r.error));
        setState('error');
      }
    });
  }, [token, rt, t]);
  useEffect(() => () => parentTokenStore.clear(), []);
  return (
    <AuthLayout title={t('shell.parent.confirmTitle')}>
      {state === 'pending' ? (
        <Flex vertical align="center" gap="middle">
          <LoadingStatus label={t('shell.parent.confirming')} />
          <Typography.Text>{t('shell.parent.confirming')}</Typography.Text>
        </Flex>
      ) : null}
      {state === 'confirmed' ? <Result status="success" title={t('shell.parent.confirmed')} subTitle={t('shell.parent.confirmedDescription')} /> : null}
      {state === 'expired' ? <Expired /> : null}
      {state === 'error' && error ? <Alert type="error" showIcon message={error} role="alert" /> : null}
    </AuthLayout>
  );
}

interface PasswordValues {
  new_password: string;
  confirm: string;
}

export function ParentResetPasswordPage() {
  const { t } = useTranslation();
  const rt = usePortalRuntime();
  const [form] = Form.useForm<PasswordValues>();
  const [token] = useState(() => takeParentTokenFromUrl());
  const [expired, setExpired] = useState(!token);
  const [done, setDone] = useState<PasswordRecoveryResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  useEffect(() => () => parentTokenStore.clear(), []);

  const onFinish = async (v: PasswordValues) => {
    if (!token) return;
    setSubmitting(true);
    setError(null);
    const r = await rt.authApi.resetPasswordByParentLink({ token, new_password: v.new_password, device_id: deviceId() });
    setSubmitting(false);
    form.setFieldsValue({ new_password: '', confirm: '' });
    if (r.ok) {
      parentTokenStore.clear();
      setDone(r.data);
      return;
    }
    if (r.error.code === 'LINK_EXPIRED' || r.status === 410) {
      parentTokenStore.clear();
      setExpired(true);
      return;
    }
    if (r.error.code === 'VALIDATION_FAILED') {
      form.setFields([{ name: 'new_password', errors: [t('shell.setup.policyViolation')] }]);
      return;
    }
    setError(errorText(t, r.error));
  };

  if (expired) {
    return (
      <AuthLayout title={t('shell.parent.resetTitle')}>
        <Expired />
      </AuthLayout>
    );
  }
  if (done) {
    return (
      <AuthLayout title={t('shell.parent.resetTitle')}>
        <Result status="success" title={t('shell.parent.resetDone')} subTitle={t('shell.parent.resetDoneDescription')} />
        <Flex vertical gap="small" align="center">
          <Typography.Text>
            {t('shell.parent.username')}: <Typography.Text code>{done.username}</Typography.Text>
          </Typography.Text>
          {done.recovery_code ? (
            <Typography.Title level={3} copyable aria-label={t('shell.parent.recoveryCode')}>
              {done.recovery_code}
            </Typography.Title>
          ) : null}
        </Flex>
      </AuthLayout>
    );
  }
  return (
    <AuthLayout title={t('shell.parent.resetTitle')}>
      <Flex vertical gap="middle">
        <Typography.Paragraph>{t('shell.parent.resetDescription')}</Typography.Paragraph>
        {error ? <Alert type="error" showIcon message={error} role="alert" /> : null}
        <Form<PasswordValues> form={form} layout="vertical" requiredMark={false} onFinish={onFinish} disabled={submitting}>
          <Form.Item name="new_password" label={t('shell.setup.newPassword')} extra={t('shell.setup.policyHint')} rules={[{ required: true, message: t('shell.login.passwordRequired') }]}>
            <Input.Password autoComplete="new-password" maxLength={PARENT_PASSWORD_MAX_LENGTH} />
          </Form.Item>
          <Form.Item
            name="confirm"
            label={t('shell.setup.confirmPassword')}
            dependencies={['new_password']}
            rules={[
              { required: true, message: t('shell.login.passwordRequired') },
              ({ getFieldValue }) => ({
                validator: (_, value) => (!value || value === getFieldValue('new_password') ? Promise.resolve() : Promise.reject(new Error(t('shell.setup.mismatch')))),
              }),
            ]}
          >
            <Input.Password autoComplete="new-password" maxLength={PARENT_PASSWORD_MAX_LENGTH} />
          </Form.Item>
          <Button type="primary" htmlType="submit" block loading={submitting}>
            {t('shell.parent.resetSubmit')}
          </Button>
        </Form>
      </Flex>
    </AuthLayout>
  );
}
