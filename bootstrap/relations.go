package bootstrap

import (
	"net/http"
	"reflect"

	"github.com/a-h/templ"
)

type IContext interface {
	ResolveContext(writer http.ResponseWriter, request *http.Request, resolvable IResolvable) IContext
}

type IResolvable interface {
	ResolveConcrete(context IContext) IConcrete
}

type IConcrete interface {
	ResolveView() templ.Component
}

var relations = make(map[reflect.Type]reflect.Type)

type PipeLineResolver[Resolvable IResolvable, Concrete IConcrete, Context IContext] struct {
	resolvable Resolvable
	concrete   Concrete
	context    Context
}

func (pr *PipeLineResolver[Resolvable, Concrete, Context]) ToTemplComponent(writer http.ResponseWriter, r *http.Request, resolvable IResolvable) templ.Component {
	ctx := pr.context.ResolveContext(writer, r, resolvable)
	concrete := resolvable.ResolveConcrete(ctx)
	return concrete.ResolveView()

}

func init() {

	// relations = map[reflect.Type]reflect.Type{
	// 	reflect.TypeOf(components.InputResolvable[context.CustomContext]{}): reflect.TypeOf(components.InputConcrete{}),
	// }
	// type ctx = *context.FieldContext[models.User]
	// PipeLineResolver[*components.InputResolvable[ctx], *components.InputConcrete, *context.FieldContext[models.User]]{}
}
