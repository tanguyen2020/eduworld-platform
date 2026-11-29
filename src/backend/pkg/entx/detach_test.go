package entx

import (
	"context"
	"database/sql"
	"testing"
)

// Detach (fix 2026-11-29): a UnitOfWork of another module opened under a detached context starts its own transaction on
// its own pool instead of joining the caller's (a facade callee inside a consumer transaction ran its SQL on the caller's
// database). Without Detach, Do joins the transaction of ctx (same module, nested use cases).
func TestDetach(t *testing.T) {
	ctx := context.Background()
	if Detach(ctx) != ctx {
		t.Fatal("no transaction: ctx unchanged")
	}
	da, db := &fakeDriver{}, &fakeDriver{}
	poolA, poolB := sql.OpenDB(fakeConnector{d: da}), sql.OpenDB(fakeConnector{d: db})
	defer func() { _ = poolA.Close(); _ = poolB.Close() }()
	a, err := NewUnitOfWork(Options{Module: "identity", DBs: DBs{App: poolA, Platform: poolA}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewUnitOfWork(Options{Module: "learning", DBs: DBs{App: poolB, Platform: poolB}})
	if err != nil {
		t.Fatal(err)
	}
	type key struct{}
	err = a.Do(context.WithValue(ctx, key{}, "kept"), func(ctx context.Context) error {
		outer, _ := Tx(ctx)
		if err := b.Do(ctx, func(ctx context.Context) error { // joins: same transaction object
			if tx, _ := Tx(ctx); tx != outer {
				t.Fatal("without Detach the unit of work joins the transaction of ctx")
			}
			return nil
		}); err != nil {
			return err
		}
		d := Detach(ctx)
		if InWriteTx(d) || d.Value(key{}) != "kept" {
			t.Fatal("Detach must drop the transaction and keep the other values")
		}
		return b.Do(d, func(ctx context.Context) error {
			if tx, ok := Tx(ctx); !ok || tx == outer {
				t.Fatal("a detached unit of work must open its own transaction")
			}
			return nil
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if da.commits.Load() != 1 || db.commits.Load() != 1 {
		t.Fatalf("commits identity=%d learning=%d, want 1 and 1", da.commits.Load(), db.commits.Load())
	}
}
