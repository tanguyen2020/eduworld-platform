package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/fakert"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/loadbot/internal/report"
)

func TestRoleSharesFollowTheMix(t *testing.T) {
	n := 1000
	got := map[string]int{}
	for i := 0; i < n; i++ {
		got[roleOf(i, n, presets["ccu"])]++
	}
	if got["hub"] != 700 || got["match"] != 200 || got["learning"] != 100 {
		t.Fatalf("roles %v, want 70/20/10 (TC-PERF-014)", got)
	}
}

func TestParse(t *testing.T) {
	if _, err := parse([]string{"-base-url", "http://x", "-mix", "hub=0.5,match=0.2"}); err == nil {
		t.Fatal("mix not summing to 1 accepted")
	}
	if _, err := parse([]string{"-base-url", "http://x", "-scenario", "nope"}); err == nil {
		t.Fatal("unknown scenario accepted")
	}
	c, err := parse([]string{"-base-url", "http://x", "-scenario", "chat_burst"})
	if err != nil || c.ChatInterval != time.Second {
		t.Fatalf("%+v %v", c, err)
	}
}

// End to end against TEST STAND-INS (fake public API + fake gateway, AGENTS R17): two bots log in through one
// LOGIN_QUEUE_BUSY, connect and stay connected in scenario login; the summary counts them.
func TestRunLoginScenarioAgainstStandIns(t *testing.T) {
	rt := fakert.New("tk")
	defer rt.Close()
	var busy atomic.Bool
	busy.Store(true)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/auth/game/login":
			if busy.CompareAndSwap(true, false) {
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"code":"LOGIN_QUEUE_BUSY"}`))
				return
			}
			_, _ = w.Write([]byte(`{"tokens":{"access_token":"tok"},"bootstrap":{"tenant_id":"t1","student":{"grade_level":3}}}`))
		case r.URL.Path == "/api/v1/game/sessions":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"game_session_id":"g1"}`))
		case strings.HasSuffix(r.URL.Path, "/realtime-tickets"):
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"ticket":"tk","url":"` + rt.URL() + `"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer api.Close()
	dir := t.TempDir()
	botsFile := filepath.Join(dir, "bots.json")
	_ = os.WriteFile(botsFile, []byte(`[{"username":"a","device_id":"d1"},{"username":"b","device_id":"d2"}]`), 0o600)
	summary := filepath.Join(dir, "summary.json")
	c, err := parse([]string{"-base-url", api.URL + "/api/v1", "-bots", botsFile, "-scenario", "login", "-ramp", "10ms",
		"-duration", "3s", "-admin", "127.0.0.1:0", "-summary", summary})
	if err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), c, "secret"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(summary)
	var s report.Summary
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if s.Counts["login_ok"] != 2 || s.Counts["login_queue_busy"] != 1 {
		t.Fatalf("counts %v", s.Counts)
	}
	if strings.Contains(string(b), "secret") || strings.Contains(string(b), "tok") {
		t.Fatal("summary leaks a credential")
	}
}

func TestRunNeedsPassword(t *testing.T) {
	if err := run(context.Background(), config{PasswordEnv: "EW_LOADBOT_PASSWORD"}, ""); err == nil {
		t.Fatal("empty password accepted")
	}
}

// Chat scenario end to end against TEST STAND-INS (AGENTS R17): two bots of one channel join it, send with typing and
// receipts, receive each other's chat.message.created; the summary has the delivery latency, the integrity counts, the
// history check, the server histograms and the persister consumer state. The hub refusing the bots does not stop the chat.
func TestRunChatScenarioAgainstStandIns(t *testing.T) {
	rt := fakert.New("tk")
	defer rt.Close()
	var seq atomic.Int64
	rt.SetReply(func(in fakert.In) []fakert.Out {
		switch in.Type {
		case "hub.instance.join": // the hub refuses: a chat bot keeps chatting without walking
			return []fakert.Out{{Type: "system.command.failed", Ref: in.ID, Payload: map[string]any{"code": "INTERNAL"}}}
		case "chat.message.send":
			s := seq.Add(1)
			id := "m" + strconv.FormatInt(s, 10)
			go rt.Push(fakert.Out{Type: "chat.message.created", Payload: map[string]any{"message_id": id, "channel_id": "c1", "seq": s,
				"sender": map[string]any{"user_id": "x"}, "kind": "text"}})
			return []fakert.Out{{Type: "system.command.acked", Ref: in.ID, Payload: map[string]any{"result": map[string]any{"message_id": id, "seq": s}}}}
		case "chat.typing.start", "chat.receipt.read", "hub.player.move":
			return nil
		}
		return fakert.Ack(in)
	})
	var logins atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/auth/game/login":
			n := logins.Add(1)
			_, _ = w.Write([]byte(`{"tokens":{"access_token":"tok"},"bootstrap":{"tenant_id":"t1","student":{"student_id":"s` + strconv.Itoa(int(n)) + `","grade_level":3}}}`))
		case r.URL.Path == "/api/v1/game/sessions":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"game_session_id":"g1"}`))
		case strings.HasSuffix(r.URL.Path, "/realtime-tickets"):
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"ticket":"tk","url":"` + rt.URL() + `"}`))
		case r.URL.Path == "/api/v1/chat/channels":
			_, _ = w.Write([]byte(`{"data":[{"channel_id":"c1","sendable_kinds":["text"]}]}`))
		case r.URL.Path == "/api/v1/chat/channels/c1/messages":
			after, _ := strconv.ParseInt(r.URL.Query().Get("after_seq"), 10, 64)
			var data []map[string]any
			for s := after + 1; s <= seq.Load() && len(data) < 100; s++ {
				data = append(data, map[string]any{"seq": s})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": data, "page": map[string]any{"has_more": false, "limit": 100}})
		case r.URL.Path == "/metrics":
			_, _ = w.Write([]byte("eduworld_chat_send_latency_seconds_bucket{le=\"0.1\"} " + strconv.FormatInt(seq.Load(), 10) +
				"\neduworld_chat_send_latency_seconds_bucket{le=\"+Inf\"} " + strconv.FormatInt(seq.Load(), 10) + "\n"))
		case r.URL.Path == "/jsz":
			_, _ = w.Write([]byte(`{"account_details":[{"stream_detail":[{"name":"CHAT_MESSAGES","consumer_detail":[{"name":"persister","num_pending":0}]}]}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer api.Close()
	dir := t.TempDir()
	botsFile := filepath.Join(dir, "bots.json")
	_ = os.WriteFile(botsFile, []byte(`[{"username":"a","device_id":"d1"},{"username":"b","device_id":"d2"}]`), 0o600)
	summary := filepath.Join(dir, "summary.json")
	c, err := parse([]string{"-base-url", api.URL + "/api/v1", "-bots", botsFile, "-scenario", "chat", "-chat-interval", "150ms", "-ramp", "10ms",
		"-duration", "2s", "-read-every", "0", "-settle", "10ms", "-admin", "127.0.0.1:0", "-summary", summary,
		"-server-metrics", api.URL + "/metrics", "-nats-monitor", api.URL})
	if err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), c, "secret"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(summary)
	var s struct {
		report.Summary
		Extra struct {
			Integrity struct{ Acked, Missed, DuplicateSeqAcks int } `json:"integrity"`
			History   struct{ Messages, Missing, Duplicate int }    `json:"history"`
			Server    map[string]report.Quantiles                   `json:"server"`
			Consumer  map[string]any                                `json:"persister_consumer"`
		} `json:"extra"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if s.Counts["ws_chat_join_acked"] != 2 || s.Counts["error_hub_join"] != 2 || s.Extra.Integrity.Acked < 4 || s.Extra.Integrity.Missed != 0 || s.Latencies["chat_delivery"].Count < 2 {
		t.Fatalf("summary %s", b)
	}
	if s.Extra.History.Missing != 0 || s.Extra.History.Messages < s.Extra.Integrity.Acked ||
		s.Extra.Server["eduworld_chat_send_latency_seconds"].Count < 4 || s.Extra.Consumer["samples"] == nil {
		t.Fatalf("summary %s", b)
	}
}

// reset-local: refused outside EW_ENV=local; on local the System Admin resets each bot of the prefix and the bot logs in
// with the password returned, which never reaches the summary; a non-bot username is never reset.
func TestResetLocalCredentials(t *testing.T) {
	var resets atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/auth/portal/login":
			_, _ = w.Write([]byte(`{"access_token":"admintok"}`))
		case strings.HasSuffix(r.URL.Path, "/password:reset"):
			resets.Add(1)
			_, _ = w.Write([]byte(`{"username":"lb.chat.001","initial_password":"fresh-pw"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer api.Close()
	c, err := parse([]string{"-base-url", api.URL + "/api/v1", "-password-source", "reset-local", "-admin-internal-url", api.URL + "/api/v1"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	c.Env = "staging"
	if _, err := credentials(ctx, c, api.Client(), "adminpw"); err == nil {
		t.Fatal("reset-local accepted outside local")
	}
	c.Env = "local"
	creds, err := credentials(ctx, c, api.Client(), "adminpw")
	if err != nil {
		t.Fatal(err)
	}
	pw, err := creds(ctx, Bot{Username: "lb.chat.001", UserID: "u1", TenantID: "t"})
	if err != nil || pw != "fresh-pw" {
		t.Fatalf("password %q %v", pw, err)
	}
	if _, err := creds(ctx, Bot{Username: "hs.an.3a", UserID: "u2", TenantID: "t"}); err == nil || resets.Load() != 1 {
		t.Fatalf("non-bot reset: %v (resets %d)", err, resets.Load())
	}
	if _, err := creds(ctx, Bot{Username: "lb.chat.002"}); err == nil {
		t.Fatal("bot without user_id accepted")
	}
	if _, err := parse([]string{"-base-url", "http://x", "-password-source", "reset-local", "-admin-internal-url", ""}); err == nil {
		t.Fatal("reset-local without internal URL accepted")
	}
	if _, err := parse([]string{"-base-url", "http://x", "-password-source", "file"}); err == nil {
		t.Fatal("unknown password source accepted")
	}
}
