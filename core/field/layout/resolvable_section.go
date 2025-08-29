package layout

import (
	"net/http"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type ResolvableSection[M any, Context context.FieldContext[M]] struct {
	field.BaseResolvableFormFieldLayout[M, context.FieldContext[M]]
}

// Form Hooks

func (rg *ResolvableSection[M, Context]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *ResolvableSection[M, Context] {
	rg.AfterStateHydratedFn = fn
	return rg
}

func (rg *ResolvableSection[M, Context]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *ResolvableSection[M, Context] {
	rg.AfterStateUpdatedFn = fn
	return rg
}

func (rg *ResolvableSection[M, Context]) AfterStateDehydrated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *ResolvableSection[M, Context] {
	// TODO implement me
	panic("implement me")
}

func (rg *ResolvableSection[M, Context]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	// TODO implement me
	return rg.AfterStateHydratedFn
}

func (rg *ResolvableSection[M, Context]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return rg.AfterStateUpdatedFn
}

// Setters

func NewResolvableSection[M any](name string) *ResolvableSection[M, context.FieldContext[M]] {
	return &ResolvableSection[M, context.FieldContext[M]]{
		BaseResolvableFormFieldLayout: *field.NewBaseResolvableFormFieldLayout[M, context.FieldContext[M]](name),
	}
}

func (rg *ResolvableSection[M, Context]) SetFields(fields ...field.ResolvableFormField[context.FieldContext[M]]) *ResolvableSection[M, Context] {
	rg.Fields = fields
	return rg
}

func (rg *ResolvableSection[M, Context]) SetFixedColumns(columns int) *ResolvableSection[M, Context] {
	rg.BaseResolvableFormFieldLayout.Columns = util.Resolvable[context.FieldContext[M], map[string]int]{StaticValue: map[string]int{"xs": columns}, IsStatic: true}
	return rg
}

// Interface Setters
func (rg *ResolvableSection[M, Context]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	for _, field := range rg.Fields {
		field.ISetFormRoute(fn)
	}
}

func (rg *ResolvableSection[M, Context]) ISetPrefixKey(value string) {
	rg.Name = value + "+" + rg.Name
}

// Other
func (rg *ResolvableSection[M, Context]) Copy() field.ResolvableFormField[context.FieldContext[M]] {
	return &ResolvableSection[M, Context]{
		BaseResolvableFormFieldLayout: *rg.BaseResolvableFormFieldLayout.Copy(),
	}
}

func (rg *ResolvableSection[M, Context]) Resolve(context *context.FieldContext[M]) field.FormField {
	return &ConcreteSection{
		BaseConcreteFormFieldLayout: rg.BaseResolvableFormFieldLayout.Resolve(context),
	}
}
