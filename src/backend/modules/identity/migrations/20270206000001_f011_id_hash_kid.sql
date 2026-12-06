-- F011 T042 (OQ F011-2 [Confirmed — owner 2026-11-20]): the national student id hash keys carry a key id
-- (EW_SIS_ID_HASH_KEYS = "kid:secret,…", current key first). A new hash is stored with the kid of its key so a rotation
-- can tell which records still use an older key; matching compares the hashes of every key in effect.
--
-- Expand only (R12): one nullable column (NULL = hashed before key ids, i.e. with EW_SIS_ID_HASH_KEY, kid "default");
-- nothing updated or deleted. The _live view is recreated so it shows the new column (SELECT * is expanded when the view
-- is created). Applied as identity_migrator.

-- BEGIN entddl
ALTER TABLE sis.synced_students ADD COLUMN national_student_id_hash_kid varchar(32);
-- END entddl

CREATE OR REPLACE VIEW sis.synced_students_live WITH (security_barrier = true) AS
  SELECT * FROM sis.synced_students WHERE deleted_at IS NULL;
GRANT SELECT ON sis.synced_students_live TO identity_readonly;
