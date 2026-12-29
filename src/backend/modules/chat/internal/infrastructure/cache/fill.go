package cache

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/valkey-io/valkey-go"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
)

// A cached value is read from PostgreSQL, then stored: a change committed in between invalidates before the old value is
// stored, which would then hide the change until its TTL. So an invalidation leaves a mark instead of a missing key, and a
// value is only stored over what its reader found before it read PostgreSQL.
const (
	markPrefix = "!"
	// markTTL outlives any read of PostgreSQL that started before the invalidation.
	markTTL = time.Minute
)

func newMark() string { return markPrefix + ids.New().String() }

func isMark(raw string) bool { return strings.HasPrefix(raw, markPrefix) }

// fill: KEYS key; ARGV what the reader found ("": no key), value, ttl_ms.
var fill = valkey.NewLuaScript(`
if (redis.call('GET', KEYS[1]) or '') ~= ARGV[1] then return 0 end
redis.call('SET', KEYS[1], ARGV[2], 'PX', ARGV[3])
return 1`)

func fillString(ctx context.Context, c valkey.Client, key, found, value string, ttl time.Duration) error {
	return fill.Exec(ctx, c, []string{key}, []string{found, value, strconv.FormatInt(ttl.Milliseconds(), 10)}).Error()
}

func markString(ctx context.Context, c valkey.Client, keys ...string) error {
	cmds := make(valkey.Commands, len(keys)) // one key per command: no cross-slot command in a cluster
	for i, k := range keys {
		cmds[i] = c.B().Set().Key(k).Value(newMark()).Px(markTTL).Build()
	}
	for _, r := range c.DoMulti(ctx, cmds...) {
		if err := r.Error(); err != nil {
			return err
		}
	}
	return nil
}
