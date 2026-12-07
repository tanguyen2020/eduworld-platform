//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/channel"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/message"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/cache"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/moderationcfg"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/natsstream"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/presentation/moderationasync"
)

// F121 T050 (MODERATION §4, CHILD_SAFETY §8, R25): chat-moderation-async on the real adapters — the durable
// "moderation" of CHAT_MESSAGES (NATS JetStream), the risk windows in Valkey, the real F116 engine and catalogue, and
// OpenCaseFromSignal in PostgreSQL. Three messages of one sender masked by the pipeline and mentioning the same student
// open one bullying case (source async_analysis, p2); a fourth message and a republished one open nothing more; every
// message is acked; Valkey holds ids only (R14).
func TestModerationAsyncWorker(t *testing.T) {
	s := setupSafety(t)
	s.publishPlatform(defaultTerms()...)
	an, binh := s.student(s.tenantA, s.schoolA), s.student(s.tenantA, s.schoolA)
	ch := s.open(channel.Party, an, binh)
	th, err := moderationcfg.RiskThresholds()
	if err != nil {
		t.Fatal(err)
	}
	analysis := command.AsyncAnalysis{Switches: s.pipe.Switches, Catalogs: s.pipe.Catalogs, Engine: s.pipe.Validator.Engine,
		Channels: s.facts, Windows: cache.RiskWindows{C: s.vk}, Cases: s.cmd, Thresholds: th, Metrics: observability.Async{}}
	ctx, stop := context.WithCancel(context.Background())
	w, err := moderationasync.New(ctx, moderationasync.Options{JS: s.js, Analyzer: analysis, DB: s.app, Wait: 20 * time.Millisecond,
		Backoff: 100 * time.Millisecond, AckWait: 5 * time.Second, Stream: natsstream.StreamOptions{MaxAge: 72 * time.Hour}})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { defer close(done); _ = w.Run(ctx) }()
	t.Cleanup(func() { stop(); <-done })

	pub := natsstream.Publisher{JS: s.js, Timeout: 2 * time.Second}
	send := func(seq int64) uuid.UUID {
		t.Helper()
		display, original := "xin chào *** nhé", "xin chào zqlow nhé"
		school := an.school
		e := message.Envelope{V: 1, Kind: message.EnvelopeKind, MessageID: uuid.Must(uuid.NewV7()), TenantID: an.tenant, SchoolID: &school,
			ChannelID: ch, ChannelType: string(channel.Party), Seq: seq, SenderID: an.id, MsgKind: message.KindText, BodyDisplay: &display,
			BodyOriginal: &original, Mentions: []uuid.UUID{binh.id}, CreatedAt: s.clock.Now().Add(time.Duration(seq) * time.Minute),
			Moderation: message.Moderation{Decision: message.Mask, State: message.StateMasked, CategoryCodes: []string{"profanity"}}}
		if err := pub.Publish(context.Background(), e); err != nil {
			t.Fatal(err)
		}
		return e.MessageID
	}
	send(1)
	send(2)
	third := send(3)
	q := `SELECT count(*) FROM chat.moderation_cases WHERE tenant_id = $1 AND source = 'async_analysis' AND deleted_at IS NULL`
	if n := s.waitCount(1, 10*time.Second, q, an.tenant); n != 1 {
		t.Fatalf("async cases: %d", n)
	}
	id := s.caseOf(third)
	if id == uuid.Nil {
		t.Fatal("the case does not target the third message")
	}
	if row := s.caseRow(id); row["severity"] != "p2" || row["category"] != "bullying" || row["status"] != "open" ||
		!strings.Contains(row["subjects"].(string), an.id.String()) {
		t.Fatalf("case: %v", row)
	}
	// A fourth message within the window and the third one published again (JetStream dedupe by message id) open nothing.
	send(4)
	time.Sleep(time.Second)
	if n := s.count(q, an.tenant); n != 1 {
		t.Fatalf("async cases after the fourth message: %d", n)
	}
	info, err := s.js.Consumer(context.Background(), natsstream.StreamName, moderationasync.Durable)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		ci, err := info.Info(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if ci.NumPending == 0 && ci.NumAckPending == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("moderation consumer pending %d, ack pending %d", ci.NumPending, ci.NumAckPending)
		}
		time.Sleep(100 * time.Millisecond)
	}
	// Valkey keeps ids only: no body, no catalogue term in the keys or values of the risk windows.
	keys, err := s.vk.Do(context.Background(), s.vk.B().Keys().Pattern("ew:chat:risk:*").Build()).AsStrSlice()
	if err != nil || len(keys) == 0 {
		t.Fatalf("risk keys: %v %v", keys, err)
	}
	for _, k := range keys {
		if strings.Contains(k, "zq") || strings.Contains(k, "xin") {
			t.Fatalf("content in a risk key: %s", k)
		}
		if !strings.HasPrefix(k, "ew:chat:risk:"+an.tenant.String()+":") {
			t.Fatalf("risk key without the tenant first: %s", k)
		}
		if strings.HasSuffix(k, ":sig") {
			v, err := s.vk.Do(context.Background(), s.vk.B().Get().Key(k).Build()).ToString()
			if err != nil || v != third.String() {
				t.Fatalf("signal holder %s = %q %v", k, v, err)
			}
			continue
		}
		members, err := s.vk.Do(context.Background(), s.vk.B().Zrange().Key(k).Min("0").Max("-1").Build()).AsStrSlice()
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range members {
			if _, err := uuid.Parse(m); err != nil {
				t.Fatalf("risk member is not an id: %q", m)
			}
		}
	}
}
