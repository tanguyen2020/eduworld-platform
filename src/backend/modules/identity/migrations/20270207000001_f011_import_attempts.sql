-- F011 (fix of the live run 2026-12-07, quickstart §6): attempts of the CSV import jobs csv_import (sis.sis_imports)
-- and school_import (platform.school_imports). Each attempt is its own IDENTITY_SIS_JOBS message (Nats-Msg-Id
-- import:<id>:<attempt>, school-import:<id>:<attempt>), so the retry after a transient failure (clamd, object storage,
-- database) is no longer dropped as a duplicate by JetStream; the handler only processes a message of the attempt
-- stored on the row; the failure of attempt import_job_max_attempts ends the import failed (SIS_INTEGRATION §4.3).
--
-- Expand only (R12): one NOT NULL column with a constant default per table (existing rows = attempt 1, the attempt of
-- the messages already queued); nothing updated or deleted. The _live views are recreated so they show the new column
-- (SELECT * is expanded when the view is created). Applied as identity_migrator.

-- BEGIN entddl
ALTER TABLE sis.sis_imports ADD COLUMN attempt bigint NOT NULL DEFAULT 1;
ALTER TABLE platform.school_imports ADD COLUMN attempt bigint NOT NULL DEFAULT 1;
-- END entddl

ALTER TABLE sis.sis_imports ADD CONSTRAINT sis_imports_attempt_chk CHECK (attempt >= 1);
ALTER TABLE platform.school_imports ADD CONSTRAINT school_imports_attempt_chk CHECK (attempt >= 1);

CREATE OR REPLACE VIEW sis.sis_imports_live WITH (security_barrier = true) AS
  SELECT * FROM sis.sis_imports WHERE deleted_at IS NULL;
GRANT SELECT ON sis.sis_imports_live TO identity_readonly;

CREATE OR REPLACE VIEW platform.school_imports_live WITH (security_barrier = true) AS
  SELECT * FROM platform.school_imports WHERE deleted_at IS NULL;
GRANT SELECT ON platform.school_imports_live TO identity_readonly;
