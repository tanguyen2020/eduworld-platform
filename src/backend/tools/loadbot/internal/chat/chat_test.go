package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/fakert"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/wsclient"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/loadbot/internal/report"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/loadbot/internal/restcall"
)

func TestPickChannelAndSend(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"channel_id":"c0","sendable_kinds":["quick"]},{"channel_id":"c1","sendable_kinds":["quick","text"]}]}`))
	}))
	defer api.Close()
	m := report.New("chat")
	rc := &restcall.Client{HTTP: api.Client(), BaseURL: api.URL, Token: "t", TenantID: "x", Metrics: m}
	ch, err := PickChannel(context.Background(), rc)
	if err != nil || ch != "c1" {
		t.Fatalf("channel %q %v", ch, err)
	}
	srv := fakert.New("tk") // test stand-in of the gateway; every other message fails as NATS down would
	n := 0
	srv.SetReply(func(in fakert.In) []fakert.Out {
		n++
		if n%2 == 0 {
			return []fakert.Out{{Type: "system.command.failed", Ref: in.ID, Payload: map[string]any{"code": "CHAT_TEMPORARILY_UNAVAILABLE"}}}
		}
		return fakert.Ack(in)
	})
	defer srv.Close()
	c, err := wsclient.Dial(context.Background(), srv.URL(), "tk")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
	defer cancel()
	_ = Send(ctx, c, m, ch, 100*time.Millisecond, rand.New(rand.NewPCG(1, 2)), Options{})
	s := m.Summary(time.Now(), time.Now())
	if s.Counts["ws_chat_send_acked"] < 2 || s.Counts["error_chat_CHAT_TEMPORARILY_UNAVAILABLE"] < 1 {
		t.Fatalf("counts %v", s.Counts)
	}
	for _, e := range srv.Received() {
		var p map[string]any
		_ = json.Unmarshal(e.Payload, &p)
		if e.Type != "chat.message.send" {
			continue
		}
		if p["channel_id"] != "c1" || p["kind"] != "text" || p["client_message_id"] == "" || p["body"] == "" {
			t.Fatalf("payload %v", p)
		}
	}
}

// The tracker turns acks + arrivals into delivery samples whatever their order, never times the sender's own copy, and
// counts the TC-PERF-011 violations: a seq acked for two messages, a member that skipped a seq, a duplicate delivery.
func TestTracker(t *testing.T) {
	m := report.New("chat_burst")
	tr := NewTracker(m)
	t0 := time.Now()
	tr.Acked("ch", "m1", 1, "allowed", t0)
	tr.Received("bob", "ann", "ch", "m1", 1, t0.Add(40*time.Millisecond))
	tr.Received("ann", "ann", "ch", "m1", 1, t0.Add(10*time.Millisecond)) // own copy: integrity only
	tr.Received("bob", "ann", "ch", "m2", 2, t0.Add(90*time.Millisecond)) // before its ack
	tr.Acked("ch", "m2", 2, "allowed", t0.Add(20*time.Millisecond))
	tr.Acked("ch", "m3", 3, "allowed", t0)
	tr.Acked("ch", "m4", 4, "allowed", t0)
	tr.Received("bob", "ann", "ch", "m4", 4, t0.Add(time.Second)) // bob skipped 3
	tr.Received("bob", "ann", "ch", "m4", 4, t0.Add(time.Second)) // and got 4 twice
	tr.Acked("ch", "mX", 4, "allowed", t0)                        // a second message with seq 4
	tr.Acked("ch", "m5", 5, "held", t0)                           // hold_for_review: only the sender gets it
	tr.Acked("ch", "m6", 6, "allowed", t0)
	tr.Received("bob", "ann", "ch", "m6", 6, t0.Add(time.Second)) // bob never gets 5: not missed
	in := tr.Integrity()
	if in.Acked != 6 || in.Held != 1 || in.DuplicateSeqAcks != 1 || in.Missed != 1 || in.DuplicateDelivery != 1 || in.Deliveries != 6 {
		t.Fatalf("integrity %+v", in)
	}
	d := m.Summary(t0, time.Now()).Latencies["chat_delivery"]
	if d.Count != 5 || d.P50 < 39 || d.P50 > 1001 {
		t.Fatalf("delivery %+v", d)
	}
	if got := tr.AckedSeqs("ch"); fmt.Sprint(got) != "[1 2 3 4 6]" || fmt.Sprint(tr.Channels()) != "[ch]" {
		t.Fatalf("acked %v channels %v", got, tr.Channels())
	}
}

// Join, watch, typing and receipts against the gateway stand-in (no rule of the real gateway is implemented there):
// two bots in one channel, every ack carries message_id/seq and the fake fans chat.message.created out to both.
func TestJoinWatchSend(t *testing.T) {
	srv := fakert.New("tk")
	var seq atomic.Int64
	srv.SetReply(func(in fakert.In) []fakert.Out {
		switch in.Type {
		case "chat.message.send":
			s := seq.Add(1)
			id := "m" + strconv.FormatInt(s, 10)
			go srv.Push(fakert.Out{Type: "chat.message.created", Payload: map[string]any{"message_id": id, "channel_id": "c1", "seq": s,
				"sender": map[string]any{"user_id": "ann"}, "kind": "text"}})
			return []fakert.Out{{Type: "system.command.acked", Ref: in.ID, Payload: map[string]any{"result": map[string]any{
				"message_id": id, "channel_id": "c1", "seq": s}}}}
		case "chat.typing.start", "chat.receipt.read":
			return nil
		}
		return fakert.Ack(in)
	})
	defer srv.Close()
	m := report.New("chat")
	tr := NewTracker(m)
	ctx := context.Background()
	ann, err := wsclient.Dial(ctx, srv.URL(), "tk")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ann.Close() }()
	bob, err := wsclient.Dial(ctx, srv.URL(), "tk")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = bob.Close() }()
	for _, c := range []*wsclient.Conn{ann, bob} {
		if err := Join(ctx, c, m, "c1"); err != nil {
			t.Fatal(err)
		}
	}
	wa, wb := Watch(ann, tr, "ann"), Watch(bob, tr, "bob")
	sctx, cancel := context.WithTimeout(ctx, 700*time.Millisecond)
	defer cancel()
	_ = Send(sctx, ann, m, "c1", 100*time.Millisecond, rand.New(rand.NewPCG(3, 4)), Options{Tracker: tr, Typing: true, Watcher: wa})
	time.Sleep(100 * time.Millisecond)
	in := tr.Integrity()
	if in.Acked < 3 || in.DuplicateSeqAcks != 0 || in.Missed != 0 || in.DuplicateDelivery != 0 || wb.Latest() < int64(in.Acked) {
		t.Fatalf("integrity %+v, bob latest %d", in, wb.Latest())
	}
	s := m.Summary(time.Now(), time.Now())
	if s.Counts["ws_chat_join_acked"] != 2 || s.Counts["ws_chat_typing_sent"] < 3 || s.Counts["ws_chat_receipt_read_sent"] < 1 ||
		s.Latencies["chat_delivery"].Count < 3 {
		t.Fatalf("counts %v latencies %v", s.Counts, s.Latencies)
	}
}

// The history check pages after_seq and finds what is missing or doubled.
func TestVerifyHistory(t *testing.T) {
	stored := []int64{4, 5, 6, 6, 8, 9, 10}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		after, _ := strconv.ParseInt(r.URL.Query().Get("after_seq"), 10, 64)
		var page []map[string]any
		for _, s := range stored {
			if s > after && len(page) < 3 {
				page = append(page, map[string]any{"seq": s})
			}
		}
		more := len(page) == 3
		_ = json.NewEncoder(w).Encode(map[string]any{"data": page, "page": map[string]any{"has_more": more, "limit": 3}})
	}))
	defer api.Close()
	rc := &restcall.Client{HTTP: api.Client(), BaseURL: api.URL, Token: "t", TenantID: "x"}
	hc, err := VerifyHistory(context.Background(), rc, "c1", []int64{5, 6, 7, 8, 9, 10})
	if err != nil {
		t.Fatal(err)
	}
	if hc.Missing != 1 || hc.Duplicate != 1 || hc.Messages != 6 {
		t.Fatalf("history %+v", hc)
	}
}
