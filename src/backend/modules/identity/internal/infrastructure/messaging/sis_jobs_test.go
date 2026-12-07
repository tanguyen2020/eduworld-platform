package messaging_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/messaging"
)

// One Nats-Msg-Id per attempt of an import job (live run 2026-12-07: a retry published under the same id was dropped
// by JetStream as a duplicate). A message without attempt (queued before the fix) is attempt 1.
func TestImportMsgIDsPerAttempt(t *testing.T) {
	id := uuid.MustParse("01a2509b-bb05-7b03-92fc-e3a333db502f")
	cases := [][2]string{
		{messaging.SchoolImportMsgID(port.SchoolImportJob{ImportID: id}), "school-import:" + id.String() + ":1"},
		{messaging.SchoolImportMsgID(port.SchoolImportJob{ImportID: id, Attempt: 1}), "school-import:" + id.String() + ":1"},
		{messaging.SchoolImportMsgID(port.SchoolImportJob{ImportID: id, Attempt: 3}), "school-import:" + id.String() + ":3"},
		{messaging.CsvImportMsgID(port.CsvImportJob{ImportID: id}), "import:" + id.String() + ":1"},
		{messaging.CsvImportMsgID(port.CsvImportJob{ImportID: id, Attempt: 2}), "import:" + id.String() + ":2"},
	}
	for _, c := range cases {
		if got, want := c[0], c[1]; got != want {
			t.Errorf("msg id = %q, want %q", got, want)
		}
	}
	if messaging.SchoolImportMsgID(port.SchoolImportJob{ImportID: id, Attempt: 2}) == messaging.SchoolImportMsgID(port.SchoolImportJob{ImportID: id, Attempt: 3}) {
		t.Fatal("two attempts share a message id")
	}
}
