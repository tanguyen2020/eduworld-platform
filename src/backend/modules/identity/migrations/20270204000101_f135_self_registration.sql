-- F135 T007 — student self-registration in the game into the common tenant (specs/135-game-self-registration: data-model §1;
-- ACCOUNT_PROVISIONING §3.5; DATABASE_DESIGN §2.2; ADR-0104, ADR-0028, ADR-0041, ADR-0089). Applied by `migrate --module=identity`
-- as identity_migrator. Expand only (R12): four new tables, one new nullable column identity.users.account_source with a
-- backfill of the existing common-tenant students (platform_common), and a wider CHECK of identity.email_deliveries.template_code
-- (+ the two parent templates); nothing dropped or deleted. No raw IP, user agent, birth date or email in clear text: device
-- ids, usernames and parent emails are HMACs, the parent email and the birth date are column-encrypted by the application,
-- recovery codes are argon2id hashes and link tokens SHA-256 (R14, R23, NFR-PRIV-001).

-- BEGIN entddl
CREATE TABLE identity.parent_link_tokens (
  parent_link_token_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  created_at timestamptz NOT NULL,
  created_by uuid,
  updated_at timestamptz NOT NULL,
  updated_by uuid,
  deleted_at timestamptz,
  deleted_by uuid,
  delete_reason varchar(64),
  version bigint NOT NULL DEFAULT 1,
  user_id uuid NOT NULL,
  kind varchar(24) NOT NULL,
  token_hash varchar(64) NOT NULL,
  expires_at timestamptz NOT NULL,
  used_at timestamptz,
  PRIMARY KEY (parent_link_token_id)
);
CREATE UNIQUE INDEX parent_link_tokens_active_uq ON identity.parent_link_tokens (user_id, kind) WHERE used_at IS NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX parent_link_tokens_hash_uq ON identity.parent_link_tokens (token_hash);

CREATE TABLE identity.recovery_attempts (
  recovery_attempt_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  created_at timestamptz NOT NULL,
  created_by uuid,
  username_norm_hash varchar(64),
  device_id_hash varchar(64),
  attempted_at timestamptz NOT NULL,
  kind varchar(16) NOT NULL,
  result varchar(16) NOT NULL,
  PRIMARY KEY (recovery_attempt_id)
);
CREATE INDEX recovery_attempts_device_idx ON identity.recovery_attempts (device_id_hash, attempted_at);
CREATE INDEX recovery_attempts_username_idx ON identity.recovery_attempts (username_norm_hash, attempted_at);

CREATE TABLE identity.recovery_codes (
  recovery_code_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  created_at timestamptz NOT NULL,
  created_by uuid,
  updated_at timestamptz NOT NULL,
  updated_by uuid,
  deleted_at timestamptz,
  deleted_by uuid,
  delete_reason varchar(64),
  version bigint NOT NULL DEFAULT 1,
  user_id uuid NOT NULL,
  code_hash varchar(128) NOT NULL,
  used_at timestamptz,
  revoked_at timestamptz,
  revoke_reason varchar(32),
  PRIMARY KEY (recovery_code_id)
);
CREATE UNIQUE INDEX recovery_codes_active_uq ON identity.recovery_codes (user_id) WHERE used_at IS NULL AND revoked_at IS NULL AND deleted_at IS NULL;

CREATE TABLE identity.self_registrations (
  self_registration_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  created_at timestamptz NOT NULL,
  created_by uuid,
  updated_at timestamptz NOT NULL,
  updated_by uuid,
  deleted_at timestamptz,
  deleted_by uuid,
  delete_reason varchar(64),
  version bigint NOT NULL DEFAULT 1,
  user_id uuid NOT NULL,
  terms_version varchar(32) NOT NULL,
  terms_locale varchar(8) NOT NULL,
  consented_at timestamptz NOT NULL,
  device_id_hash varchar(64) NOT NULL,
  device_hash_key_version smallint NOT NULL,
  platform varchar(16) NOT NULL,
  client_version varchar(32) NOT NULL,
  parent_email_enc bytea,
  parent_email_hash varchar(64),
  parent_email_confirmed_at timestamptz,
  PRIMARY KEY (self_registration_id)
);
CREATE INDEX self_registrations_created_idx ON identity.self_registrations (created_at);
CREATE INDEX self_registrations_device_idx ON identity.self_registrations (device_id_hash, created_at);
CREATE INDEX self_registrations_email_idx ON identity.self_registrations (parent_email_hash) WHERE parent_email_hash IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX self_registrations_user_uq ON identity.self_registrations (user_id) WHERE deleted_at IS NULL;
ALTER TABLE identity.users ADD COLUMN account_source varchar(24);
-- END entddl

-- ---------- CHECKs, FKs, defaults (data-model §1) ----------
ALTER TABLE identity.self_registrations
  ALTER COLUMN created_at SET DEFAULT now(), ALTER COLUMN updated_at SET DEFAULT now(),
  ADD CONSTRAINT self_registrations_platform_chk CHECK (platform IN ('android','ios','web','macos','linux')),
  ADD CONSTRAINT self_registrations_locale_chk CHECK (terms_locale IN ('vi','en')),
  ADD CONSTRAINT self_registrations_hash_chk CHECK (device_id_hash ~ '^[0-9a-f]{64}$'),
  ADD CONSTRAINT self_registrations_email_chk CHECK ((parent_email_enc IS NULL) = (parent_email_hash IS NULL)),
  ADD CONSTRAINT self_registrations_email_size_chk CHECK (parent_email_enc IS NULL OR octet_length(parent_email_enc) <= 512),
  ADD CONSTRAINT self_registrations_user_fk FOREIGN KEY (user_id) REFERENCES identity.users (user_id),
  ADD CONSTRAINT self_registrations_tenant_fk FOREIGN KEY (tenant_id) REFERENCES platform.tenants (tenant_id);

ALTER TABLE identity.recovery_codes
  ALTER COLUMN created_at SET DEFAULT now(), ALTER COLUMN updated_at SET DEFAULT now(),
  ADD CONSTRAINT recovery_codes_reason_chk CHECK (revoke_reason IS NULL OR revoke_reason IN ('used','rotated','admin_reset','anonymized')),
  ADD CONSTRAINT recovery_codes_user_fk FOREIGN KEY (user_id) REFERENCES identity.users (user_id),
  ADD CONSTRAINT recovery_codes_tenant_fk FOREIGN KEY (tenant_id) REFERENCES platform.tenants (tenant_id);

ALTER TABLE identity.recovery_attempts
  ALTER COLUMN created_at SET DEFAULT now(),
  ADD CONSTRAINT recovery_attempts_kind_chk CHECK (kind IN ('code','parent_link')),
  ADD CONSTRAINT recovery_attempts_result_chk CHECK (result IN ('ok','invalid','limited')),
  ADD CONSTRAINT recovery_attempts_tenant_fk FOREIGN KEY (tenant_id) REFERENCES platform.tenants (tenant_id);

ALTER TABLE identity.parent_link_tokens
  ALTER COLUMN created_at SET DEFAULT now(), ALTER COLUMN updated_at SET DEFAULT now(),
  ADD CONSTRAINT parent_link_tokens_kind_chk CHECK (kind IN ('email_confirm','password_reset')),
  ADD CONSTRAINT parent_link_tokens_hash_chk CHECK (token_hash ~ '^[0-9a-f]{64}$'),
  ADD CONSTRAINT parent_link_tokens_user_fk FOREIGN KEY (user_id) REFERENCES identity.users (user_id),
  ADD CONSTRAINT parent_link_tokens_tenant_fk FOREIGN KEY (tenant_id) REFERENCES platform.tenants (tenant_id);

-- A self-registered student has no name (ADR-0104: display_name NULL) — wider CHECK, existing rows unchanged.
ALTER TABLE identity.users DROP CONSTRAINT users_display_name_chk;
ALTER TABLE identity.users ADD CONSTRAINT users_display_name_chk
  CHECK (status = 'anonymized' OR display_name IS NOT NULL OR account_source = 'self_registration');
ALTER TABLE identity.users
  ADD CONSTRAINT users_account_source_chk CHECK (account_source IS NULL OR account_source IN ('platform_common','self_registration','sis','manual'));

-- The platform switch self_registration_enabled (key self_registration) — wider CHECK, existing rows unchanged.
ALTER TABLE platform.platform_settings DROP CONSTRAINT platform_settings_key_check;
ALTER TABLE platform.platform_settings ADD CONSTRAINT platform_settings_key_check
  CHECK (key IN ('student_cleanup', 'chat_retention', 'platform_curfew', 'self_registration'));

-- The two parent templates of the email queue (F124) — wider CHECK, existing rows unchanged.
ALTER TABLE identity.email_deliveries DROP CONSTRAINT email_deliveries_template_chk;
ALTER TABLE identity.email_deliveries ADD CONSTRAINT email_deliveries_template_chk CHECK (template_code IN ('school_safety_notification',
  'school_safety_reminder','moderation_oncall_page','break_glass_request','parent_email_confirm','parent_password_reset'));

-- ---------- Backfill (expand): students of the common tenant created by the System Admin (createCommonTenantStudents) ----------
-- identity.users and platform.tenants are global (no RLS); SIS/manual accounts stay NULL (derived from the identity links).
UPDATE identity.users u SET account_source = 'platform_common'
FROM platform.tenants t
WHERE t.tenant_type = 'common' AND t.deleted_at IS NULL AND u.primary_tenant_id = t.tenant_id AND u.user_type = 'student'
  AND u.account_source IS NULL;

-- ---------- RLS (FORCE): tenant condition only (ADR-0089 §1); identity_platform (BYPASSRLS) runs the jobs and anonymization ----------
ALTER TABLE identity.self_registrations ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.self_registrations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON identity.self_registrations FOR SELECT USING (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_insert ON identity.self_registrations FOR INSERT WITH CHECK (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_update ON identity.self_registrations FOR UPDATE USING (tenant_id = infra.current_tenant_id())
  WITH CHECK (tenant_id = infra.current_tenant_id());
ALTER TABLE identity.recovery_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.recovery_codes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON identity.recovery_codes FOR SELECT USING (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_insert ON identity.recovery_codes FOR INSERT WITH CHECK (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_update ON identity.recovery_codes FOR UPDATE USING (tenant_id = infra.current_tenant_id())
  WITH CHECK (tenant_id = infra.current_tenant_id());
ALTER TABLE identity.recovery_attempts ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.recovery_attempts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON identity.recovery_attempts FOR SELECT USING (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_insert ON identity.recovery_attempts FOR INSERT WITH CHECK (tenant_id = infra.current_tenant_id());
ALTER TABLE identity.parent_link_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.parent_link_tokens FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON identity.parent_link_tokens FOR SELECT USING (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_insert ON identity.parent_link_tokens FOR INSERT WITH CHECK (tenant_id = infra.current_tenant_id());
CREATE POLICY tenant_update ON identity.parent_link_tokens FOR UPDATE USING (tenant_id = infra.current_tenant_id())
  WITH CHECK (tenant_id = infra.current_tenant_id());

-- ---------- Soft-delete only (R21): no DELETE/TRUNCATE; recovery attempts are append-only for the app role ----------
REVOKE DELETE, TRUNCATE ON identity.self_registrations, identity.recovery_codes, identity.recovery_attempts,
  identity.parent_link_tokens FROM identity_app, identity_platform;
REVOKE UPDATE ON identity.recovery_attempts FROM identity_app;

-- ---------- _live views (identity_readonly): no hash, no encrypted value ----------
CREATE OR REPLACE VIEW identity.self_registrations_live WITH (security_barrier = true) AS
  SELECT self_registration_id, tenant_id, user_id, terms_version, terms_locale, consented_at, platform, client_version,
    parent_email_confirmed_at, created_at FROM identity.self_registrations WHERE deleted_at IS NULL;
CREATE OR REPLACE VIEW identity.recovery_codes_live WITH (security_barrier = true) AS
  SELECT recovery_code_id, tenant_id, user_id, created_at, used_at, revoked_at, revoke_reason FROM identity.recovery_codes
  WHERE deleted_at IS NULL;
CREATE OR REPLACE VIEW identity.parent_link_tokens_live WITH (security_barrier = true) AS
  SELECT parent_link_token_id, tenant_id, user_id, kind, expires_at, used_at, created_at FROM identity.parent_link_tokens
  WHERE deleted_at IS NULL;
GRANT SELECT ON identity.self_registrations_live, identity.recovery_codes_live, identity.parent_link_tokens_live TO identity_readonly;
