// Package wiring is an archgen fixture (F001 T055): same helper name on two receivers, caller known only at run time.
package wiring

import "github.com/x/eduworld/pkg/modcall"

type learningPeer struct{ caller string }

func (p learningPeer) op(name string) modcall.Op {
	return modcall.Op{Caller: p.caller, Callee: "learning", Operation: name}
}

func (p learningPeer) list() { _ = p.op("listOutboxEventIds") }

type chatPeer struct{ caller string }

func (p chatPeer) op(name string) modcall.Op {
	return modcall.Op{Caller: p.caller, Callee: "chat", Operation: name}
}

func (p chatPeer) list()  { _ = p.op("listOutboxEventIds") }
func (p chatPeer) bogus() { _ = p.op("createAttempt") } // not an operation of chat

type snapshot struct{ caller string }

func (s snapshot) op() modcall.Op {
	const name = "listOutboxEventIds"
	return modcall.Op{Caller: s.caller, Callee: "chat", Operation: name}
}
