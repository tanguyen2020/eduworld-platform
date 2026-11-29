package natsx

import (
	"testing"
	"time"
)

// The stream retentions are owned by EVENT_DESIGN §8 and registered in CONFIG_DEFAULTS (event_stream_retention 7 days,
// dlq_stream_retention 30 days, jetstream_duplicate_window 2 minutes). Fix 2026-11-29: DEPLOYMENT §8b said 14 days for
// DLQ_<MODULE>; the owner value 30 days stays in code.
func TestDefaultStreamRetentions(t *testing.T) {
	const day = 24 * time.Hour
	if DefaultEventRetention != 7*day || DefaultDLQRetention != 30*day || DefaultDuplicateWindow != 2*time.Minute {
		t.Fatalf("retentions %v / %v / %v differ from EVENT_DESIGN §8", DefaultEventRetention, DefaultDLQRetention, DefaultDuplicateWindow)
	}
}
