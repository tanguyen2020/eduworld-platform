// Package modules is an archgen fixture (F001 T055): a method helper with a package constant caller.
package modules

import "github.com/x/eduworld/pkg/modcall"

const caller = "identity"

// Gateway calls the learning facade.
type Gateway struct{}

func (g Gateway) learningOp(op string, kind modcall.Kind) modcall.Op {
	return modcall.Op{Caller: caller, Callee: "learning", Operation: op, Kind: kind}
}

func participant(callee, operation string) modcall.Op {
	return modcall.Op{Caller: "identity", Callee: callee, Operation: operation, Kind: modcall.Saga}
}

// Clone runs one platform-ops step.
func (g Gateway) Clone() {
	_ = g.learningOp("executeTenantCloneStep", modcall.Saga)
	_ = participant("chat", "listOutboxEventIds")
	_ = participant("chat", "screenText") // identity is not an allowed caller of screenText
}
