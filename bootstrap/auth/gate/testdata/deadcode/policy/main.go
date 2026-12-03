// Command policy is built by the gate tests: an app that registers a policy
// and checks it through the gate must keep Go's dead-code elimination of
// unused exported methods.
package main

import (
	"net/http/httptest"

	"github.com/goiridium/iridium/bootstrap/auth/gate"
	"github.com/goiridium/iridium/bootstrap/auth/policy"
	"github.com/goiridium/iridium/core/context/ctxbase"
)

type probeModel struct{ ID int }

// UnusedProbeMethod is never called. A binary with dead-code elimination of
// methods leaves it out.
func (probeModel) UnusedProbeMethod() string { return "unused" }

type unregisteredModel struct{ ID int }

// UnusedUnregisteredMethod is never called either; its type has no policy.
func (unregisteredModel) UnusedUnregisteredMethod() string { return "unused" }

func main() {
	policy.RegisterTypedPolicy[probeModel](policy.For[probeModel]().
		Ability("update", func(_ ctxbase.CustomContext, model *probeModel) bool { return model.ID == 1 }))

	ctx := ctxbase.NewContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder())
	println(gate.Can(&ctx, "update", &probeModel{ID: 1}), gate.Can(&ctx, "update", unregisteredModel{ID: 2}))
}
