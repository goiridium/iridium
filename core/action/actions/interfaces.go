package actions

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/core/context"
)

type IActionResolvable[Context context.CustomContext] interface {
	IAction[Context]
	ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) IActionConcrete
}

type IActionConcrete interface {
	GetName() string
	Resolve(ctx context.ActionContext) IActionInstance
}

type IActionInstance interface {
	Component() templ.Component
}
