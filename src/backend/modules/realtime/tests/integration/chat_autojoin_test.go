//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/realtime/internal/chatjoin"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/chatid"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/natsx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
	rt "github.com/tanguyen2020/eduworld-platform/src/backend/pkg/realtime"
)

// chatEvents publishes chat.channel_opened / chat.channel_closed into EVT_CHAT as the outbox relay of module chat does
// (pkg/outbox envelope, subject ew.evt.chat.<event_type>, Nats-Msg-Id = event_id). TEST DOUBLE of the producer only
// (R17): the stream, the consumers and the gateway path are the real ones.
type chatEvents struct {
	e *env
	w *outbox.Writer
}

func (e *env) chatEvents() chatEvents {
	e.t.Helper()
	ctx := context.Background()
	if err := natsx.EnsureStreams(ctx, e.js, "chat", natsx.StreamOptions{}); err != nil {
		e.t.Fatal(err)
	}
	w, err := outbox.NewWriter("chat", "gameplay", nil)
	if err != nil {
		e.t.Fatal(err)
	}
	return chatEvents{e: e, w: w}
}

func (c chatEvents) publish(typ string, tenant uuid.UUID, payload map[string]any) {
	c.e.t.Helper()
	ctx := context.Background()
	env, err := c.w.Envelope(ctx, outbox.Message{Type: typ, Subject: outbox.Subject{Type: "chat_channel", ID: payload["channel_id"].(uuid.UUID).String()},
		TenantID: &tenant, Payload: payload})
	if err != nil {
		c.e.t.Fatal(err)
	}
	b, _ := json.Marshal(env)
	m := nats.NewMsg(c.w.Subject(typ))
	m.Data = b
	m.Header.Set(jetstream.MsgIDHeader, env.EventID.String())
	if _, err := c.e.js.PublishMsg(ctx, m); err != nil {
		c.e.t.Fatal(err)
	}
}

func (c chatEvents) opened(tenant, party uuid.UUID, members ...uuid.UUID) {
	c.e.t.Helper()
	if members == nil {
		members = []uuid.UUID{}
	}
	c.publish(chatjoin.EventOpened, tenant, map[string]any{"channel_id": chatid.Party(party), "channel_type": "party",
		"tenant_id": tenant, "scope_ref": map[string]string{"party_id": party.String()}, "member_ids": members,
		"opened_at": time.Now().UTC()})
}

func (c chatEvents) closed(tenant, party uuid.UUID) {
	c.e.t.Helper()
	now := time.Now().UTC()
	c.publish(chatjoin.EventClosed, tenant, map[string]any{"channel_id": chatid.Party(party), "channel_type": "party",
		"tenant_id": tenant, "scope_ref": map[string]string{"party_id": party.String()}, "closed_at": now,
		"purge_after": now.Add(7 * 24 * time.Hour)})
}

// consume starts the chat channel consumer of node n (module.go registers it as worker realtime.chat_autojoin) and
// waits until its ordered consumer exists (deliver-new: events published before are not seen).
func (e *env) consume(n *node) {
	e.t.Helper()
	before := e.consumers() // read before the consumer starts: it may be created at once
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	runErr := make(chan error, 1)
	go func() { runErr <- chatjoin.Consumer{JS: e.js, Handle: n.m.HandleChatEvent}.Run(ctx); close(done) }()
	e.t.Cleanup(func() { cancel(); <-done })
	deadline := time.Now().Add(10 * time.Second)
	for e.consumers() <= before {
		select {
		case err := <-runErr:
			e.t.Fatalf("chat channel consumer: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			e.t.Fatal("chat channel consumer not created")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (e *env) consumers() int {
	s, err := e.js.Stream(context.Background(), chatjoin.Stream)
	if err != nil {
		return 0
	}
	info, err := s.Info(context.Background())
	if err != nil {
		return 0
	}
	return info.State.Consumers
}

// T043 (F117-AC-04, ADR-0020 §6; TC-CHAT-017, TC-TEN-012): chat.channel_opened subscribes the connected members of a
// party channel on every node without a client command; a listed id under another tenant's ticket, a non-member and a
// channel id that is not the gameplay id of its scope are never subscribed; a redelivered event changes nothing; a
// member removed by a later chat.channel_opened is unsubscribed; a member who connects later is joined at the
// handshake; chat.channel_closed unsubscribes everyone and a stale chat.channel_opened never reopens the channel.
func TestChatChannelAutoJoin(t *testing.T) {
	e := newEnv(t)
	ev := e.chatEvents()
	gw1 := e.node("gw-1", nil)
	gw2 := e.node("gw-2", nil)
	e.consume(gw1)
	e.consume(gw2)

	an, binh, cuong, dung := newStudent(), newStudent(), newStudent(), newStudent()
	binh.tenant, cuong.tenant, dung.tenant = an.tenant, an.tenant, an.tenant
	foreign := newStudent() // tenant B, listed by a forged member id
	a := dial(t, gw1, e.ticket(an))
	a.next("system.session.welcome")
	b := dial(t, gw2, e.ticket(binh))
	b.next("system.session.welcome")
	c := dial(t, gw1, e.ticket(cuong))
	c.next("system.session.welcome")
	f := dial(t, gw2, e.ticket(foreign))
	f.next("system.session.welcome")

	party := uuid.New()
	topic := rt.ChatFanoutChannel(chatid.Party(party).String())
	say := func(id string) { e.publish(topic, e.message("chat.message.created", map[string]any{"message_id": id})) }

	// Opened: an (gw-1) and binh (gw-2) are subscribed, one Valkey subscription per node; cuong (not a member) and the
	// foreign student (member id under tenant B) are not.
	ev.opened(an.tenant, party, an.user, binh.user, foreign.user)
	e.waitNumsub(topic, 2)
	say("m-1")
	a.next("chat.message.created")
	b.next("chat.message.created")
	c.none("chat.message.created", 300*time.Millisecond)
	f.none("chat.message.created", 100*time.Millisecond)

	// Redelivery (same content, new event): still subscribed once, each message delivered once.
	ev.opened(an.tenant, party, an.user, binh.user, foreign.user)
	e.waitEvents(map[string]string{"event": "chat.channel_opened", "result": "applied"}, 2, gw1, gw2)
	say("m-2")
	if m := a.next("chat.message.created"); m.field("message_id") != "m-2" {
		t.Fatalf("a: %s", m.Payload)
	}
	a.none("chat.message.created", 300*time.Millisecond)
	if m := b.next("chat.message.created"); m.field("message_id") != "m-2" {
		t.Fatalf("b: %s", m.Payload)
	}
	b.none("chat.message.created", 100*time.Millisecond)

	// A forged event: a channel id that is not the gameplay id of its scope is refused on every node.
	other := uuid.New()
	ev.publish(chatjoin.EventOpened, an.tenant, map[string]any{"channel_id": other, "channel_type": "party",
		"tenant_id": an.tenant, "scope_ref": map[string]string{"party_id": party.String()}, "member_ids": []uuid.UUID{cuong.user},
		"opened_at": time.Now().UTC()})
	// The same party channel announced under tenant B: ignored (the channel is recorded under tenant A).
	ev.opened(foreign.tenant, party, foreign.user)
	e.waitEvents(map[string]string{"result": "invalid"}, 1, gw1, gw2)
	e.waitEvents(map[string]string{"result": "tenant_mismatch"}, 1, gw1, gw2)
	if e.numsub(rt.ChatFanoutChannel(other.String())) != 0 {
		t.Fatal("forged channel subscribed")
	}
	say("m-3")
	c.none("chat.message.created", 200*time.Millisecond)
	f.none("chat.message.created", 100*time.Millisecond)
	a.next("chat.message.created")
	b.next("chat.message.created")

	// Membership change: binh leaves, dung (offline) joins. binh is unsubscribed (gw-2 holds no receiver any more);
	// dung connecting later on gw-2 is joined at the handshake without chat.channel.join.
	ev.opened(an.tenant, party, an.user, dung.user)
	e.waitNumsub(topic, 1)
	d := dial(t, gw2, e.ticket(dung))
	d.next("system.session.welcome")
	e.waitNumsub(topic, 2)
	say("m-4")
	a.next("chat.message.created")
	d.next("chat.message.created")
	b.none("chat.message.created", 300*time.Millisecond)

	// Reconnect of an (new ticket, no resume) on gw-2: the later connection is joined too.
	a2 := dial(t, gw2, e.ticket(an))
	a2.next("system.session.welcome")
	if a.closed(5*time.Second) != 4409 {
		t.Fatal("earlier connection not replaced")
	}
	e.waitNumsub(topic, 1) // gw-1 has no receiver left, gw-2 holds an and dung
	say("m-5")
	a2.next("chat.message.created")
	d.next("chat.message.created")

	// Closed: every node unsubscribes; a stale opened afterwards (redelivered, reordered) never reopens the channel and
	// a new connection of a former member is not joined.
	ev.closed(an.tenant, party)
	e.waitNumsub(topic, 0)
	ev.opened(an.tenant, party, an.user, dung.user)
	e.waitEvents(map[string]string{"event": "chat.channel_opened", "result": "stale"}, 1, gw1, gw2)
	if e.numsub(topic) != 0 {
		t.Fatal("closed channel reopened by a stale event")
	}
	d2 := dial(t, gw1, e.ticket(dung))
	d2.next("system.session.welcome")
	if e.numsub(topic) != 0 {
		t.Fatal("closed channel joined at the handshake")
	}
	// Index cleared: no stale entry left for the former members.
	for _, u := range []uuid.UUID{an.user, dung.user} {
		n, _ := e.vk.Do(context.Background(), e.vk.B().Hlen().Key("ew:gateway:rt:chat:user:"+u.String()).Build()).AsInt64()
		if n != 0 {
			t.Fatalf("index of %s keeps %d entries", u, n)
		}
	}
	if !e.logClean() {
		t.Fatal("ids or payload in the logs")
	}
}

// logClean checks that the gateway logs no member id or message payload while handling channel events (R14).
func (e *env) logClean() bool {
	logs := e.logs.String()
	return !strings.Contains(logs, "member_ids") && !strings.Contains(logs, "message_id")
}

// waitEvents waits until eduworld_rt_chat_channel_events_total with labels reaches want on every node (the event is
// handled there).
func (e *env) waitEvents(labels map[string]string, want float64, nodes ...*node) {
	e.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for _, n := range nodes {
		for n.counter("eduworld_rt_chat_channel_events_total", labels) != want {
			if time.Now().After(deadline) {
				e.t.Fatalf("%s: chat channel events %v = %v, want %v", n.id, labels, n.counter("eduworld_rt_chat_channel_events_total", labels), want)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
}

// T043 follow-up (REALTIME_ARCHITECTURE §5.0.1, §9) [Confirmed — owner "chốt hết", 2026-12-08]: a connection lost while
// a gameplay chat channel is closed, or while the student is removed from it, does not get the channel back when it
// resumes within resume_window: the saved chat topics are checked against the channel index (closed, member removed,
// auto-joined channel the index no longer knows → dropped, metric eduworld_rt_resume_chat_dropped_total); an open
// channel and a channel granted by a module reply (club, unknown to the index) are restored as before.
func TestChatChannelResumeAfterClose(t *testing.T) {
	e := newEnv(t)
	ev := e.chatEvents()
	gw1 := e.node("gw-1", nil)
	gw2 := e.node("gw-2", nil)
	e.consume(gw1)
	e.consume(gw2)
	clubID := newID()
	club := rt.ChatFanoutChannel(clubID)
	e.stub("chat", "chat.channel.join", func(*nats.Msg) rt.Reply { return rt.Reply{OK: true, Subscribe: []string{club}} })

	an := newStudent()
	closedP, removedP, openP, lostP := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	topic := func(p uuid.UUID) string { return rt.ChatFanoutChannel(chatid.Party(p).String()) }
	parties := []uuid.UUID{closedP, removedP, openP, lostP}
	for _, p := range parties {
		ev.opened(an.tenant, p, an.user)
	}
	e.waitEvents(map[string]string{"event": "chat.channel_opened", "result": "applied"}, 4, gw1, gw2)
	a := dial(t, gw1, e.ticket(an))
	token := a.next("system.session.welcome").field("resume_token").(string)
	for _, p := range parties {
		e.waitNumsub(topic(p), 1)
	}
	a.send("chat.channel.join", newID(), map[string]any{"channel_id": clubID})
	a.next("system.command.acked")
	e.waitNumsub(club, 1)

	// Network loss: the connection ends, no node holds the topics any more; the resume meta keeps them.
	_ = a.ws.CloseNow()
	for _, tp := range []string{topic(closedP), topic(removedP), topic(openP), topic(lostP), club} {
		e.waitNumsub(tp, 0)
	}
	// While away: one party closes, the student is removed from another, the index entry of a third is lost.
	ev.closed(an.tenant, closedP)
	ev.opened(an.tenant, removedP)
	e.waitEvents(map[string]string{"event": "chat.channel_closed", "result": "applied"}, 1, gw1, gw2)
	e.waitEvents(map[string]string{"event": "chat.channel_opened", "result": "applied"}, 5, gw1, gw2)
	if err := e.vk.Do(context.Background(), e.vk.B().Del().Key("ew:gateway:rt:chat:channel:"+chatid.Party(lostP).String()).Build()).Error(); err != nil {
		t.Fatal(err)
	}

	// Resume on gw-2 within the window: the open party and the club come back, the three others do not.
	b := dial(t, gw2, e.ticket(an))
	b.next("system.session.welcome")
	rid := newID()
	b.send("system.session.resume", rid, map[string]any{"resume_token": token, "last_seq": 0})
	if r := b.next("system.session.resumed"); r.Ref != rid {
		t.Fatalf("resumed: %+v", r)
	}
	e.waitNumsub(topic(openP), 1)
	e.waitNumsub(club, 1)
	for _, p := range []uuid.UUID{closedP, removedP, lostP} {
		if n := e.numsub(topic(p)); n != 0 {
			t.Fatalf("party %s restored by the resume (%d subscribers)", p, n)
		}
		e.publish(topic(p), e.message("chat.message.created", map[string]any{"message_id": "late"}))
	}
	b.none("chat.message.created", 300*time.Millisecond)
	if v := gw2.counter("eduworld_rt_resume_chat_dropped_total", nil); v != 3 {
		t.Fatalf("dropped metric %v, want 3", v)
	}
	e.publish(club, e.message("chat.message.created", map[string]any{"message_id": "club-1"}))
	if m := b.next("chat.message.created"); m.field("message_id") != "club-1" {
		t.Fatalf("club: %s", m.Payload)
	}
	// A second resume of the same logical connection still knows the party was auto-joined: lost again, now with its
	// index entry gone too (eviction), it cannot be verified and is dropped; the club comes back.
	_ = b.ws.CloseNow()
	e.waitNumsub(club, 0)
	e.waitNumsub(topic(openP), 0)
	if err := e.vk.Do(context.Background(), e.vk.B().Del().Key("ew:gateway:rt:chat:channel:"+chatid.Party(openP).String()).Build()).Error(); err != nil {
		t.Fatal(err)
	}
	c := dial(t, gw1, e.ticket(an))
	c.next("system.session.welcome")
	c.send("system.session.resume", newID(), map[string]any{"resume_token": token, "last_seq": 0})
	c.next("system.session.resumed")
	e.waitNumsub(club, 1)
	if n := e.numsub(topic(openP)); n != 0 {
		t.Fatalf("unverifiable party restored by the second resume (%d subscribers)", n)
	}
	if !e.logClean() {
		t.Fatal("ids or payload in the logs")
	}
}
