package chatjoin

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// F090 T043 follow-up (REALTIME_ARCHITECTURE §5.0.1, §9) [Confirmed — owner "chốt hết", 2026-12-08]: a chat topic saved
// in the resume meta comes back only while its channel is open, recorded under the connection's tenant and lists the
// student; a channel the index does not know is kept when it was granted by a module reply (club, direct, world) and
// dropped when it was auto-joined from the index (a gameplay channel that can no longer be verified).
func TestKeepOnResume(t *testing.T) {
	members := func(ids ...uuid.UUID) string {
		b, _ := json.Marshal(ids)
		return string(b)
	}
	other := uuid.MustParse("0193a5f4-6c1e-7b2a-9d1f-000000000002")
	cases := []struct {
		name string
		f    channelFields
		auto bool
		want bool
	}{
		{"open, member", channelFields{tenant.String(), "0", members(an, binh)}, true, true},
		{"open, member, joined by a reply", channelFields{tenant.String(), "0", members(an)}, false, true},
		{"closed while away", channelFields{tenant.String(), "1", "[]"}, true, false},
		{"closed, joined by a reply", channelFields{tenant.String(), "1", "[]"}, false, false},
		{"member removed", channelFields{tenant.String(), "0", members(binh)}, true, false},
		{"other tenant", channelFields{other.String(), "0", members(an)}, true, false},
		{"members unreadable", channelFields{tenant.String(), "0", "not json"}, true, false},
		{"unknown to the index, auto-joined", channelFields{}, true, false},
		{"unknown to the index, granted by a reply", channelFields{}, false, true},
	}
	for _, c := range cases {
		if got := keepOnResume(tenant, an, c.f, c.auto); got != c.want {
			t.Errorf("%s: keep = %v, want %v", c.name, got, c.want)
		}
	}
}
