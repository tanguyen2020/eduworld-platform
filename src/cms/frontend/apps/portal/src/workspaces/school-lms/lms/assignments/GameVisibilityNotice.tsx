// "Học sinh chưa thấy bài trong game vì tính năng đang tắt" (F141-AC-16, AC-17, SCHOOL_LMS §4.6): shown on the
// assignment wizard and the assignment detail while learning.school_assignments_in_game is not on for the working
// tenant (getMyPermissions.feature_flags; a missing key counts as off, like the game). Display only: it never blocks
// creating, editing or publishing; hidden while the permissions load.
import { Alert } from 'antd';
import { useTranslation } from 'react-i18next';
import { usePermissions } from '../../../../permissions/usePermissions';
import { useFeatureFlag } from '../../../../permissions/useFeatureFlag';

const SCHOOL_ASSIGNMENTS_IN_GAME = 'learning.school_assignments_in_game';

export function GameVisibilityNotice() {
  const { t } = useTranslation();
  const { view } = usePermissions();
  const on = useFeatureFlag(SCHOOL_ASSIGNMENTS_IN_GAME);
  if (!view || on === true) return null;
  return <Alert type="warning" showIcon data-testid="game-visibility-notice" message={t('lms.gameVisibility.title')} description={t('lms.gameVisibility.body')} />;
}
