package modcall_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
)

// txConnector hands out connections whose transactions do nothing (TEST DOUBLE of a database pool).
type txConnector struct{}
type txConn struct{}
type txTx struct{}

func (txConnector) Connect(context.Context) (driver.Conn, error) { return txConn{}, nil }
func (txConnector) Driver() driver.Driver                        { return txDriver{} }

type txDriver struct{}

func (txDriver) Open(string) (driver.Conn, error)                           { return txConn{}, nil }
func (txConn) Prepare(string) (driver.Stmt, error)                          { return nil, driver.ErrSkip }
func (txConn) Close() error                                                 { return nil }
func (txConn) Begin() (driver.Tx, error)                                    { return txTx{}, nil }
func (txConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) { return txTx{}, nil }
func (txConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(0), nil
}
func (txTx) Commit() error   { return nil }
func (txTx) Rollback() error { return nil }

// Fix 2026-11-29 (identity.tenant_default_assignments): a facade call made inside the caller's UnitOfWork (a consumer
// handler runs in its consumer transaction) must not hand that transaction to the callee — another module on another
// database (R13); the callee's UnitOfWork opens its own. The rest of the context (Principal, scope, key) is kept.
func TestCalleeOutsideCallerTransaction(t *testing.T) {
	pool := sql.OpenDB(txConnector{})
	defer func() { _ = pool.Close() }()
	uow, err := entx.NewUnitOfWork(entx.Options{Module: "game", DBs: entx.DBs{App: pool, Platform: pool}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := modcall.WithIdempotencyKey(authztest.Ctx(context.Background(), authztest.Student(authztest.TenantA)), "0193f0a2-7c1e-7000-8000-000000000002")
	err = uow.Do(ctx, func(ctx context.Context) error {
		if !entx.InWriteTx(ctx) {
			t.Fatal("caller transaction missing")
		}
		_, err := modcall.Call(ctx, op(modcall.Write, "tenant_scope", "idempotency_key"), func(ctx context.Context) (bool, error) {
			if entx.InWriteTx(ctx) {
				t.Error("the callee received the caller's transaction")
			}
			if _, ok := modcall.IdempotencyKeyFrom(ctx); !ok {
				t.Error("the callee lost the Idempotency-Key")
			}
			return true, nil
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
