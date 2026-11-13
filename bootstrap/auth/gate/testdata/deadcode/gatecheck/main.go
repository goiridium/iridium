// Command gatecheck is built by the gate tests: an app that reaches a gate
// check, without registering a policy of its own (as a table's select column
// does), must keep Go's dead-code elimination of unused exported methods.
package main

import (
	"net/http/httptest"

	"github.com/goiridium/iridium/bootstrap/auth/gate"
	"github.com/goiridium/iridium/core/context/ctxBase"
)

type probeModel struct{ ID int }

// UnusedProbeMethod is never called. A binary with dead-code elimination of
// methods leaves it out.
func (probeModel) UnusedProbeMethod() string { return "unused" }

func main() {
	ctx := ctxBase.NewContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder())
	println(gate.Can(&ctx, "update", &probeModel{ID: 1}))
}
