package interfaces

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/core/context"
)

type Renderable[Context context.CustomContext] interface {
	ResolveToComponent(ctx Context) templ.Component
}

type IActionComponent[Context context.CustomContext] interface {
	Renderable[Context]
	ISetAttributes(map[string]any)
}
