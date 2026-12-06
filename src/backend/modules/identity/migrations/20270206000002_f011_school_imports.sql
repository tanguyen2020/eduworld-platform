-- F011 T039 (OQ F010-1 [Confirmed — owner 2026-11-20]): asynchronous school import (importSchools 202 + getSchoolImport).
-- One row per CSV upload of platform staff into a target tenant; the file is kept in the private bucket ew-sis-imports
-- (storage_key), the job IDENTITY_SIS_JOBS scans it (clamd), reads it and runs the import (dry run or apply), then
-- stores the counters and the row errors (at most 1000, SchoolImportJob.errors).
--
-- G table (no tenant_id, DATABASE_DESIGN §1): the job belongs to the platform workspace (platform.catalog.write);
-- target_tenant_id says where the schools go. Only the platform role writes it (identity_platform: the API in the
-- platform scope of the staff, the job in the platform scope of job school-import); identity_app has no privilege.
-- Expand only (R12): one new table, soft-delete only (no DELETE/TRUNCATE grant, ADR-0028), view _live for
-- identity_readonly. Applied as identity_migrator.

-- BEGIN entddl
CREATE TABLE platform.school_imports (
  school_import_id uuid NOT NULL,
  created_at timestamptz NOT NULL,
  created_by uuid,
  updated_at timestamptz NOT NULL,
  updated_by uuid,
  deleted_at timestamptz,
  deleted_by uuid,
  delete_reason varchar(64),
  version bigint NOT NULL DEFAULT 1,
  target_tenant_id uuid NOT NULL,
  requested_by uuid NOT NULL,
  storage_key varchar(512) NOT NULL,
  file_sha256 varchar(64) NOT NULL,
  size_bytes bigint NOT NULL,
  dry_run boolean NOT NULL DEFAULT true,
  status varchar(32) NOT NULL DEFAULT 'queued',
  total_rows bigint NOT NULL DEFAULT 0,
  created_rows bigint NOT NULL DEFAULT 0,
  updated_rows bigint NOT NULL DEFAULT 0,
  error_rows bigint NOT NULL DEFAULT 0,
  row_errors jsonb NOT NULL,
  failure_code varchar(64),
  finished_at timestamptz,
  PRIMARY KEY (school_import_id)
);
CREATE INDEX school_imports_tenant_idx ON platform.school_imports (target_tenant_id, created_at) WHERE deleted_at IS NULL;
-- END entddl

ALTER TABLE platform.school_imports
  ADD CONSTRAINT school_imports_status_chk CHECK (status IN ('queued','running','succeeded','failed','cancelled')),
  ADD CONSTRAINT school_imports_size_chk CHECK (size_bytes >= 0),
  ADD CONSTRAINT school_imports_counts_chk CHECK (total_rows >= 0 AND created_rows >= 0 AND updated_rows >= 0 AND error_rows >= 0),
  ADD CONSTRAINT school_imports_errors_size_chk CHECK (octet_length(row_errors::text) <= 1048576),
  ADD CONSTRAINT school_imports_tenant_fk FOREIGN KEY (target_tenant_id) REFERENCES platform.tenants (tenant_id);

REVOKE ALL ON platform.school_imports FROM identity_app, identity_platform;
GRANT SELECT, INSERT, UPDATE ON platform.school_imports TO identity_platform;

CREATE OR REPLACE VIEW platform.school_imports_live WITH (security_barrier = true) AS
  SELECT * FROM platform.school_imports WHERE deleted_at IS NULL;
GRANT SELECT ON platform.school_imports_live TO identity_readonly;
