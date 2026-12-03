package actions

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"

	"github.com/goiridium/iridium/core/context/ctxbase"
)

type IActionResolvable[T core.Model] interface {
	IAction
	SetDriver(d driver.Resolvable[*ctxdriver.Resolve, T])
	GetActionable() *traits.Actionable
	ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) IActionConcrete
	Resolve(ctx ctxbase.CustomContext) IActionConcrete
	Copy() IActionResolvable[T]
}

// IHeaderAction is an action as a page's header holds it: the part of
// IActionResolvable that is the same for every model, so a page keeps its
// header actions without its model type.
type IHeaderAction interface {
	GetActionable() *traits.Actionable
	Resolve(ctx ctxbase.CustomContext) IActionConcrete
}

type IActionConcrete interface {
	GetName() string
	GetButtonBlock() *blocks.ButtonConcrete
	Component() templ.Component
}
