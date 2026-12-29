package command

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
)

// noEvents is a TEST DOUBLE of the event publisher: it drops every event.
type noEvents struct{}

func (noEvents) Publish(context.Context, write.Event) error { return nil }

// F059-AC-16, contract AuditLogEntry.reason: the audit of role.* and user_role.* carries the reason in its own field,
// where the audit screens read it ("Lý do"), not only in the metadata.
func TestRoleAuditsCarryTheReason(t *testing.T) {
	var got []audit.Event
	rec := audit.RecorderFunc(func(_ context.Context, e audit.Event) error { got = append(got, e); return nil })
	ctx, actor := context.Background(), uuid.New()
	if err := (Roles{Events: noEvents{}, Audit: rec}).updated(ctx, write.RoleRow{ID: uuid.New(), Code: "x"}, "updated", nil, nil, actor, "đổi quyền"); err != nil {
		t.Fatal(err)
	}
	if err := (UserRoles{Events: noEvents{}, Audit: rec}).changed(ctx, write.UserRoleRow{ID: uuid.New(), RoleCode: "x"}, "revoked", actor, "hết nhiệm vụ"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Reason != "đổi quyền" || got[1].Reason != "hết nhiệm vụ" {
		t.Fatalf("audit = %+v (want the reasons in Event.Reason)", got)
	}
}
