package interfaces

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/core/context"
)

type IActionComponent[Context context.CustomContext] interface {
	ResolveToComponent(ctx Context) templ.Component
	ISetAttributes(map[string]any)
}
