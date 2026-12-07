// Package moderationasync is the worker chat-moderation-async (profile worker-chat, ADR-0074, ADR-0035, F121 T050): the
// durable pull consumer "moderation" of CHAT_MESSAGES (ew.chat.*.msg.*) reads only what JetStream acked (R25) and runs
// the asynchronous analysis (command.AsyncAnalysis) of each message; a message is acked after its analysis, redelivered
// with a backoff on a transient error and, past max_deliver, dead-lettered to ew.dlq.chat.moderation with ids only
// (R14). It never changes, stores or logs the content of a message.
package moderationasync

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/message"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/natsstream"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/natsx"
)

// Name is the consumer name (infra.dead_letters, background registry); Durable the JetStream durable (CHAT_SYSTEM §5.3).
const (
	Name    = "chat.moderation_async"
	Durable = "moderation"
)

// Results counted besides the use case's own (eduworld_chat_async_analysis_total{result}).
const (
	ResultRetry      = "retry"
	ResultDeadLetter = "dead_letter"
	ResultInvalid    = "invalid"
)

// Analyzer is the use case (command.AsyncAnalysis).
type Analyzer interface {
	Analyze(ctx context.Context, e message.Envelope) ([]string, error)
}

// Counter counts a result of the worker (observability.Async.Analyzed).
type Counter func(result string)

// Options configure the worker (EVENT_DESIGN §4.10 ack_wait, max_deliver of the chat consumers).
type Options struct {
	JS         jetstream.JetStream
	Analyzer   Analyzer
	DB         *sql.DB // <module>_app: infra.dead_letters
	Batch      int
	Wait       time.Duration
	MaxDeliver int
	AckWait    time.Duration
	Backoff    time.Duration
	Stream     natsstream.StreamOptions
	Count      Counter // nil: none
	Logger     *slog.Logger
}

// Worker is chat-moderation-async.
type Worker struct {
	o    Options
	cons jetstream.Consumer
}

// New creates (or updates) the durable consumer.
func New(ctx context.Context, o Options) (*Worker, error) {
	if o.JS == nil || o.Analyzer == nil || o.DB == nil {
		return nil, errors.New("moderation-async: JetStream, use case and database are required")
	}
	if o.Batch <= 0 {
		o.Batch = 100
	}
	if o.Wait <= 0 {
		o.Wait = 200 * time.Millisecond
	}
	if o.MaxDeliver <= 0 {
		o.MaxDeliver = 5
	}
	if o.AckWait <= 0 {
		o.AckWait = 30 * time.Second
	}
	if o.Backoff <= 0 {
		o.Backoff = time.Second
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	w := &Worker{o: o}
	if err := w.ensure(ctx); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *Worker) ensure(ctx context.Context) error {
	cons, err := w.o.JS.CreateOrUpdateConsumer(ctx, natsstream.StreamName, jetstream.ConsumerConfig{Durable: Durable,
		FilterSubject: natsstream.PersisterFilter, AckPolicy: jetstream.AckExplicitPolicy, AckWait: w.o.AckWait,
		MaxDeliver: w.o.MaxDeliver + 1, MaxAckPending: 20 * w.o.Batch, DeliverPolicy: jetstream.DeliverAllPolicy})
	if err != nil {
		return fmt.Errorf("moderation-async: consumer: %w", err)
	}
	w.cons = cons
	return nil
}

func (w *Worker) count(result string) {
	if w.o.Count != nil {
		w.o.Count(result)
	}
}

// Run fetches and analyses batches until ctx ends.
func (w *Worker) Run(ctx context.Context) error {
	for ctx.Err() == nil {
		if _, err := w.RunOnce(ctx); err != nil && ctx.Err() == nil {
			w.o.Logger.WarnContext(ctx, "chat moderation-async fetch failed", "error", err)
			select {
			case <-ctx.Done():
			case <-time.After(w.o.Backoff):
			}
			if errors.Is(err, jetstream.ErrConsumerNotFound) || errors.Is(err, jetstream.ErrStreamNotFound) ||
				errors.Is(err, jetstream.ErrConsumerDeleted) || errors.Is(err, nats.ErrNoResponders) {
				if err := natsstream.EnsureStream(ctx, w.o.JS, w.o.Stream); err == nil {
					_ = w.ensure(ctx)
				}
			}
		}
	}
	return nil
}

// RunOnce fetches one batch and handles it; it returns the number of messages acked (tests).
func (w *Worker) RunOnce(ctx context.Context) (int, error) {
	batch, err := w.cons.Fetch(w.o.Batch, jetstream.FetchMaxWait(max(w.o.Wait, 10*time.Millisecond)))
	if err != nil {
		return 0, err
	}
	acked, n := 0, 0
	for m := range batch.Messages() {
		n++
		if w.handle(ctx, m) {
			acked++
		}
	}
	if err := batch.Error(); err != nil && !errors.Is(err, nats.ErrTimeout) && n == 0 {
		return 0, err
	}
	return acked, nil
}

// handle analyses one message: ack after the analysis, retry with a backoff, dead letter past max_deliver.
func (w *Worker) handle(ctx context.Context, m jetstream.Msg) bool {
	var e message.Envelope
	if err := json.Unmarshal(m.Data(), &e); err != nil || e.Check() != nil {
		// chat-persister dead-letters an invalid envelope already (one record per message): terminate here.
		w.count(ResultInvalid)
		_ = m.Term()
		return false
	}
	if _, err := w.o.Analyzer.Analyze(ctx, e); err != nil {
		if delivered(m) >= uint64(w.o.MaxDeliver) {
			w.deadLetter(ctx, m, e, err.Error())
			return false
		}
		w.count(ResultRetry)
		w.o.Logger.WarnContext(ctx, "chat moderation-async: analysis retried", "message_id", e.MessageID, "error", err)
		_ = m.NakWithDelay(min(time.Duration(delivered(m))*w.o.Backoff, 30*time.Second))
		return false
	}
	return m.Ack() == nil
}

func delivered(m jetstream.Msg) uint64 {
	md, err := m.Metadata()
	if err != nil || md.NumDelivered == 0 {
		return 1
	}
	return md.NumDelivered
}

// deadLetter publishes the envelope to ew.dlq.chat.moderation (DLQ_CHAT, replayable), records infra.dead_letters with
// ids and decision only (R14) and terminates the message.
func (w *Worker) deadLetter(ctx context.Context, m jetstream.Msg, e message.Envelope, reason string) {
	w.count(ResultDeadLetter)
	dl := ids.New()
	dlq := nats.NewMsg(natsx.DLQSubject("chat", Durable))
	dlq.Data = m.Data()
	dlq.Header.Set(natsx.HeaderOriginalSubject, m.Subject())
	dlq.Header.Set(natsx.HeaderDeadLetterConsumer, Name)
	if _, err := w.o.JS.PublishMsg(ctx, dlq, jetstream.WithMsgID(dl.String())); err != nil {
		w.o.Logger.ErrorContext(ctx, "chat moderation-async: dlq publish failed", "error", err)
		_ = m.NakWithDelay(time.Minute)
		return
	}
	payload, _ := json.Marshal(map[string]any{"message_id": e.MessageID, "tenant_id": e.TenantID, "channel_id": e.ChannelID,
		"seq": e.Seq, "sender_id": e.SenderID, "msg_kind": e.MsgKind, "moderation_state": e.Moderation.State})
	if len(reason) > 1000 {
		reason = reason[:1000]
	}
	// infra.* is exempt from the tenant rules (ADR-0089 §4): the dead letter keeps ids only, never the content.
	if _, err := w.o.DB.ExecContext(ctx, `INSERT INTO infra.dead_letters (dead_letter_id, stream, consumer, event_id, event_type,
		payload, error, delivery_count) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, dl, natsstream.StreamName, Name, e.MessageID,
		"chat.message", payload, reason, int(delivered(m))); err != nil {
		w.o.Logger.ErrorContext(ctx, "chat moderation-async: dead letter insert failed", "error", err)
	}
	w.o.Logger.WarnContext(ctx, "chat message analysis dead-lettered", "consumer", Name, "message_id", e.MessageID)
	_ = m.Term()
}
