package modules

import "github.com/x/eduworld/pkg/modcall"

// Test files are not call sites of the binaries: modcall tests use refused callers on purpose.
var refused = modcall.Op{Caller: "game", Callee: "learning", Operation: "executeTenantCloneStep"}
