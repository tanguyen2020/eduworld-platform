package chatjoin

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/valkey-io/valkey-go"

	rt "github.com/tanguyen2020/eduworld-platform/src/backend/pkg/realtime"
)

// Keys of the index (key builder of module realtime, prefix ew:gateway:, VALKEY_DESIGN §3.1):
//   - ew:gateway:rt:chat:channel:<channel_id> HASH {tenant, members (JSON array), closed} — the authority: written by a
//     Lua script per event, a closed channel never gets members again (stale or redelivered chat.channel_opened);
//   - ew:gateway:rt:chat:user:<user_id> HASH channel_id → tenant_id — a hint read at the handshake, every entry is
//     checked against the channel key and dropped when stale.
//
// Every node applies every event (ordered consumer per node): all writes are idempotent.
const channelPrefix = "ew:gateway:rt:chat:channel:"

func channelKey(id uuid.UUID) string { return channelPrefix + id.String() }
func userKey(id uuid.UUID) string    { return "ew:gateway:rt:chat:user:" + id.String() }

// Outcome of Store.Apply.
type Outcome string

// Outcomes (label result of eduworld_rt_chat_channel_events_total).
const (
	Applied        Outcome = "applied"
	Stale          Outcome = "stale"           // chat.channel_opened of a channel already closed: never reopened
	TenantMismatch Outcome = "tenant_mismatch" // the channel is recorded under another tenant: event ignored
	Invalid        Outcome = "invalid"         // Parse refused the event
	Unavailable    Outcome = "unavailable"     // Valkey down: applied to the local connections only
)

var (
	// ARGV: tenant, members JSON, ttl seconds. Returns {code, previous members JSON}: 1 applied, 0 closed, -1 tenant.
	openScript = valkey.NewLuaScript(`
local t = redis.call('HGET', KEYS[1], 'tenant')
if t and t ~= ARGV[1] then return {-1, ''} end
if redis.call('HGET', KEYS[1], 'closed') == '1' then return {0, ''} end
local old = redis.call('HGET', KEYS[1], 'members') or ''
redis.call('HSET', KEYS[1], 'tenant', ARGV[1], 'members', ARGV[2], 'closed', '0')
redis.call('EXPIRE', KEYS[1], ARGV[3])
return {1, old}`)
	// ARGV: tenant, ttl seconds. Returns {code, previous members JSON}.
	closeScript = valkey.NewLuaScript(`
local t = redis.call('HGET', KEYS[1], 'tenant')
if t and t ~= ARGV[1] then return {-1, ''} end
local old = redis.call('HGET', KEYS[1], 'members') or ''
redis.call('HSET', KEYS[1], 'tenant', ARGV[1], 'members', '[]', 'closed', '1')
redis.call('EXPIRE', KEYS[1], ARGV[2])
return {1, old}`)
)

// Store is the Valkey index of the gameplay channels and their members.
type Store struct {
	C   valkey.Client
	TTL time.Duration // ws_chat_autojoin_ttl
}

func (s Store) ttl() string { return strconv.FormatInt(int64(s.TTL/time.Second), 10) }

// Apply records c: opened → members of the channel and channel in the index of every member, members no longer
// listed removed; closed → channel marked closed, every member's entry removed.
func (s Store) Apply(ctx context.Context, c Change) (Outcome, error) {
	var res []valkey.ValkeyMessage
	var err error
	if c.Opened {
		members, _ := json.Marshal(c.Members)
		res, err = openScript.Exec(ctx, s.C, []string{channelKey(c.ChannelID)}, []string{c.TenantID.String(), string(members), s.ttl()}).ToArray()
	} else {
		res, err = closeScript.Exec(ctx, s.C, []string{channelKey(c.ChannelID)}, []string{c.TenantID.String(), s.ttl()}).ToArray()
	}
	if err != nil {
		return Unavailable, fmt.Errorf("chatjoin: apply: %w", err)
	}
	if len(res) != 2 {
		return Unavailable, fmt.Errorf("chatjoin: apply: unexpected reply")
	}
	code, _ := res[0].AsInt64()
	switch code {
	case -1:
		return TenantMismatch, nil
	case 0:
		return Stale, nil
	}
	oldJSON, _ := res[1].ToString()
	var old []uuid.UUID
	if oldJSON != "" {
		_ = json.Unmarshal([]byte(oldJSON), &old)
	}
	ch, tenant := c.ChannelID.String(), c.TenantID.String()
	cmds := make(valkey.Commands, 0, 2*len(c.Members)+len(old))
	for _, m := range c.Members {
		cmds = append(cmds, s.C.B().Hset().Key(userKey(m)).FieldValue().FieldValue(ch, tenant).Build(),
			s.C.B().Expire().Key(userKey(m)).Seconds(int64(s.TTL/time.Second)).Build())
	}
	for _, m := range old {
		if !slices.Contains(c.Members, m) {
			cmds = append(cmds, s.C.B().Hdel().Key(userKey(m)).Field(ch).Build())
		}
	}
	for _, r := range s.C.DoMulti(ctx, cmds...) {
		if err := r.Error(); err != nil {
			return Applied, fmt.Errorf("chatjoin: index: %w", err)
		}
	}
	return Applied, nil
}

// maxLookup bounds the channels read at a handshake (a student is in one party and one match with its team at most;
// the rest are stale entries dropped on the way).
const maxLookup = 16

// Topics returns the fan-out channels the connection of user in tenant must hold at the handshake: open gameplay
// channels of tenant that list user as a member. Stale entries (closed, member removed, other tenant, expired channel)
// are removed from the index.
func (s Store) Topics(ctx context.Context, tenant, user uuid.UUID) ([]string, error) {
	idx, err := s.C.Do(ctx, s.C.B().Hgetall().Key(userKey(user)).Build()).AsStrMap()
	if err != nil {
		return nil, fmt.Errorf("chatjoin: index: %w", err)
	}
	var ids []uuid.UUID
	var stale []string
	for ch, t := range idx {
		id, err := uuid.Parse(ch)
		if err != nil || t != tenant.String() {
			stale = append(stale, ch)
			continue
		}
		if len(ids) < maxLookup {
			ids = append(ids, id)
		}
	}
	cmds := make(valkey.Commands, 0, len(ids))
	for _, id := range ids {
		cmds = append(cmds, s.C.B().Hmget().Key(channelKey(id)).Field("tenant", "closed", "members").Build())
	}
	var topics []string
	for i, r := range s.C.DoMulti(ctx, cmds...) {
		vals, err := r.ToArray()
		if err != nil {
			return nil, fmt.Errorf("chatjoin: channel: %w", err)
		}
		var f [3]string
		for j := 0; j < 3 && j < len(vals); j++ {
			f[j], _ = vals[j].ToString()
		}
		var members []uuid.UUID
		_ = json.Unmarshal([]byte(f[2]), &members)
		if f[0] != tenant.String() || f[1] == "1" || !slices.Contains(members, user) {
			stale = append(stale, ids[i].String())
			continue
		}
		topics = append(topics, rt.ChatFanoutChannel(ids[i].String()))
	}
	if len(stale) > 0 {
		_ = s.C.Do(ctx, s.C.B().Hdel().Key(userKey(user)).Field(stale...).Build()).Error()
	}
	return topics, nil
}

// channelFields are the fields of a channel key read to check a subscription: tenant, closed, members (JSON). A missing
// key reads as three empty strings.
type channelFields [3]string

// keepOnResume decides whether a chat topic saved in the resume meta of user in tenant may be subscribed again
// (REALTIME_ARCHITECTURE §5.0.1, §9): a channel known to the index is kept only while it is open, recorded under the
// connection's tenant and lists user as a member (closed while the student was away, member removed or other tenant →
// dropped); a channel the index does not know is kept unless it was auto-joined from the index (auto): a gameplay
// channel that can no longer be verified is dropped, the client joins again through chat.channel.join (policy of
// module chat), while a channel granted by a module reply (club, direct, world) was never in the index.
func keepOnResume(tenant, user uuid.UUID, f channelFields, auto bool) bool {
	if f[0] == "" {
		return !auto
	}
	var members []uuid.UUID
	_ = json.Unmarshal([]byte(f[2]), &members)
	return f[0] == tenant.String() && f[1] != "1" && slices.Contains(members, user)
}

// Resumable filters the topics saved in the resume meta of user in tenant (F090 T043 follow-up): every chat fan-out
// topic is checked against its channel key (keepOnResume, auto = auto-joined topics of the logical connection); other
// topics (party, room) are returned as they are. It returns the topics to subscribe again and the number dropped; a
// Valkey error is returned as is (the caller fails the resume: nothing unverified is restored).
func (s Store) Resumable(ctx context.Context, tenant, user uuid.UUID, topics, auto []string) ([]string, int, error) {
	var chats []string
	keep := make([]string, 0, len(topics))
	for _, t := range topics {
		if kind, _ := rt.ParseTopic(t); kind == rt.TopicChat {
			chats = append(chats, t)
			continue
		}
		keep = append(keep, t)
	}
	if len(chats) == 0 {
		return keep, 0, nil
	}
	cmds := make(valkey.Commands, 0, len(chats))
	for _, t := range chats {
		_, id := rt.ParseTopic(t)
		cmds = append(cmds, s.C.B().Hmget().Key(channelPrefix+id).Field("tenant", "closed", "members").Build())
	}
	dropped := 0
	for i, r := range s.C.DoMulti(ctx, cmds...) {
		vals, err := r.ToArray()
		if err != nil {
			return nil, 0, fmt.Errorf("chatjoin: resume check: %w", err)
		}
		var f channelFields
		for j := 0; j < len(f) && j < len(vals); j++ {
			f[j], _ = vals[j].ToString() // a missing field (nil) stays ""
		}
		if keepOnResume(tenant, user, f, slices.Contains(auto, chats[i])) {
			keep = append(keep, chats[i])
		} else {
			dropped++
		}
	}
	return keep, dropped, nil
}
