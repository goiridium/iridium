package layout

import (
	"net/http"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type GridResolvable[M any, Context context.FieldContext[M]] struct {
	field.BaseFormFieldLayoutResolvable[M, context.FieldContext[M]]
}

// Form Hooks

func (rg *GridResolvable[M, Context]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *GridResolvable[M, Context] {
	rg.AfterStateHydratedFn = fn
	return rg
}

func (rg *GridResolvable[M, Context]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *GridResolvable[M, Context] {
	rg.AfterStateUpdatedFn = fn
	return rg
}

func (rg *GridResolvable[M, Context]) AfterStateDehydrated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *GridResolvable[M, Context] {
	// TODO implement me
	panic("implement me")
}

func (rg *GridResolvable[M, Context]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	// TODO implement me
	return rg.AfterStateHydratedFn
}

func (rg *GridResolvable[M, Context]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return rg.AfterStateUpdatedFn
}

// Setters

func NewGridResolvable[M any](name string) *GridResolvable[M, context.FieldContext[M]] {
	return &GridResolvable[M, context.FieldContext[M]]{
		BaseFormFieldLayoutResolvable: *field.NewBaseFormFieldLayoutResolvable[M, context.FieldContext[M]](name),
	}
}

func (rg *GridResolvable[M, Context]) SetFields(fields ...field.IFormFieldResolvable[context.FieldContext[M]]) *GridResolvable[M, Context] {
	rg.Fields = fields
	return rg
}

func (rg *GridResolvable[M, Context]) SetFixedColumns(columns int) *GridResolvable[M, Context] {
	rg.BaseFormFieldLayoutResolvable.Columns = util.Resolvable[context.FieldContext[M], map[string]int]{StaticValue: map[string]int{"xs": columns}, IsStatic: true}
	return rg
}

// Interface Setters
func (rg *GridResolvable[M, Context]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	for _, field := range rg.Fields {
		field.ISetFormRoute(fn)
	}
}

func (rg *GridResolvable[M, Context]) ISetPrefixKey(value string) {
	rg.Name = value + "+" + rg.Name
}

// Other
func (rg *GridResolvable[M, Context]) Copy() field.IFormFieldResolvable[context.FieldContext[M]] {
	return &GridResolvable[M, Context]{
		BaseFormFieldLayoutResolvable: *rg.BaseFormFieldLayoutResolvable.Copy(),
	}
}

func (rg *GridResolvable[M, Context]) Resolve(context *context.FieldContext[M]) field.IFormField {
	return &GridConcrete{
		BaseFormFieldLayoutConcrete: rg.BaseFormFieldLayoutResolvable.Resolve(context),
	}
}
