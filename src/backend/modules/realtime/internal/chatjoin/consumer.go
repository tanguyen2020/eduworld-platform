package chatjoin

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go/jetstream"
)

// Consumer reads chat.channel_opened / chat.channel_closed of EVT_CHAT on one gateway node. It uses an ordered consumer
// (ephemeral, deliver-new) like the Principal invalidator of pkg/natsx: every node sees every event in stream order
// and applies it to its own connections; a node that restarts has no connection left to update, and the connections
// that come back find the channel in the Valkey index written by the other nodes.
type Consumer struct {
	JS jetstream.JetStream
	// Handle applies one event (raw envelope); it must not block for long (it runs on the consume goroutine).
	Handle func(ctx context.Context, data []byte)
}

// Run consumes until ctx ends; it returns an error when the consumer cannot be created (stream EVT_CHAT not created
// yet by worker-events, NATS down): the module worker supervisor restarts it with backoff.
func (c Consumer) Run(ctx context.Context) error {
	cons, err := c.JS.OrderedConsumer(ctx, Stream, jetstream.OrderedConsumerConfig{
		FilterSubjects: Subjects, DeliverPolicy: jetstream.DeliverNewPolicy,
	})
	if err != nil {
		return fmt.Errorf("chatjoin: consumer: %w", err)
	}
	cc, err := cons.Consume(func(m jetstream.Msg) { c.Handle(ctx, m.Data()) },
		jetstream.ConsumeErrHandler(func(_ jetstream.ConsumeContext, err error) {
			slog.WarnContext(ctx, "realtime: chat channel consumer", "error", err)
		}))
	if err != nil {
		return fmt.Errorf("chatjoin: consume: %w", err)
	}
	defer cc.Stop()
	select {
	case <-ctx.Done():
		return nil
	case <-cc.Closed(): // the ordered consumer gave up (stream deleted…): restarted by the supervisor
		return fmt.Errorf("chatjoin: consumer closed")
	}
}
