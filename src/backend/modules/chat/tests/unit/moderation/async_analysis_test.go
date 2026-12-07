package moderation

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/service"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/channel"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/message"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/moderation"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/moderation/catalog"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/moderation/risk"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/moderationcfg"
)

// Test doubles of the async analysis (R17): switches, catalogue, channel facts, Valkey windows and the case opener.

type asyncSwitches struct{ off map[uuid.UUID]bool }

func (f asyncSwitches) Effective(_ context.Context, tenant uuid.UUID) (moderation.Effective, uuid.UUID) {
	sw := moderation.AllOn()
	if f.off[tenant] {
		sw.Steps[moderation.StepAsyncAnalysis] = false
	}
	return moderation.Effective{Platform: moderation.AllOn(), Tenant: &sw, At: time.Now()}, uuid.Nil
}

type asyncCatalogs struct{ c *catalog.Compiled }

func (f asyncCatalogs) Get(context.Context, uuid.UUID) (service.CatalogView, error) {
	return service.CatalogView{Parts: []*catalog.Compiled{f.c}, Categories: categories(), PlatformVersion: 7}, nil
}

type asyncChannels map[uuid.UUID]*read.ChannelFacts

func (f asyncChannels) Channel(_ context.Context, _, id uuid.UUID) (*read.ChannelFacts, error) {
	return f[id], nil
}

type asyncWindows struct {
	z     map[string]map[string]time.Time
	holds map[string]string
}

func (f *asyncWindows) Add(_ context.Context, key, member string, at time.Time, window time.Duration) (int, error) {
	if f.z[key] == nil {
		f.z[key] = map[string]time.Time{}
	}
	if cur, ok := f.z[key][member]; !ok || cur.Before(at) {
		f.z[key][member] = at
	}
	n := 0
	for _, t := range f.z[key] {
		if !t.Before(at.Add(-window)) && !t.After(at) {
			n++
		}
	}
	return n, nil
}
func (f *asyncWindows) Holder(_ context.Context, key string) (string, error) {
	return f.holds[key], nil
}
func (f *asyncWindows) Hold(_ context.Context, key, msg string, _ time.Duration) error {
	if _, ok := f.holds[key]; !ok {
		f.holds[key] = msg
	}
	return nil
}

type asyncCases struct{ byEvent map[uuid.UUID]command.Signal }

func (f *asyncCases) OpenCaseFromSignal(_ context.Context, s command.Signal) (uuid.UUID, error) {
	f.byEvent[s.EventID] = s
	return s.EventID, nil
}

type asyncEnv struct {
	h      command.AsyncAnalysis
	cases  *asyncCases
	tenant uuid.UUID
	now    time.Time
}

func newAsync(t *testing.T, off bool, chans asyncChannels) *asyncEnv {
	t.Helper()
	th, err := moderationcfg.RiskThresholds()
	if err != nil {
		t.Fatal(err)
	}
	tenant := uuid.New()
	cases := &asyncCases{byEvent: map[uuid.UUID]command.Signal{}}
	return &asyncEnv{tenant: tenant, cases: cases, now: time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC),
		h: command.AsyncAnalysis{Switches: asyncSwitches{off: map[uuid.UUID]bool{tenant: off}}, Catalogs: asyncCatalogs{compiled(t)},
			Engine: engine, Channels: chans, Windows: &asyncWindows{z: map[string]map[string]time.Time{}, holds: map[string]string{}},
			Cases: cases, Thresholds: th}}
}

func (a *asyncEnv) env(sender uuid.UUID, body string, state message.State, mentions ...uuid.UUID) message.Envelope {
	a.now = a.now.Add(time.Minute)
	b := body
	return message.Envelope{V: 1, Kind: message.EnvelopeKind, MessageID: uuid.New(), TenantID: a.tenant, ChannelID: uuid.New(),
		ChannelType: "party", Seq: 1, SenderID: sender, MsgKind: message.KindText, BodyDisplay: &b, Mentions: mentions,
		Moderation: message.Moderation{Decision: message.Allow, State: state}, CreatedAt: a.now}
}

func (a *asyncEnv) analyze(t *testing.T, e message.Envelope) []string {
	t.Helper()
	got, err := a.h.Analyze(context.Background(), e)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// F121 T050 (MODERATION §4, CHILD_SAFETY §8): one sender, 3 negative messages (watch hits the pipeline allowed) towards
// the same student within 24 h → one bullying case (async_analysis, Async, category bullying); the 4th message joins
// no new case; a redelivered message neither counts twice nor opens a second case (same event id).
func TestAsyncBullyingRepeat(t *testing.T) {
	a := newAsync(t, false, nil)
	sender, target := uuid.New(), uuid.New()
	first := a.env(sender, "ê zqwatch", message.StateAllowed, target)
	for range 3 { // redelivery of the same message: one member in the window
		if got := a.analyze(t, first); len(got) != 0 {
			t.Fatalf("redelivered message fired %v", got)
		}
	}
	a.analyze(t, a.env(sender, "lại zqwatch", message.StateAllowed, target))
	third := a.env(sender, "zqwatch nữa", message.StateAllowed, target)
	if got := a.analyze(t, third); !slices.Equal(got, []string{risk.SignalBullyingRepeat}) {
		t.Fatalf("third negative message: %v", got)
	}
	s, ok := a.cases.byEvent[risk.EventID(third.MessageID, risk.SignalBullyingRepeat)]
	if !ok || !s.Async || s.MessageID != third.MessageID || s.SenderID != sender || !slices.Equal(s.Reasons, []string{"bullying"}) ||
		s.TenantID != a.tenant {
		t.Fatalf("signal: %+v", s)
	}
	if got := a.analyze(t, third); !slices.Equal(got, []string{risk.SignalBullyingRepeat}) || len(a.cases.byEvent) != 1 {
		t.Fatalf("redelivered firing message: %v, %d cases", got, len(a.cases.byEvent))
	}
	if got := a.analyze(t, a.env(sender, "zqwatch zqwatch", message.StateAllowed, target)); len(got) != 0 || len(a.cases.byEvent) != 1 {
		t.Fatalf("fourth message opened another case: %v", got)
	}
	// A clean message never counts; a message without a target never counts.
	other := uuid.New()
	for range 3 {
		a.analyze(t, a.env(sender, "chào bạn", message.StateAllowed, other))
		a.analyze(t, a.env(uuid.New(), "zqwatch", message.StateAllowed))
	}
	if len(a.cases.byEvent) != 1 {
		t.Fatalf("clean or untargeted messages opened a case: %d", len(a.cases.byEvent))
	}
}

// Pile-on: 3 distinct senders whose messages the pipeline masked, towards the peer of a direct channel / a mentioned
// student within 1 h → bullying_gang.
func TestAsyncBullyingGang(t *testing.T) {
	victim := uuid.New()
	chans := asyncChannels{}
	a := newAsync(t, false, chans)
	var last []string
	for i := range 3 {
		sender := uuid.New()
		e := a.env(sender, "***", message.StateMasked)
		e.ChannelType = string(channel.Direct)
		chans[e.ChannelID] = &read.ChannelFacts{Members: channel.Members{{UserID: sender}, {UserID: victim}}}
		last = a.analyze(t, e)
		if i < 2 && len(last) != 0 {
			t.Fatalf("message %d fired %v", i, last)
		}
	}
	if !slices.Equal(last, []string{risk.SignalBullyingGang}) {
		t.Fatalf("pile-on: %v", last)
	}
}

// steps.async_analysis off for the tenant skips the bullying signals only: grooming (ADR-0078) and self-harm still run;
// a held self-harm message already has its case (chat.message_held) and opens none here.
func TestAsyncSwitchOffKeepsGroomingAndSelfHarm(t *testing.T) {
	a := newAsync(t, true, nil)
	sender, target := uuid.New(), uuid.New()
	for range 4 {
		if got := a.analyze(t, a.env(sender, "zqwatch", message.StateUnchecked, target)); len(got) != 0 {
			t.Fatalf("bullying signal with async_analysis off: %v", got)
		}
	}
	a.analyze(t, a.env(sender, "zqgroom", message.StateUnchecked, target))
	g := a.env(sender, "zqgroom đi", message.StateUnchecked)
	if got := a.analyze(t, g); !slices.Equal(got, []string{risk.SignalGrooming}) {
		t.Fatalf("grooming with async_analysis off: %v", got)
	}
	if s := a.cases.byEvent[risk.EventID(g.MessageID, risk.SignalGrooming)]; !slices.Equal(s.Reasons, []string{"grooming_scam"}) {
		t.Fatalf("grooming signal: %+v", s)
	}
	held := a.env(uuid.New(), "zqcrit", message.StateHeld)
	if got := a.analyze(t, held); len(got) != 0 {
		t.Fatalf("held self-harm message: %v", got)
	}
	shown := a.env(uuid.New(), "zqcrit", message.StateAllowed)
	if got := a.analyze(t, shown); !slices.Equal(got, []string{risk.SignalSelfHarm}) {
		t.Fatalf("delivered self-harm message: %v", got)
	}
	if s := a.cases.byEvent[risk.EventID(shown.MessageID, risk.SignalSelfHarm)]; !slices.Equal(s.Reasons, []string{"self_harm"}) {
		t.Fatalf("self-harm signal: %+v", s)
	}
}

// The thresholds come from the versioned configuration (risk_signal_thresholds, CHILD_SAFETY §8) and are complete.
func TestRiskThresholdsConfig(t *testing.T) {
	th, err := moderationcfg.RiskThresholds()
	if err != nil {
		t.Fatal(err)
	}
	if th.BullyingRepeat != (risk.Window{Count: 3, Window: 24 * time.Hour}) || th.BullyingGang != (risk.Window{Count: 3, Window: time.Hour}) ||
		th.Grooming != (risk.Window{Count: 2, Window: 24 * time.Hour}) {
		t.Fatalf("thresholds: %+v", th)
	}
	if (risk.Thresholds{}).Check() == nil {
		t.Fatal("empty thresholds accepted")
	}
}
