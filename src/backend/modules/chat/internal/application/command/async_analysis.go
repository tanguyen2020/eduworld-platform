package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/service"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/channel"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/message"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/moderation"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/moderation/risk"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
)

// Results of one analysis (metric eduworld_chat_async_analysis_total{result}).
const (
	AsyncAnalyzed = "analyzed"
	AsyncSkipped  = "skipped"
)

// AsyncSwitches resolves the effective moderation switches of a tenant (service.Switches: all on without data).
type AsyncSwitches interface {
	Effective(ctx context.Context, tenant uuid.UUID) (moderation.Effective, uuid.UUID)
}

// AsyncCatalogs returns the compiled catalogue in force for a tenant (service.Catalogs, the one of the send path).
type AsyncCatalogs interface {
	Get(ctx context.Context, tenant uuid.UUID) (service.CatalogView, error)
}

// AsyncChannels returns the facts of a channel (service.Facts: the peer of a direct channel).
type AsyncChannels interface {
	Channel(ctx context.Context, tenant, id uuid.UUID) (*read.ChannelFacts, error)
}

// SignalCaseOpener opens the case of a signal (Safety.OpenCaseFromSignal, idempotent by event id).
type SignalCaseOpener interface {
	OpenCaseFromSignal(ctx context.Context, s Signal) (uuid.UUID, error)
}

// AsyncAnalysis is the use case of the worker chat-moderation-async (profile worker-chat, F121 T050, MODERATION §4,
// CHILD_SAFETY §8): for every message JetStream acked (the durable consumer "moderation" of CHAT_MESSAGES, R25) it runs
// the same engine and catalogue as the send path (F116) without changing the message, feeds the sliding windows of its
// targets and opens a case through OpenCaseFromSignal (source async_analysis, p2; p1 for a p1 category; self_harm →
// self_harm_signal) when a risk_signal_thresholds value is reached. steps.async_analysis off for the tenant skips the
// bullying signals only; grooming and self-harm always run (ADR-0078). One rule set for every grade (R15: no grade is
// read). Never a sanction beyond the hold of a p1 case; never content in logs, metrics or Valkey (R14).
type AsyncAnalysis struct {
	Switches   AsyncSwitches
	Catalogs   AsyncCatalogs
	Engine     *moderation.Engine
	Channels   AsyncChannels
	Windows    port.RiskWindows
	Cases      SignalCaseOpener
	Thresholds risk.Thresholds
	Metrics    port.AsyncMetrics // nil: none
	Now        func() time.Time
}

func (h AsyncAnalysis) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// Analyze analyses one acked message and returns the signals that opened (or found) a case. An error is retryable: the
// worker redelivers the message, and the windows and cases stay exact (idempotent by message_id).
func (h AsyncAnalysis) Analyze(ctx context.Context, e message.Envelope) (signals []string, err error) {
	ctx, done := observability.UseCase(ctx, "chat.command.AnalyzeMessage")
	defer func() { done(err) }()
	if e.RecalledAt != nil {
		h.analyzed(AsyncSkipped, e)
		return nil, nil
	}
	sw, _ := h.Switches.Effective(ctx, e.TenantID)
	m := risk.Message{ID: e.MessageID, Sender: e.SenderID, Mentions: e.Mentions, State: string(e.Moderation.State),
		Codes: e.Moderation.CategoryCodes, At: e.CreatedAt}
	if text := analysedText(e); text != "" {
		cat, err := h.Catalogs.Get(ctx, e.TenantID)
		if err != nil {
			return nil, err
		}
		out := h.Engine.Evaluate(moderation.Input{View: h.Engine.View(text), Mentions: len(e.Mentions), Switches: sw,
			Categories: cat.Categories, Catalog: cat.Parts})
		for _, hit := range out.Hits {
			m.Hits = append(m.Hits, risk.Hit{Category: hit.CategoryCode, Severity: hit.Severity})
		}
		m.Grooming = out.Grooming
	}
	if e.ChannelType == string(channel.Direct) {
		facts, err := h.Channels.Channel(ctx, e.TenantID, e.ChannelID)
		if err != nil {
			return nil, err
		}
		if facts != nil {
			for _, id := range facts.Members.ActiveIDs() {
				if id != e.SenderID {
					peer := id
					m.Peer = &peer
				}
			}
		}
	}
	a := risk.Assess(m)
	type fired struct{ signal, subject string }
	var due []fired
	if a.SelfHarm {
		due = append(due, fired{risk.SignalSelfHarm, e.MessageID.String()})
	}
	tenant, sender, at := e.TenantID.String(), e.SenderID.String(), e.CreatedAt
	if a.Grooming {
		n, err := h.Windows.Add(ctx, tenant+":groom:"+sender, e.MessageID.String(), at, h.Thresholds.Grooming.Window)
		if err != nil {
			return nil, err
		}
		if n >= h.Thresholds.Grooming.Count {
			due = append(due, fired{risk.SignalGrooming, sender})
		}
	}
	if a.Negative && sw.On(moderation.StepAsyncAnalysis) {
		for _, t := range a.Targets {
			target := t.String()
			n, err := h.Windows.Add(ctx, tenant+":rep:"+sender+":"+target, e.MessageID.String(), at, h.Thresholds.BullyingRepeat.Window)
			if err != nil {
				return nil, err
			}
			if n >= h.Thresholds.BullyingRepeat.Count {
				due = append(due, fired{risk.SignalBullyingRepeat, sender + ":" + target})
			}
			if n, err = h.Windows.Add(ctx, tenant+":gang:"+target, sender, at, h.Thresholds.BullyingGang.Window); err != nil {
				return nil, err
			}
			if n >= h.Thresholds.BullyingGang.Count {
				due = append(due, fired{risk.SignalBullyingGang, target})
			}
		}
	}
	for _, f := range due {
		ok, err := h.open(ctx, e, f.signal, f.subject)
		if err != nil {
			return signals, err
		}
		if ok {
			signals = append(signals, f.signal)
		}
	}
	h.analyzed(AsyncAnalyzed, e)
	return signals, nil
}

// open opens the case of signal unless another message already fired it for subject within its window (one case per
// window and subject; the message that fired keeps it, so a redelivery reopens nothing: the event id is the same).
func (h AsyncAnalysis) open(ctx context.Context, e message.Envelope, signal, subject string) (bool, error) {
	key := e.TenantID.String() + ":" + signal + ":" + subject
	ttl := h.window(signal)
	if signal != risk.SignalSelfHarm {
		holder, err := h.Windows.Holder(ctx, key)
		if err != nil {
			return false, err
		}
		if holder != "" && holder != e.MessageID.String() {
			return false, nil
		}
	}
	if _, err := h.Cases.OpenCaseFromSignal(ctx, Signal{EventID: risk.EventID(e.MessageID, signal), TenantID: e.TenantID,
		MessageID: e.MessageID, ChannelID: e.ChannelID, ChannelType: e.ChannelType, SenderID: e.SenderID,
		Reasons: []string{risk.Category(signal)}, Async: true, At: e.CreatedAt}); err != nil {
		return false, err
	}
	if signal != risk.SignalSelfHarm {
		if err := h.Windows.Hold(ctx, key, e.MessageID.String(), ttl); err != nil {
			return false, err
		}
	}
	if h.Metrics != nil {
		h.Metrics.Signal(signal)
	}
	return true, nil
}

func (h AsyncAnalysis) window(signal string) time.Duration {
	switch signal {
	case risk.SignalGrooming:
		return h.Thresholds.Grooming.Window
	case risk.SignalBullyingGang:
		return h.Thresholds.BullyingGang.Window
	}
	return h.Thresholds.BullyingRepeat.Window
}

func (h AsyncAnalysis) analyzed(result string, e message.Envelope) {
	if h.Metrics == nil {
		return
	}
	h.Metrics.Analyzed(result)
	if result == AsyncAnalyzed {
		h.Metrics.Lag(h.now().Sub(e.CreatedAt))
	}
}

// analysedText is the original text of a text message (the evidence body; quick messages, stickers and GIFs are
// catalogue items checked at send time and only count through their moderation state).
func analysedText(e message.Envelope) string {
	if e.MsgKind != message.KindText {
		return ""
	}
	if b := e.Body(); b != nil {
		return *b
	}
	return ""
}
