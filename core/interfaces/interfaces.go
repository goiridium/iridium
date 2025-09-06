package interfaces

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/core/context"
)

type Resolvable[T any, Context context.CustomContext] interface {
	ResolveToConcrete(ctx Context) *T
	ResolveToComponent(writer http.ResponseWriter, request *http.Request) templ.Component
}
