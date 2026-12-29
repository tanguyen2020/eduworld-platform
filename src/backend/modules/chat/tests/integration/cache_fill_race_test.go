//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/valkey-io/valkey-go"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/service"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/cache"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

type directRead struct{}

func (directRead) InTenantRead(ctx context.Context, _ tenancy.Scope, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// sanctionedMeanwhile answers with the rows from before a moderator mutes the student, whose commit and invalidation
// come before the answer is cached.
type sanctionedMeanwhile struct {
	read.ModerationReader
	mute func()
	rows []read.SanctionRow
}

func (r *sanctionedMeanwhile) ActiveSanctions(context.Context, uuid.UUID, uuid.UUID, time.Time) ([]read.SanctionRow, error) {
	before := r.rows
	if r.mute != nil {
		r.mute()
		r.mute = nil
		r.rows = []read.SanctionRow{{ID: uuid.New(), Type: "mute", Scope: "all"}}
	}
	return before, nil
}

// F115-AC-11, F116-AC-08, F095-AC-20 — a value read before a change must not be cached after the invalidation of the
// change: a student who just joined a party stayed out of its chat, a muted one could go on writing (up to one hour) and
// a removed friend went on seeing the presence.
func TestCacheFillLosesToInvalidation(t *testing.T) {
	ctx := context.Background()
	_, addr := testkit.StartValkey(ctx, t)
	vk, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{addr}, DisableCache: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vk.Close)

	t.Run("facts", func(t *testing.T) {
		f, value := cache.Facts{C: vk, StaleTTL: time.Hour}, `"without the new member"`
		get := func(during func()) string {
			t.Helper()
			v, err := f.Get(ctx, "chan:x", time.Minute, func(context.Context) ([]byte, error) {
				before := value
				during()
				return []byte(before), nil
			})
			if err != nil {
				t.Fatal(err)
			}
			return string(v)
		}
		change := func(v string) func() {
			return func() {
				value = v
				if err := f.Invalidate(ctx, "chan:x"); err != nil {
					t.Fatal(err)
				}
			}
		}
		none := func() {}
		get(change(`"with the new member"`)) // nothing cached before
		if v := get(none); v != `"with the new member"` {
			t.Fatalf("after the change: %s", v)
		}
		value = `"not read: cached"`
		if v := get(none); v != `"with the new member"` {
			t.Fatalf("not cached any more: %s", v)
		}
		change(`"a"`)()
		get(change(`"b"`)) // invalidated twice
		if v := get(none); v != `"b"` {
			t.Fatalf("after the second change: %s", v)
		}
	})

	t.Run("friends", func(t *testing.T) {
		user, old, c := uuid.New(), uuid.New(), cache.Friends{C: vk, TTL: time.Minute}
		ids := []uuid.UUID{old}
		get := func(during func()) int {
			t.Helper()
			out, err := c.Load(ctx, user, func(context.Context) ([]uuid.UUID, error) {
				before := ids
				during()
				return before, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			return len(out)
		}
		unfriend := func() {
			ids = nil
			if err := c.Invalidate(ctx, user); err != nil {
				t.Fatal(err)
			}
		}
		get(unfriend)
		if n := get(func() {}); n != 0 {
			t.Fatalf("%d friends after the end of the friendship", n)
		}
		ids = []uuid.UUID{old, uuid.New()}
		if n := get(func() {}); n != 0 {
			t.Fatal("the empty list is not cached")
		}
	})

	t.Run("sanctions", func(t *testing.T) {
		tenant, user, c := uuid.New(), uuid.New(), cache.Sanctions{C: vk}
		r := &sanctionedMeanwhile{mute: func() {
			if err := c.Invalidate(ctx, user); err != nil {
				t.Fatal(err)
			}
		}}
		s := service.Sanctions{Read: directRead{}, Reader: r, Cache: c}
		if _, err := s.Active(ctx, tenant, user, time.Now()); err != nil {
			t.Fatal(err)
		}
		list, err := s.Active(ctx, tenant, user, time.Now())
		if err != nil || len(list) != 1 || list[0].Type != "mute" {
			t.Fatalf("the mute is hidden by the cache: %v %v", list, err)
		}
		r.rows = nil
		if list, _ = s.Active(ctx, tenant, user, time.Now()); len(list) != 1 {
			t.Fatal("the sanctions are not cached any more")
		}
	})
}
