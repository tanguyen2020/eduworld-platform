package outbox

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// eventScope (consumer transaction, Replay): EventScope for a tenant event, the platform scope of the consumer for a
// platform event when Platform is set, and for every event of a cross-tenant sink (PlatformTx — identity.audit_sink,
// fix 2026-11-29: tenant audit entries were dead-lettered under the <module>_app role).
func TestEventScope(t *testing.T) {
	tenant := uuid.New()
	s, err := eventScope(ConsumerOptions{Name: "learning.projection_identity"}, &tenant)
	if id, single := s.SessionTenantID(); err != nil || !single || id != tenant {
		t.Fatalf("tenant event: %v %v %v", id, single, err)
	}
	if _, err := eventScope(ConsumerOptions{Name: "learning.projection_identity"}, nil); !errors.Is(err, errPlatformToTenant) {
		t.Fatalf("platform event to a tenant consumer: %v", err)
	}
	for _, o := range []ConsumerOptions{{Name: "identity.audit_sink", Platform: true}, {Name: "identity.audit_sink", Platform: true, PlatformTx: true}} {
		s, err := eventScope(o, nil)
		if _, single := s.SessionTenantID(); err != nil || single {
			t.Fatalf("platform event %+v: %v %v", o, single, err)
		}
	}
	s, err = eventScope(ConsumerOptions{Name: "identity.audit_sink", Platform: true, PlatformTx: true}, &tenant)
	if _, single := s.SessionTenantID(); err != nil || single {
		t.Fatalf("tenant event of a PlatformTx sink must run in the platform scope: %v %v", single, err)
	}
}
