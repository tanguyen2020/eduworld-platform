// "Đồng bộ SIS/CSV" — the one next action of an empty list whose rows come from SIS/CSV (F143-AC-15, ADR-0060): shown
// only when the SIS sync screen is open to the user (ActionGate covers the permission and a turned-off menu/action),
// path from the catalog. Display only; no data logic.
import { Button } from 'antd';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import { ActionGate } from '../../../permissions/ActionGate';
import { menuByKey } from '../../../permissions/menuRegistry';

export function SisSyncAction() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const path = menuByKey('menu.school_lms.sis_sync')?.path;
  if (!path) return null;
  return (
    <ActionGate actionKey="action.school_lms.sis_sync.view">
      <Button type="primary" onClick={() => navigate(path)}>
        {t('portal.school_lms.students.syncSis')}
      </Button>
    </ActionGate>
  );
}
