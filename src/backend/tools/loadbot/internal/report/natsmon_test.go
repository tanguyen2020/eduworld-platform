package report

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestPendingWatch(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/jsz" || r.URL.Query().Get("consumers") != "true" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		pending := []string{"3", "40", "0"}[min(int(n.Add(1))-1, 2)]
		_, _ = w.Write([]byte(`{"account_details":[{"stream_detail":[{"name":"OTHER","consumer_detail":[{"name":"persister","num_pending":999}]},
			{"name":"CHAT_MESSAGES","consumer_detail":[{"name":"persister-evt","num_pending":7},
			{"name":"persister","num_pending":` + pending + `,"num_ack_pending":2,"num_redelivered":` + pending + `}]}]}]}`))
	}))
	defer srv.Close()
	ctx := context.Background()
	var w PendingWatch
	for range 3 {
		w.Sample(ctx, srv.Client(), srv.URL, "CHAT_MESSAGES", "persister")
	}
	s := w.Snapshot()
	if s["samples"] != 3 || s["max_pending"] != 40 || s["last_pending"] != 0 || s["max_ack_pending"] != 2 || s["redelivered_during_run"] != -3 {
		t.Fatalf("snapshot %v", s)
	}
	if _, err := Consumer(ctx, srv.Client(), srv.URL, "CHAT_MESSAGES", "missing"); err == nil {
		t.Fatal("missing consumer found")
	}
}
