package interfaces

import (
	"net/http"

	"github.com/a-h/templ"
)

type Resolvable[T any, Context any] interface {
	ResolveToConcrete(ctx *Context) *T
	ResolveToComponent(writer http.ResponseWriter, request *http.Request) templ.Component
}
