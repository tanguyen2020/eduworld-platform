// Package chat is the chat behaviour of a bot (TEST_STRATEGY §8.1: ~1 message/minute; TC-PERF-010: 6/minute + typing +
// receipts; TC-PERF-011 burst): pick a channel the bot can send to (listMyChannels), join it (chat.channel.join), then
// send chat.message.send at the requested rate and time the ack (system.command.acked carrying chat.message.acked —
// after moderation and the JetStream ack, ADR-0035). Every bot of the run watches chat.message.created of its channel:
// the shared Tracker turns the acks of the senders and the arrivals at the other members into the delivery latency
// (send → created at a member, AC-CHS-003) and the integrity counts of TC-PERF-011 (seq acked twice, member missing a
// seq between two it received, delivered twice); VerifyHistory checks the history API afterwards (every acked seq
// once). A message acked "held" (hold_for_review: only the sender sees it, CHAT_SYSTEM §5) is counted apart and never
// expected at the other members. Bodies are short neutral phrases from a fixed list; nothing from a sensitive-term
// catalogue (AGENTS R15) and nothing that reads like arranging a meeting (the grooming step of the pipeline holds it and
// mutes the sender — a farewell phrase of the first list did on the local stack, 2026-11-29); nothing of a message is
// logged (R14).
package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/wsclient"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/loadbot/internal/report"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/loadbot/internal/restcall"
)

// ErrNoChannel means the bot has no channel it may send text to.
var ErrNoChannel = errors.New("chat: no sendable channel")

var phrases = []string{"Xin chào cả nhóm", "Mình sẵn sàng rồi", "Cố lên nào", "Câu này hay quá", "Cảm ơn bạn", "Đi thôi nào",
	"Bạn giỏi quá", "Mình làm được rồi", "Chờ mình một chút", "Hay lắm", "Cùng cố gắng nhé"}

// PickChannel returns the first channel allowing kind text (listMyChannels).
func PickChannel(ctx context.Context, rc *restcall.Client) (string, error) {
	status, b, err := rc.Do(ctx, "listMyChannels", http.MethodGet, "/chat/channels", nil, "")
	if err != nil {
		return "", fmt.Errorf("chat: listMyChannels: %w", err)
	}
	if status != http.StatusOK {
		return "", fmt.Errorf("chat: listMyChannels: status %d", status)
	}
	var out struct {
		Data []struct {
			ChannelID     string   `json:"channel_id"`
			SendableKinds []string `json:"sendable_kinds"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return "", err
	}
	for _, ch := range out.Data {
		for _, k := range ch.SendableKinds {
			if k == "text" {
				return ch.ChannelID, nil
			}
		}
	}
	return "", ErrNoChannel
}

// Join subscribes the connection to the channel (chat.channel.join); without it no chat.message.created arrives.
func Join(ctx context.Context, c *wsclient.Conn, m *report.Metrics, channel string) error {
	_, rtt, err := c.Request(ctx, "chat.channel.join", map[string]any{"channel_id": channel}, 10*time.Second)
	m.WS("chat_join", rtt, err)
	return err
}

// Watcher follows chat.message.created of one connection.
type Watcher struct{ latest atomic.Int64 }

// Latest is the highest seq received (0 = none).
func (w *Watcher) Latest() int64 { return w.latest.Load() }

// Watch records every chat.message.created of the connection in t (receiver = the student id of the bot).
func Watch(c *wsclient.Conn, t *Tracker, receiver string) *Watcher {
	w := &Watcher{}
	c.On("chat.message.created", func(e wsclient.Envelope) {
		at := time.Now()
		var p struct {
			MessageID string `json:"message_id"`
			ChannelID string `json:"channel_id"`
			Seq       int64  `json:"seq"`
			Sender    struct {
				UserID string `json:"user_id"`
			} `json:"sender"`
		}
		if json.Unmarshal(e.Payload, &p) != nil || p.MessageID == "" {
			return
		}
		for cur := w.latest.Load(); p.Seq > cur && !w.latest.CompareAndSwap(cur, p.Seq); cur = w.latest.Load() {
		}
		if t != nil {
			t.Received(receiver, p.Sender.UserID, p.ChannelID, p.MessageID, p.Seq, at)
		}
	})
	return w
}

// Options of Send.
type Options struct {
	Tracker *Tracker // nil: no delivery/integrity tracking
	Typing  bool     // chat.typing.start before each message (TC-PERF-010)
	Watcher *Watcher // non-nil: chat.receipt.read up to the latest received seq before each message (TC-PERF-010)
}

// Send runs until ctx ends, one message every interval (± 20% jitter); a CHAT_TEMPORARILY_UNAVAILABLE or
// CHAT_RATE_LIMITED failure is counted and the bot keeps its pace (it never retries in a loop).
func Send(ctx context.Context, c *wsclient.Conn, m *report.Metrics, channel string, interval time.Duration, r *rand.Rand, o Options) error {
	var read int64
	for n := 1; ; n++ {
		wait := time.Duration(float64(interval) * (0.8 + 0.4*r.Float64()))
		select {
		case <-ctx.Done():
			return nil
		case <-c.Done():
			return fmt.Errorf("chat: connection closed")
		case <-time.After(wait):
		}
		if o.Watcher != nil {
			if s := o.Watcher.Latest(); s > read {
				if _, err := c.Send(ctx, "chat.receipt.read", map[string]any{"channel_id": channel, "seq": s}); err == nil {
					m.Sent("chat_receipt_read")
					read = s
				}
			}
		}
		if o.Typing {
			if _, err := c.Send(ctx, "chat.typing.start", map[string]any{"channel_id": channel}); err == nil {
				m.Sent("chat_typing")
			}
		}
		sent := time.Now()
		ack, rtt, err := c.Request(ctx, "chat.message.send", map[string]any{"channel_id": channel, "client_message_id": ids.V4(), "kind": "text",
			"body": phrases[r.IntN(len(phrases))] + " " + strconv.Itoa(n)}, 5*time.Second)
		select {
		case <-ctx.Done():
			return nil // the run ended while the message was in flight: not a chat failure
		default:
		}
		m.WS("chat_send", rtt, err)
		var fe *wsclient.FailedError
		if errors.As(err, &fe) {
			m.Error("chat_" + bounded(fe.Code))
		}
		if err == nil && o.Tracker != nil {
			if id, seq, state, ok := acked(ack); ok {
				if state == "held" {
					m.Count("chat_held", 1)
				}
				o.Tracker.Acked(channel, id, seq, state, sent)
			} else {
				m.Error("chat_ack_without_seq")
			}
		}
	}
}

// acked reads message_id, seq and moderation_state of the chat.message.acked payload carried by system.command.acked
// (result).
func acked(e wsclient.Envelope) (string, int64, string, bool) {
	var p struct {
		Result struct {
			MessageID       string `json:"message_id"`
			Seq             int64  `json:"seq"`
			ModerationState string `json:"moderation_state"`
		} `json:"result"`
	}
	if json.Unmarshal(e.Payload, &p) != nil || p.Result.MessageID == "" || p.Result.Seq <= 0 {
		return "", 0, "", false
	}
	return p.Result.MessageID, p.Result.Seq, p.Result.ModerationState, true
}

// bounded keeps the error label set closed.
func bounded(code string) string {
	switch code {
	case "CHAT_TEMPORARILY_UNAVAILABLE", "CHAT_RATE_LIMITED", "CHAT_CONTENT_BLOCKED", "CHAT_CHANNEL_CLOSED", "CHAT_KIND_NOT_ALLOWED",
		"CHAT_MUTED", "CURFEW_ACTIVE", "VALIDATION_FAILED", "NOT_FOUND":
		return code
	}
	return "other"
}

// Tracker correlates, for one run, the acks of the senders with the chat.message.created received by the members.
type Tracker struct {
	m        *report.Metrics
	mu       sync.Mutex
	msgs     map[string]*entry           // message_id → send time / early arrivals
	acked    map[string]map[int64]string // channel → seq → message_id
	held     map[string]map[int64]bool   // channel → seq acked "held" (only the sender receives it)
	seen     map[string]map[int64]int    // receiver|channel → seq → times received
	dupAck   int
	maxEntry int
}

type entry struct {
	sent  time.Time
	known bool
	early []time.Time // arrivals at other members before the ack reached the sender
	added time.Time
}

// NewTracker records the delivery samples in m (op chat_delivery).
func NewTracker(m *report.Metrics) *Tracker {
	return &Tracker{m: m, msgs: map[string]*entry{}, acked: map[string]map[int64]string{}, held: map[string]map[int64]bool{},
		seen: map[string]map[int64]int{}, maxEntry: 200000}
}

// Acked records the ack of message id with seq and moderation state on channel, sent at sent.
func (t *Tracker) Acked(channel, id string, seq int64, state string, sent time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if state == "held" {
		h := t.held[channel]
		if h == nil {
			h = map[int64]bool{}
			t.held[channel] = h
		}
		h[seq] = true
	}
	s := t.acked[channel]
	if s == nil {
		s = map[int64]string{}
		t.acked[channel] = s
	}
	if prev, ok := s[seq]; ok && prev != id {
		t.dupAck++
	}
	s[seq] = id
	e := t.entry(id)
	e.sent, e.known = sent, true
	for _, at := range e.early {
		t.m.Sample("chat_delivery", max(0, at.Sub(sent)))
	}
	e.early = nil
}

// Received records the arrival of message id (seq on channel, from sender) at receiver.
func (t *Tracker) Received(receiver, sender, channel, id string, seq int64, at time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	k := receiver + "|" + channel
	s := t.seen[k]
	if s == nil {
		s = map[int64]int{}
		t.seen[k] = s
	}
	s[seq]++
	if receiver == sender {
		return
	}
	e := t.entry(id)
	if e.known {
		t.m.Sample("chat_delivery", max(0, at.Sub(e.sent)))
		return
	}
	e.early = append(e.early, at)
}

func (t *Tracker) entry(id string) *entry {
	e := t.msgs[id]
	if e == nil {
		if len(t.msgs) >= t.maxEntry {
			t.prune()
		}
		e = &entry{added: time.Now()}
		t.msgs[id] = e
	}
	return e
}

// prune drops the correlation entries older than one minute (a member still missing a message then is counted by
// Integrity, not here).
func (t *Tracker) prune() {
	cut := time.Now().Add(-time.Minute)
	for id, e := range t.msgs {
		if e.added.Before(cut) {
			delete(t.msgs, id)
		}
	}
}

// Integrity are the TC-PERF-011 counts of a run.
type Integrity struct {
	Acked             int `json:"acked"`              // distinct (channel, seq) acked
	Held              int `json:"held"`               // acked "held": delivered to the sender only, never counted missed
	Deliveries        int `json:"deliveries"`         // chat.message.created received (all members, sender included)
	DuplicateSeqAcks  int `json:"duplicate_seq_acks"` // two message ids acked with one seq: must be 0
	DuplicateDelivery int `json:"duplicate_delivery"` // a member received one seq twice: must be 0
	Missed            int `json:"missed"`             // acked seq a member did not receive between its first and last: must be 0
}

// Integrity computes the counts now.
func (t *Tracker) Integrity() Integrity {
	t.mu.Lock()
	defer t.mu.Unlock()
	in := Integrity{DuplicateSeqAcks: t.dupAck}
	for _, s := range t.acked {
		in.Acked += len(s)
	}
	for _, h := range t.held {
		in.Held += len(h)
	}
	for k, s := range t.seen {
		channel := k[strings.LastIndexByte(k, '|')+1:]
		var lo, hi int64
		for seq, n := range s {
			in.Deliveries += n
			if n > 1 {
				in.DuplicateDelivery += n - 1
			}
			if lo == 0 || seq < lo {
				lo = seq
			}
			hi = max(hi, seq)
		}
		for seq := range t.acked[channel] {
			if seq > lo && seq < hi && s[seq] == 0 && !t.held[channel][seq] {
				in.Missed++
			}
		}
	}
	return in
}

// Channels returns the channels with at least one ack, sorted.
func (t *Tracker) Channels() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]string, 0, len(t.acked))
	for ch := range t.acked {
		out = append(out, ch)
	}
	sort.Strings(out)
	return out
}

// AckedSeqs returns the acked seqs of channel visible to every member (held ones excluded), sorted.
func (t *Tracker) AckedSeqs(channel string) []int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]int64, 0, len(t.acked[channel]))
	for s := range t.acked[channel] {
		if !t.held[channel][s] {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// HistoryCheck is the result of VerifyHistory.
type HistoryCheck struct {
	Messages  int `json:"messages"`  // messages returned by the history API from the first acked seq on
	Missing   int `json:"missing"`   // acked seq absent from the history: must be 0
	Duplicate int `json:"duplicate"` // seq returned twice: must be 0
}

// Add sums two checks.
func (h HistoryCheck) Add(o HistoryCheck) HistoryCheck {
	return HistoryCheck{Messages: h.Messages + o.Messages, Missing: h.Missing + o.Missing, Duplicate: h.Duplicate + o.Duplicate}
}

// VerifyHistory pages listChannelMessages (after_seq, 100 per page) from just before the first acked seq and checks
// that every acked seq is there exactly once (TC-PERF-011 "không mất tin, không trùng seq").
func VerifyHistory(ctx context.Context, rc *restcall.Client, channel string, acked []int64) (HistoryCheck, error) {
	var hc HistoryCheck
	if len(acked) == 0 {
		return hc, nil
	}
	seen := map[int64]int{}
	after := acked[0] - 1
	for range 10000 {
		status, b, err := rc.Do(ctx, "listChannelMessages", http.MethodGet,
			"/chat/channels/"+channel+"/messages?limit=100&after_seq="+strconv.FormatInt(after, 10), nil, "")
		if err != nil {
			return hc, err
		}
		if status != http.StatusOK {
			return hc, fmt.Errorf("chat: listChannelMessages: status %d", status)
		}
		var p struct {
			Data []struct {
				Seq int64 `json:"seq"`
			} `json:"data"`
			Page struct {
				HasMore bool `json:"has_more"`
			} `json:"page"`
		}
		if err := json.Unmarshal(b, &p); err != nil {
			return hc, err
		}
		last := after
		for _, msg := range p.Data {
			seen[msg.Seq]++
			hc.Messages++
			last = max(last, msg.Seq)
		}
		if len(p.Data) == 0 || !p.Page.HasMore || last == after {
			break
		}
		after = last
	}
	for _, n := range seen {
		if n > 1 {
			hc.Duplicate += n - 1
		}
	}
	for _, s := range acked {
		if seen[s] == 0 {
			hc.Missing++
		}
	}
	return hc, nil
}
