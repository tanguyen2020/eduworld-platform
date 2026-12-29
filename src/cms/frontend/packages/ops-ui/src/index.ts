// @eduworld/ops-ui — Admin/Ops design system (ADR-0047). No API calls here (ADMIN_PORTAL §1.1).
export { OpsThemeProvider, useOpsTheme, resolveThemeConfig, DAYJS_LOCALES } from './theme/OpsThemeProvider';
export type { ThemeMode, Density, OpsLocale, OpsThemeState, OpsThemeProviderProps } from './theme/OpsThemeProvider';
export { lightTheme, darkTheme, compactTheme, compactOverrides, authTheme, domainColors, shellMetrics, TOKENS_VERSION } from './theme/antd-theme';
export { useAccentColor, ACCENT_BORDER_WIDTH } from './theme/accent';
export type { Accent } from './theme/accent';
export { DomainTag, domainTokenName } from './components/DomainTag/DomainTag';
export type { DomainKind, DomainTagProps } from './components/DomainTag/DomainTag';
export { openapiRules } from './forms/openapiRules';
export type { OpenapiStringSchema, OpenapiRuleOptions, Translate } from './forms/openapiRules';
export { CharCounter, openapiInputProps } from './forms/CharCounter';
export { RadioGroup } from './forms/RadioGroup';
export { OPS_UI_NS, opsUiResources } from './i18n';
export { SearchSelect } from './select/SearchSelect';
// Page states (F143, DESIGN_SYSTEM §4.3): empty with one next action, load error with retry, skeleton while loading.
export { EmptyState } from './states/EmptyState';
export type { EmptyStateProps } from './states/EmptyState';
export { ErrorState } from './states/ErrorState';
export type { ErrorStateProps } from './states/ErrorState';
export { PageSkeleton } from './states/PageSkeleton';
export type { PageSkeletonProps } from './states/PageSkeleton';
// Section/inline spinner with an accessible name (DESIGN_SYSTEM §4.5): never put aria-label on antd Spin.
export { LoadingStatus } from './states/LoadingStatus';
export type { LoadingStatusProps } from './states/LoadingStatus';
// Page template (F143, DESIGN_SYSTEM §4.3): page header (h1 + description + actions) and the toolbar above a list.
export { PageHeader } from './layout/PageHeader';
export type { PageHeaderProps } from './layout/PageHeader';
export { ListToolbar } from './layout/ListToolbar';
export type { ListToolbarProps } from './layout/ListToolbar';
export type { SearchSelectProps } from './select/SearchSelect';
export { foldVi, nodeText, optionText, viFilterOption } from './select/viSearch';

// Content editing components (F053: editor shell, formulas, bilingual fields, question editor) are exported from
// `@eduworld/ops-ui/content` so that MathJax / MathLive stay in the Content Studio chunk, out of the portal entry.

// Chat safety pieces of the portal (F122, DESIGN_SYSTEM §4.3): SLA deadline, "always on" lock, term tester.
export { SlaBadge } from './chat-safety/SlaBadge';
export type { SlaBadgeProps } from './chat-safety/SlaBadge';
export { AlwaysOnLock } from './chat-safety/AlwaysOnLock';
export type { AlwaysOnLockProps } from './chat-safety/AlwaysOnLock';
export { SensitiveTermTester, highlightParts } from './chat-safety/SensitiveTermTester';
export type { SensitiveTermMatch, SensitiveTermTestOutcome, SensitiveTermTesterProps } from './chat-safety/SensitiveTermTester';
