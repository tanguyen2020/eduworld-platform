package conn

import (
	"context"
	"log/slog"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/realtime/internal/chatjoin"
)

// HandleChatEvent applies one chat.channel_opened / chat.channel_closed envelope of EVT_CHAT to the Valkey index and to
// the local connections (F090 T043): an open channel is subscribed for every connected member of the event tenant
// and unsubscribed for any other local connection that holds it (member removed); a closed channel is unsubscribed
// everywhere. Idempotent: a redelivered event changes nothing, a stale chat.channel_opened never reopens a closed
// channel.
func (m *Manager) HandleChatEvent(ctx context.Context, data []byte) {
	c, err := chatjoin.Parse(data)
	if err != nil {
		m.metrics.ChatChannelEvents.WithLabelValues("unknown", string(chatjoin.Invalid)).Inc()
		slog.WarnContext(ctx, "realtime: chat channel event refused")
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := m.chats.Apply(cctx, c)
	if err != nil { // Valkey down (Unavailable): the local connections are still updated; the index heals with the next event
		slog.WarnContext(ctx, "realtime: chat channel index not updated", "event", c.Event(), "error", err)
	}
	m.metrics.ChatChannelEvents.WithLabelValues(c.Event(), string(out)).Inc()
	switch out {
	case chatjoin.TenantMismatch:
		slog.WarnContext(ctx, "realtime: chat channel event of another tenant ignored", "channel_type", c.Type)
		return
	case chatjoin.Stale: // opened after closed: the channel stays closed for every connection
		c.Opened, c.Members = false, nil
	}
	topic := c.Topic()
	for _, s := range m.sessions() {
		if c.Joins(s.caller.TenantID, s.caller.UserID) {
			s.grant([]string{topic}, nil)
		} else if s.holds(topic) {
			s.grant(nil, []string{topic})
		}
	}
}

// chatAutoJoin subscribes a new connection to the open gameplay channels it is a member of (index of the Valkey
// store), so a student who connects after chat.channel_opened is joined like the ones already online.
func (s *Session) chatAutoJoin(ctx context.Context) {
	topics, err := s.m.chats.Topics(ctx, s.caller.TenantID, s.caller.UserID)
	if err != nil {
		slog.WarnContext(ctx, "realtime: chat auto-join lookup failed", "error", err) // the client can still join
		return
	}
	if len(topics) > 0 {
		s.grant(topics, nil)
	}
}

// holds reports whether the connection is subscribed to topic.
func (s *Session) holds(topic string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.topics[topic]
	return ok
}

// grant applies topics granted outside a command reply (chat channel events) like applySubs; a connection that ended
// meanwhile releases them again so no receiver is left in the hub.
func (s *Session) grant(sub, unsub []string) {
	if s.ctx.Err() != nil {
		return
	}
	if len(sub) > 0 {
		s.mu.Lock()
		for _, t := range sub {
			s.auto[t] = struct{}{} // auto-joined: checked against the index again on resume
		}
		s.mu.Unlock()
	}
	s.applySubs(sub, unsub)
	if s.ctx.Err() != nil {
		for _, t := range sub {
			s.m.hub.Unsubscribe(context.Background(), t, s)
		}
	}
}
