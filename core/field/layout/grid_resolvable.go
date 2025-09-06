package layout

import (
	"net/http"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type GridResolvable[Context context.CustomContext] struct {
	field.BaseFormFieldLayoutResolvable[Context]
}

// Form Hooks

func (rg *GridResolvable[Context]) AfterStateHydrated(fn func(state []string, ctx Context) ([]string, error)) *GridResolvable[Context] {
	rg.AfterStateHydratedFn = fn
	return rg
}

func (rg *GridResolvable[Context]) AfterStateUpdated(fn func(state []string, ctx Context) ([]string, error)) *GridResolvable[Context] {
	rg.AfterStateUpdatedFn = fn
	return rg
}

func (rg *GridResolvable[Context]) AfterStateDehydrated(fn func(state []string, ctx Context) ([]string, error)) *GridResolvable[Context] {
	// TODO implement me
	panic("implement me")
}

func (rg *GridResolvable[Context]) GetAfterStateHydrated() func(state []string, ctx Context) ([]string, error) {
	// TODO implement me
	return rg.AfterStateHydratedFn
}

func (rg *GridResolvable[Context]) GetAfterStateUpdated() func(state []string, ctx Context) ([]string, error) {
	return rg.AfterStateUpdatedFn
}

// Setters

func NewGridResolvable[Context context.CustomContext](name string) *GridResolvable[Context] {
	return &GridResolvable[Context]{
		BaseFormFieldLayoutResolvable: *field.NewBaseFormFieldLayoutResolvable[Context](name),
	}
}

func (rg *GridResolvable[Context]) SetFields(fields ...field.IFormFieldResolvable[Context]) *GridResolvable[Context] {
	rg.Fields = fields
	return rg
}

func (rg *GridResolvable[Context]) SetFixedColumns(columns int) *GridResolvable[Context] {
	rg.BaseFormFieldLayoutResolvable.Columns = util.Resolvable[Context, map[string]int]{StaticValue: map[string]int{"xs": columns}, IsStatic: true}
	return rg
}

// Interface Setters
func (rg *GridResolvable[Context]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	for _, field := range rg.Fields {
		field.ISetFormRoute(fn)
	}
}

func (rg *GridResolvable[Context]) ISetPrefixKey(value string) {
	rg.Name = value + "+" + rg.Name
}

// Other
func (rg *GridResolvable[Context]) Copy() field.IFormFieldResolvable[Context] {
	return &GridResolvable[Context]{
		BaseFormFieldLayoutResolvable: *rg.BaseFormFieldLayoutResolvable.Copy(),
	}
}

func (rg *GridResolvable[Context]) Resolve(context Context) field.IFormField {
	return &GridConcrete{
		BaseFormFieldLayoutConcrete: *rg.BaseFormFieldLayoutResolvable.Resolve(context),
	}
}
