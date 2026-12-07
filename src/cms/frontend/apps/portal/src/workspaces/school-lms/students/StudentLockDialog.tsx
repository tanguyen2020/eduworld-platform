// Lock / unlock a student account from "Học sinh theo khối" (F052 T065, F052-AC-33; F016-AC-05/06, F124-AC-05): the
// confirmation names the student and explains the effect, reason required (OpenAPI 3–500, staff-only history — never
// sent to the student, who sees a neutral message), lockTenantUser / unlockTenantUser with one Idempotency-Key per
// confirmation (reused when retried with the same reason). An unlock releases the school's own lock only: 409
// ACCOUNT_LOCK_HELD_BY_SAFETY (Safety Team lock remains) and 409 CONFLICT (another source's lock remains) are explained,
// the account stays locked. Opened from an ActionGate (display only): module identity decides with tenant.user.lock and
// the scope of the school, 403/404 otherwise (AGENTS R1, R7, R20).
import { Alert, App, Button, Form, Input, Modal, Typography } from 'antd';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../../shared/api/middleware/problem';
import { writeErrorKey } from '../common/errors';
import { FIELDS } from '../common/fieldSchemas';
import { useFieldRules } from '../common/ui';
import { useStudentLock, type StudentLockAction } from './useStudentLock';

export interface StudentLockDialogProps {
  action: StudentLockAction;
  student: { student_id: string; display_name: string; username: string };
  open: boolean;
  onClose: () => void;
}

/** i18n key of a failed lock/unlock: the two "still locked" outcomes of an unlock get their own explanation. */
export function lockErrorKey(action: StudentLockAction, error: unknown): string {
  if (error instanceof ApiError && action === 'unlock') {
    if (error.code === 'ACCOUNT_LOCK_HELD_BY_SAFETY') return 'portal.school_lms.studentLock.heldBySafety';
    if (error.code === 'CONFLICT') return 'portal.school_lms.studentLock.heldByOther';
  }
  if (error instanceof ApiError && action === 'lock' && error.code === 'CONFLICT') return 'portal.school_lms.studentLock.notLockable';
  return writeErrorKey(error);
}

export interface StudentLockDialogViewProps extends StudentLockDialogProps {
  /** Confirmation in flight. */
  pending?: boolean;
  /** i18n key of the last failure (lockErrorKey), shown under the form. */
  errorKey?: string | null;
  /** Called with the trimmed reason once the form is valid. */
  onConfirm: (reason: string) => void;
}

const STILL_LOCKED = ['portal.school_lms.studentLock.heldBySafety', 'portal.school_lms.studentLock.heldByOther'];

/** The confirmation itself (no API): used by StudentLockDialog and the Storybook stories. */
export function StudentLockDialogView({ action, student, open, onClose, pending = false, errorKey = null, onConfirm }: StudentLockDialogViewProps) {
  const { t } = useTranslation();
  const [form] = Form.useForm<{ reason: string }>();
  const field = useFieldRules();
  const schema = action === 'lock' ? FIELDS.lockReason : FIELDS.unlockReason;
  const k = (key: string) => `portal.school_lms.studentLock.${action}.${key}`;
  const stillLocked = !!errorKey && STILL_LOCKED.includes(errorKey);
  const confirm = async () => {
    const v = await form.validateFields().catch(() => null);
    if (v) onConfirm(v.reason.trim());
  };
  return (
    <Modal
      open={open}
      title={t(k('title'), { name: student.display_name })}
      onCancel={onClose}
      destroyOnHidden
      footer={[
        <Button key="cancel" onClick={onClose}>
          {t('portal.school_lms.common.cancel')}
        </Button>,
        <Button key="ok" type="primary" danger={action === 'lock'} loading={pending} disabled={stillLocked} onClick={() => void confirm()}>
          {t(k('confirm'))}
        </Button>,
      ]}
    >
      <Form form={form} layout="vertical" preserve={false}>
        <Typography.Paragraph>{t(k('description'), { name: student.display_name, username: student.username })}</Typography.Paragraph>
        {/* the hint stays out of Form.Item extra: it would run under the 0/500 counter of the text area */}
        <Typography.Paragraph type="secondary">{t('portal.school_lms.studentLock.reasonHint')}</Typography.Paragraph>
        <Form.Item name="reason" label={t('portal.school_lms.common.reason')} rules={field.rules(schema, true)}>
          <Input.TextArea autoSize={{ minRows: 2, maxRows: 5 }} {...field.input(schema)} />
        </Form.Item>
      </Form>
      {errorKey ? <Alert type={stillLocked ? 'warning' : 'error'} showIcon role="alert" message={t(errorKey)} /> : null}
    </Modal>
  );
}

export function StudentLockDialog({ action, student, open, onClose }: StudentLockDialogProps) {
  const { t } = useTranslation();
  const { message } = App.useApp();
  const mutation = useStudentLock();
  const close = () => {
    mutation.reset();
    onClose();
  };
  const confirm = async (reason: string) => {
    try {
      await mutation.mutateAsync({ action, studentId: student.student_id, reason });
      message.success(t(`portal.school_lms.studentLock.${action}.done`, { name: student.display_name }));
      close();
    } catch {
      // shown by its code (lockErrorKey); the same reason retried keeps the Idempotency-Key
    }
  };
  return (
    <StudentLockDialogView
      action={action}
      student={student}
      open={open}
      onClose={close}
      pending={mutation.isPending}
      errorKey={mutation.error ? lockErrorKey(action, mutation.error) : null}
      onConfirm={(reason) => void confirm(reason)}
    />
  );
}
