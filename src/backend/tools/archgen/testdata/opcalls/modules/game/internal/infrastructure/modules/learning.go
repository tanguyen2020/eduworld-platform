// Package modules is an archgen fixture (F001 T055): facade call sites of module game.
package modules

import (
	"github.com/x/eduworld/pkg/modcall"
	mc "github.com/x/eduworld/pkg/modcall"
)

var (
	ok       = modcall.Op{Caller: "game", Callee: "learning", Operation: "createAttempt", Kind: modcall.Write}
	platform = modcall.Op{Caller: "game", Callee: "learning", Operation: "executeTenantCloneStep"} // F020-AC-19: identity only
	unknown  = mc.Op{Caller: "game", Callee: "learning", Operation: "noSuchOperation"}
	spoofed  = modcall.Op{Caller: "competition", Callee: "chat", Operation: "screenText"} // file of module game
	implicit = &modcall.Op{Callee: "chat", Operation: "screenText"}                       // caller = owning module
)

func bossOp(name string, kind modcall.Kind) modcall.Op {
	return modcall.Op{Caller: "game", Callee: "learning", Operation: name, Kind: kind}
}

func calls(dynamic string) {
	_ = bossOp("createQuestionPlan", modcall.Read)
	_ = bossOp("listOutboxEventIds", modcall.Read)
	_ = bossOp("executeTenantCloneStep", modcall.Saga) // violation through the helper
	_ = bossOp(dynamic, modcall.Read)                  // not resolvable statically
}

func localConst() modcall.Op {
	const name = "executeTenantCloneStep" // a function constant is a constant too
	return modcall.Op{Caller: "game", Callee: "learning", Operation: name}
}
