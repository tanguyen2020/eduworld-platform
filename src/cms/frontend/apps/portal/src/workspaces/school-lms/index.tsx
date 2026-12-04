// Workspace school_lms (C. School & Learning Management) — lazy chunk (F050-AC-02, F051-AC-10). Menus, paths and permissions come from the
// generated catalog (ADR-0090); this file only attaches a screen to each menu key. Later features replace
// `placeholderScreen` with their screen; a menu added to the catalog without a screen fails to compile (F051-AC-34).
// F052 (school administration): schools, students by grade (catalog key menu.school_lms.students until WP-I1), sis_sync, student_activity, access_control, settings, audit_logs;
// F054: trash (Thùng rác of the tenant); F055 (LMS): assignments, game_activities (courses, learning paths, schedules and
// study groups were removed by ADR-0095);
// F056 (School Learning Dashboard and reports): school_dashboard, results, reports.
// F122 (chat safety of the school): safety_notifications, chat_safety (school chat policy, tenant categories), clubs.
// F081: school_events (school events from an assigned template, their progress).
// F108 (US3): challenges — grade challenges / school tournaments from assigned templates (backend F107).
// F134 (US3): installers — "Tải bộ cài" (Android APK/MDM kits of the school, link to the Web client, device.cfg guide).
import { lazy } from 'react';
import { SchoolHome } from './home/SchoolHome';
import { WorkspaceRoutes, type MenuScreens } from '../../permissions/RequirePermission';
import { AuditScreen } from './audit/AuditScreen';
import { ChallengesScreen } from './challenges/routes';
import { ReportsScreen } from './dashboard/reports/ReportsScreen';
import { ResultsScreen } from './dashboard/results/ResultsScreen';
import { SchoolDashboardScreen } from './dashboard/SchoolDashboardScreen';
import { AssignmentsScreen } from './lms/assignments/AssignmentsScreen';
import { GameActivitiesScreen } from './lms/game-activities/GameActivitiesScreen';
import { SchoolsScreen } from './schools/SchoolsScreen';
import { SettingsScreen } from './settings/SettingsScreen';
import { SisScreen } from './sis/SisScreen';
import { StudentActivityScreen } from './students/StudentActivityScreen';
import { StudentsScreen } from './students/StudentsScreen';
import { TenantTrashPage } from './trash/TenantTrashPage';
import { AccessControlScreen } from './users/AccessControlScreen';

// F122 screens load on first use (own chunk): the school workspace chunk does not grow for users who never open them.
const ChatSafetyScreen = lazy(() => import('./safety/ChatSafetyScreen').then((m) => ({ default: m.ChatSafetyScreen })));
const ClubsScreen = lazy(() => import('./safety/ClubsScreen').then((m) => ({ default: m.ClubsScreen })));
const SafetyNotificationsScreen = lazy(() => import('./safety/SafetyNotificationsScreen').then((m) => ({ default: m.SafetyNotificationsScreen })));
// F081 screen loads on first use (own chunk), like the F122 screens.
const SchoolEventsScreen = lazy(() => import('./school-events/SchoolEventsScreen').then((m) => ({ default: m.SchoolEventsScreen })));
// F134 screen loads on first use (own chunk), like the F122/F081 screens.
const InstallerListPage = lazy(() => import('./installers/InstallerListPage').then((m) => ({ default: m.InstallerListPage })));

export const screens = {
  'menu.school_lms.schools': SchoolsScreen,
  'menu.school_lms.students': StudentsScreen, // "Học sinh theo khối" (ADR-0095; key renamed menu.school_lms.students by WP-I1)
  'menu.school_lms.sis_sync': SisScreen,
  'menu.school_lms.assignments': AssignmentsScreen, // F055 US1, US2, US5
  'menu.school_lms.game_activities': GameActivitiesScreen, // F055-AC-22
  'menu.school_lms.challenges': ChallengesScreen, // F108 US3 (thử thách khối / giải trường)
  'menu.school_lms.clubs': ClubsScreen, // F122 US9
  'menu.school_lms.school_events': SchoolEventsScreen, // F081 US1–US4
  'menu.school_lms.school_dashboard': SchoolDashboardScreen, // F056 US1, US2, US6
  'menu.school_lms.results': ResultsScreen, // F056 US3
  'menu.school_lms.reports': ReportsScreen, // F056 US4, US5
  'menu.school_lms.safety_notifications': SafetyNotificationsScreen, // F122 US7
  'menu.school_lms.chat_safety': ChatSafetyScreen, // F122 US6, US8
  'menu.school_lms.student_activity': StudentActivityScreen,
  'menu.school_lms.access_control': AccessControlScreen,
  'menu.school_lms.installers': InstallerListPage, // F134 US3
  'menu.school_lms.settings': SettingsScreen,
  'menu.school_lms.trash': TenantTrashPage, // F054 US5
  'menu.school_lms.audit_logs': AuditScreen,
} satisfies MenuScreens<'school_lms'>;

export default function SchoolLmsWorkspace() {
  return <WorkspaceRoutes workspace="school_lms" screens={screens} home={SchoolHome} />;
}
