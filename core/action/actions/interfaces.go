package actions

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	driver2 "github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/tools"

	"github.com/iridiumgo/iridium/core/context"
)

type IActionResolvable[T core.Model] interface {
	IAction
	ISetDriver(d tools.Resolvable[*ctxDriver.Resolve, driver2.IDriver[T]])
	GetActionable() *traits.Actionable
	ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) IActionConcrete
	Resolve(ctx context.CustomContext) IActionConcrete
	Copy() IActionResolvable[T]
}

type IActionConcrete interface {
	GetName() string
	GetButtonBlock() *blocks.ButtonConcrete
	Component() templ.Component
}
