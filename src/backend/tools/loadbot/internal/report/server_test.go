package report

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const before = `# HELP eduworld_chat_send_latency_seconds x
# TYPE eduworld_chat_send_latency_seconds histogram
eduworld_chat_send_latency_seconds_bucket{le="0.05"} 10
eduworld_chat_send_latency_seconds_bucket{le="0.1"} 10
eduworld_chat_send_latency_seconds_bucket{le="+Inf"} 10
eduworld_chat_send_latency_seconds_sum 0.2
eduworld_chat_send_latency_seconds_count 10
eduworld_other_bucket{le="1"} 5
`

const after = `eduworld_chat_send_latency_seconds_bucket{le="0.05"} 60
eduworld_chat_send_latency_seconds_bucket{le="0.1"} 105
eduworld_chat_send_latency_seconds_bucket{le="+Inf"} 110
eduworld_chat_send_latency_seconds_count 110
eduworld_chat_persist_lag_seconds_bucket{module="chat",le="0.1"} 3
eduworld_chat_persist_lag_seconds_bucket{module="chat",le="+Inf"} 4
eduworld_chat_persist_lag_seconds_bucket{module="other",le="0.1"} 1
eduworld_chat_persist_lag_seconds_bucket{module="other",le="+Inf"} 1
eduworld_chat_persist_lag_seconds_count 5
`

// Server histograms are differenced between two scrapes and summed over label sets; quantiles interpolate inside the
// bucket and stop at the last finite bound.
func TestServerQuantiles(t *testing.T) {
	names := []string{"eduworld_chat_send_latency_seconds", "eduworld_chat_persist_lag_seconds"}
	b, err := ParseHistograms(strings.NewReader(before), names)
	if err != nil {
		t.Fatal(err)
	}
	a, err := ParseHistograms(strings.NewReader(after), names)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := b["eduworld_other"]; ok {
		t.Fatal("unrequested histogram parsed")
	}
	q := ServerQuantiles(b, a)
	s := q["eduworld_chat_send_latency_seconds"]
	// 100 new observations: 50 ≤ 50 ms, 45 in (50, 100] ms, 5 above.
	if s.Count != 100 || s.P50 != 50 || s.P95 < 99 || s.P95 > 100.1 || s.P99 != 100 {
		t.Fatalf("send %+v", s)
	}
	if p := q["eduworld_chat_persist_lag_seconds"]; p.Count != 5 || p.P50 <= 0 || p.P50 > 100 {
		t.Fatalf("persist %+v", p)
	}
	if (Hist{}).Quantile(.95) != 0 {
		t.Fatal("empty histogram")
	}
	m := Merge(a, b)
	if got := m["eduworld_chat_send_latency_seconds"].Count; got != 120 {
		t.Fatalf("merge count %v", got)
	}
}

func TestScrapeHistograms(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(after)) }))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	h, err := ScrapeHistograms(ctx, srv.Client(), srv.URL, []string{"eduworld_chat_send_latency_seconds"})
	if err != nil || h["eduworld_chat_send_latency_seconds"].Count != 110 {
		t.Fatalf("scrape %v %v", h, err)
	}
	m := New("chat")
	m.Sample("chat_delivery", 30*time.Millisecond)
	m.Count("chat_history_missing", 0)
	m.SetExtra("integrity", map[string]int{"missed": 0})
	s := m.Summary(time.Now(), time.Now())
	if s.Latencies["chat_delivery"].Count != 1 || s.Extra["integrity"] == nil {
		t.Fatalf("summary %+v", s)
	}
}
