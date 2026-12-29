package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/moderation"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/moderation/safety"
)

// SpamWindow is the Valkey state of the spam step (MODERATION §3.4; VALKEY_DESIGN ew:chat:spam:*): fingerprints only,
// never the content (R14).
type SpamWindow interface {
	// Record counts the message: identical fingerprints of the sender in this channel within SpamRepeatWindow and
	// distinct channels with this fingerprint within SpamChannelWindow (the current message included).
	Record(ctx context.Context, user, channel uuid.UUID, fingerprint string, now time.Time) (moderation.SpamCounts, error)
	// Block counts one blocked message of the sender and returns the blocks within SpamViolationWindow.
	Block(ctx context.Context, user uuid.UUID, now time.Time) (int, error)
}

// Sanction is an active restriction of a sender (chat.sanctions).
type Sanction struct {
	ID        uuid.UUID  `json:"sanction_id"`
	Type      string     `json:"type"`
	Scope     string     `json:"scope"`
	ChannelID *uuid.UUID `json:"channel_id,omitempty"`
	EndsAt    *time.Time `json:"ends_at,omitempty"`
}

// Applies reports a sanction that refuses a message of channel at now (mute; scope all or this channel).
func (s Sanction) Applies(channel uuid.UUID, now time.Time) bool {
	if s.EndsAt != nil && !now.Before(*s.EndsAt) {
		return false
	}
	if s.Type != "mute" {
		return false
	}
	return s.Scope == "all" || (s.ChannelID != nil && *s.ChannelID == channel)
}

// Refusal returns the problem code refusing a message of kind in channel (of channelType) at now, "" when the
// sanction does not restrict it: mute → CHAT_MUTED, restrict_text → CHAT_KIND_NOT_ALLOWED (quick messages only),
// restrict_dm → CHAT_NOT_ALLOWED in direct channels (F121-AC-14, MODERATION §7). Whatever the switches.
func (s Sanction) Refusal(channel uuid.UUID, kind, channelType string, now time.Time) string {
	if s.EndsAt != nil && !now.Before(*s.EndsAt) {
		return ""
	}
	scope := s.Scope == "all" || (s.ChannelID != nil && *s.ChannelID == channel)
	return string(safety.Refuse(s.Type, scope, kind, channelType))
}

// SanctionCache is ew:chat:sanction:<user_id> (TTL = ends_at): the active mutes of a user, rebuilt from PostgreSQL.
type SanctionCache interface {
	// Load returns the cached list, else what load returns, cached for its duration unless Invalidate came in between.
	Load(ctx context.Context, user uuid.UUID, load func(ctx context.Context) ([]Sanction, time.Duration, error)) ([]Sanction, error)
	// Set replaces whatever is cached (a mute PostgreSQL could not store).
	Set(ctx context.Context, user uuid.UUID, list []Sanction, ttl time.Duration) error
	Invalidate(ctx context.Context, user uuid.UUID) error
}

// DecisionRecord is one row of the decision log chat.moderation_decisions: metadata only, no content (F116-AC-09, R14).
type DecisionRecord struct {
	DecisionID             uuid.UUID
	TenantID               uuid.UUID
	ChannelID              uuid.UUID
	MessageID              *uuid.UUID
	SenderID               uuid.UUID
	Decision               string
	CategoryCodes          []string
	StepsRun               []string
	StepsSkipped           []string
	CatalogVersionPlatform *int64
	CatalogVersionTenant   *int64
	SwitchSnapshotID       *uuid.UUID
	LatencyMS              int
	CreatedAt              time.Time
}

// DecisionLog writes the decisions of blocked messages (no envelope exists for them, research R2): buffered, batched,
// best effort with a metric when dropped. Decisions of stored messages are written by chat-persister.
type DecisionLog interface {
	Record(ctx context.Context, d DecisionRecord)
}

// ModerationMetrics are the metrics of the pipeline (labels without user or content, R14).
type ModerationMetrics interface {
	// FilterDuration observes one stage of the synchronous pipeline (sanctions, catalog, spam, evaluate) and the whole
	// pipeline (total): eduworld_chat_filter_duration_seconds{stage} (MONITORING §3).
	FilterDuration(stage string, d time.Duration)
	Match(category, action string)
	Unchecked(tenant uuid.UUID)
	RE2Timeouts(n int)
	DecisionDropped()
}

// JobLock is a lease taken by one replica for one run of a job (ew:lock:job:<name>).
type JobLock interface {
	Acquire(ctx context.Context, name string, ttl time.Duration) (bool, error)
}

// RiskWindows are the sliding windows of chat-moderation-async (Valkey, TTL ≥ the window; MODERATION §4): members are
// message or sender ids, scores the message time, so a redelivered message never counts twice (idempotent by
// message_id). No content is kept. key is opaque to the adapter (built by the use case, tenant first).
type RiskWindows interface {
	// Add records member at at in the window key and returns the members within [at-window, at].
	Add(ctx context.Context, key, member string, at time.Time, window time.Duration) (int, error)
	// Holder returns the message holding the signal key ("" when none) and Hold records it for ttl when free (a signal
	// fires once per window and subject; the message that fired keeps it on redelivery).
	Holder(ctx context.Context, key string) (string, error)
	Hold(ctx context.Context, key, message string, ttl time.Duration) error
}

// AsyncMetrics are the metrics of chat-moderation-async (no tenant, no user label).
type AsyncMetrics interface {
	Analyzed(result string)
	Signal(signal string)
	Lag(d time.Duration)
}
