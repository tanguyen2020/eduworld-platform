//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/sis"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
)

// F011 T042 (OQ F011-2): a record hashed with the older key (EW_SIS_ID_HASH_KEY, kid default) still matches after a
// rotation to EW_SIS_ID_HASH_KEYS (new current key first, older key kept): the CSV import of the other school moves
// the link instead of creating a second account, and the new record is stored with the hash and kid of the new key.
func TestSisIDHashKeyRotation(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	a := seedTenant(ctx, t, e.platform, "pgd-rot")
	sa := authztest.Ctx(ctx, authztest.Platform("system_admin"))
	conns := command.SisConnections{UoW: e.uow, Connections: write.SisConnectionRepo{}, Audit: e.deps.Audit}
	connect := func(school string) uuid.UUID {
		t.Helper()
		c, err := conns.Create(sa, uuid.MustParse(a.tenant), "csv_import", "pilot")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conns.SetSchools(sa, c.ID, []uuid.UUID{uuid.MustParse(school)}, "pilot"); err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	c1, c2 := connect(a.school), connect(a.otherSchool)
	oldKey, newKey := "test-only-old-key-2025", "test-only-new-key-2026"
	base := command.SisRun{UoW: e.uow, Savepoints: e.uow, Connections: write.SisConnectionRepo{}, Sync: write.SisSyncRepo{},
		Missing: write.SisSyncRepo{}, Rules: write.SisSyncRepo{}, Transfers: write.SisSyncRepo{}, Students: write.StudentRepo{},
		Events: e.deps.Events, Audit: e.deps.Audit}
	run := func(h command.SisRun, school string, conn uuid.UUID, ext, username string) command.RunImportResult {
		t.Helper()
		files := map[string]string{"students.csv": "student_external_id,school_external_id,student_code,full_name,grade_level,status,login_username,national_student_id\n" +
			ext + ",TH-X,001,Nguyen Xoay,3,active," + username + ",0999 8888 7777\n"}
		res, err := h.Handle(authztest.Ctx(ctx, authztest.Staff(uuid.MustParse(a.tenant), "school_admin")),
			command.RunImportInput{ConnectionID: conn, SchoolID: uuid.MustParse(school), Files: sisFiles(t, files)})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	before := base
	before.IDHashKey = []byte(oldKey)
	if r := run(before, a.school, c1, "HS-R1", "hs.rot"); r.Issues != 0 {
		t.Fatalf("import with the older key = %+v", r)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM sis.synced_students WHERE student_external_id = 'HS-R1'
		AND national_student_id_hash = $1 AND national_student_id_hash_kid = 'default'`, sis.NationalIDHash([]byte(oldKey), "099988887777")); n != 1 {
		t.Fatal("record of the older key: hash and kid default")
	}

	keys, err := sis.IDHashKeysFromEnv("k2026:"+newKey, oldKey)
	if err != nil {
		t.Fatal(err)
	}
	after := base
	after.IDHashKeys = keys
	if r := run(after, a.otherSchool, c2, "HS-R2", "hs.rot.new"); r.Issues != 0 || r.Status != "succeeded" {
		t.Fatalf("import after the rotation = %+v", r)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM identity.users WHERE username = 'hs.rot.new'`); n != 0 {
		t.Fatal("a second account was created after the key rotation")
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM identity.sis_identity_links l JOIN identity.users u ON u.user_id = l.user_id
		WHERE u.username = 'hs.rot' AND l.status = 'active' AND l.student_external_id = 'HS-R2'`); n != 1 {
		t.Fatal("the link did not move to the new source key")
	}
	newHash := sis.NationalIDHash([]byte(newKey), "099988887777")
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM sis.synced_students WHERE student_external_id = 'HS-R2'
		AND national_student_id_hash = $1 AND national_student_id_hash_kid = 'k2026'`, newHash); n != 1 {
		t.Fatal("record after the rotation: hash and kid of the current key")
	}
	var stored string
	if err := e.platform.QueryRowContext(ctx, `SELECT string_agg(national_student_id_hash, ',') FROM sis.synced_students`).Scan(&stored); err != nil ||
		strings.Contains(stored, "099988887777") {
		t.Fatalf("national id stored in clear: %v", err)
	}
}
