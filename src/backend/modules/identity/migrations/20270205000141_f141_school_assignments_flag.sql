-- F141 (FR-LMS-014, owner 2026-11-29 [Confirmed]; SCHOOL_LMS §4.6, CONFIG_DEFAULTS learning.school_assignments_in_game):
-- no school is integrated through SIS yet, so the in-game school-assigned work is hidden in every tenant (the two demo
-- schools and the common tenant included) until a System Admin turns it on for a tenant (putFeatureFlag, reason +
-- If-Match + audit feature_flag.updated). The flag row is seeded off because listFeatureFlags reads "no row = on"; the
-- bootstrap and getMyPermissions also default the key to false in code (settings.FeatureDefaults).
--
-- Expand only (R12): one INSERT of a feature flag row (flag_kind feature: no catalog FK), no tenant override, nothing
-- updated or deleted. ON CONFLICT keeps a row created earlier (its value decides). Applied as identity_migrator.

INSERT INTO platform.feature_flags (flag_key, flag_kind, description, default_enabled)
VALUES ('learning.school_assignments_in_game', 'feature',
  'Hiện mục "Nhà trường giao" trong game (F141). Tắt ở mọi tenant cho tới khi trường tích hợp SIS; System Admin bật theo tenant.',
  false)
ON CONFLICT (flag_key) DO NOTHING;
