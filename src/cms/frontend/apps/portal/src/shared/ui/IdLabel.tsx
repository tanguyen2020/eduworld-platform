// Readable fallback for an id the screen has no name for (F143, coordinator review of the F122/F142 screenshots): a
// short label on one line ("Học sinh #a1b2c3") with the full id in a tooltip for support — never a wrapped monospace id
// chip. Screens show the name/nickname first whenever the API gives one (R16: no real student name beyond policy).
import { Tooltip, Typography } from 'antd';
import { useTranslation } from 'react-i18next';

export type IdKind = 'tenant' | 'user' | 'student';

/** Last characters of an id shown to people (6 hex digits are enough to tell rows apart on one screen). */
export const idTail = (id: string): string => id.replace(/-/g, '').slice(-6);

export function IdLabel({ kind, id }: { kind: IdKind; id?: string | null }) {
  const { t } = useTranslation();
  if (!id) return null;
  return (
    <Tooltip title={id}>
      <Typography.Text type="secondary" style={{ whiteSpace: 'nowrap' }} data-testid="id-label">
        {t(`shell.ids.${kind}`, { id: idTail(id) })}
      </Typography.Text>
    </Tooltip>
  );
}
