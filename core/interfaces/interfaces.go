package interfaces

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/core/context"
)

type Resolvable[T any, Context context.CustomContext] interface {
	ResolveToConcrete(ctx Context) *T
	ResolveToComponent(ctx Context) templ.Component
}
