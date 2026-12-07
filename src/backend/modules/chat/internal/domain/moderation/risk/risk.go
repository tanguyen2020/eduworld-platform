// Package risk holds the rules of the asynchronous analysis of module chat (worker chat-moderation-async, F121 T050,
// MODERATION §4, CHILD_SAFETY §8): which messages count as negative towards a target, which carry a grooming or a
// self-harm signal, and which signals open a case. Pure rules over ids and codes: no content, no infrastructure, and
// deliberately no grade anywhere (one rule set for every grade, ADR-0020, R15).
package risk

import (
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
)

// Signals of the asynchronous analysis (metric label signal, case category through Category).
const (
	SignalBullyingRepeat = "bullying_repeat" // one sender, many negative messages towards the same student
	SignalBullyingGang   = "bullying_gang"   // many senders, negative messages towards the same student
	SignalGrooming       = "grooming"        // grooming pattern of one sender (always runs, ADR-0078)
	SignalSelfHarm       = "self_harm"       // a self-harm hit in a delivered message (any, CHILD_SAFETY §8)
)

// Category codes of the catalogue read by the analysis (MODERATION §11, CHILD_SAFETY §8).
const (
	CategoryGrooming = "grooming_scam"
	CategorySelfHarm = "self_harm"
	CategoryBullying = "bullying"
)

// Category returns the case category of a signal (safety.Classify: self_harm → p1 self_harm_signal, grooming_scam → p1,
// bullying → p2).
func Category(signal string) string {
	switch signal {
	case SignalGrooming:
		return CategoryGrooming
	case SignalSelfHarm:
		return CategorySelfHarm
	}
	return CategoryBullying
}

// AlwaysOn reports a signal computed whatever steps.async_analysis says: the switch only skips the bullying, exclusion
// and pile-on signals of a tenant (MODERATION §4, §12.1); grooming always runs (ADR-0078) and a self-harm hit is not a
// bullying signal.
func AlwaysOn(signal string) bool { return signal == SignalGrooming || signal == SignalSelfHarm }

// Window is a count within a sliding window.
type Window struct {
	Count  int
	Window time.Duration
}

// Thresholds are risk_signal_thresholds (CONFIG_DEFAULTS, owner CHILD_SAFETY §8), read from the versioned moderation
// configuration (seed/normalization).
type Thresholds struct {
	BullyingRepeat Window // ≥ 3 negative messages of one sender towards one student / 24 h
	BullyingGang   Window // ≥ 3 distinct senders of negative messages towards one student / 1 h
	Grooming       Window // ≥ 2 grooming messages of one sender / 24 h
}

// ErrThresholds: a threshold is missing or not positive (the worker refuses to start: never a silent default).
var ErrThresholds = errors.New("risk: thresholds incomplete")

// Check validates t.
func (t Thresholds) Check() error {
	for _, w := range []Window{t.BullyingRepeat, t.BullyingGang, t.Grooming} {
		if w.Count < 1 || w.Window <= 0 {
			return ErrThresholds
		}
	}
	return nil
}

// Hit is what the analysis keeps of a catalogue hit: its category and severity (never the matched term).
type Hit struct {
	Category string
	Severity string
}

// Message is one delivered or held message as the analysis sees it.
type Message struct {
	ID       uuid.UUID
	Sender   uuid.UUID
	Mentions []uuid.UUID
	Peer     *uuid.UUID // the other member of a direct channel
	State    string     // moderation_state of the envelope: allowed, masked, unchecked, held
	Codes    []string   // category codes of the pipeline decision
	Hits     []Hit      // hits of the same engine and catalogue (F116), every severity including watch
	Grooming bool       // grooming hit or grooming PII finding of the engine
	At       time.Time
}

// Assessment is what a message contributes to the windows.
type Assessment struct {
	Negative bool        // counts towards the bullying windows of its targets
	Targets  []uuid.UUID // mentioned students and the peer of a direct channel, never the sender
	Grooming bool
	SelfHarm bool // opens a self-harm case at once (a held message already has its case from chat.message_held)
}

// Assess classifies m: negative = masked or held by the pipeline, or any hit of a category other than grooming and
// self-harm (watch and low hits are allowed by the pipeline and only feed this risk score, MODERATION §4).
func Assess(m Message) Assessment {
	a := Assessment{Grooming: m.Grooming || slices.Contains(m.Codes, CategoryGrooming)}
	if m.State == "masked" || m.State == "held" {
		a.Negative = true
	}
	for _, h := range m.Hits {
		switch h.Category {
		case CategoryGrooming:
			a.Grooming = true
		case CategorySelfHarm:
			a.SelfHarm = m.State != "held"
		default:
			a.Negative = true
		}
	}
	add := func(id uuid.UUID) {
		if id != uuid.Nil && id != m.Sender && !slices.Contains(a.Targets, id) {
			a.Targets = append(a.Targets, id)
		}
	}
	for _, id := range m.Mentions {
		add(id)
	}
	if m.Peer != nil {
		add(*m.Peer)
	}
	return a
}

// EventID is the deterministic id of the case signal of a message: a redelivered message opens or finds the same case
// (OpenCaseFromSignal is idempotent by event id), idempotent by message_id.
func EventID(message uuid.UUID, signal string) uuid.UUID {
	return uuid.NewSHA1(eventNS, []byte(message.String()+"/"+signal))
}

var eventNS = uuid.MustParse("01936a00-0000-7000-8000-00000000f121")
