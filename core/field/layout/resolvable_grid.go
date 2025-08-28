package layout

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type ResolvableGrid[M any, Context context.FieldContext[M]] struct {
	field.BaseResolvableFormFieldLayout[M, context.FieldContext[M]]
}

// Form Hooks

func (rg *ResolvableGrid[M, Context]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *ResolvableGrid[M, Context] {
	rg.AfterStateHydratedFn = fn
	return rg
}

func (rg *ResolvableGrid[M, Context]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *ResolvableGrid[M, Context] {
	rg.AfterStateUpdatedFn = fn
	return rg
}

func (rg *ResolvableGrid[M, Context]) AfterStateDehydrated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *ResolvableGrid[M, Context] {
	// TODO implement me
	panic("implement me")
}

func (rg *ResolvableGrid[M, Context]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	// TODO implement me
	return rg.AfterStateHydratedFn
}

func (rg *ResolvableGrid[M, Context]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return rg.AfterStateUpdatedFn
}

// Setters

func NewFormGrid[M any](name string) *ResolvableGrid[M, context.FieldContext[M]] {
	return &ResolvableGrid[M, context.FieldContext[M]]{
		BaseResolvableFormFieldLayout: *field.NewBaseResolvableFormFieldLayout[M, context.FieldContext[M]](name),
	}
}

func (rg *ResolvableGrid[M, Context]) SetFields(fields ...field.ResolvableFormField[context.FieldContext[M]]) *ResolvableGrid[M, Context] {
	rg.Fields = fields
	return rg
}

func (rg *ResolvableGrid[M, Context]) SetFixedColumns(columns int) *ResolvableGrid[M, Context] {
	rg.BaseResolvableFormFieldLayout.Columns = util.Resolvable[context.FieldContext[M], map[string]int]{StaticValue: map[string]int{"xs": columns}, IsStatic: true}
	return rg
}

// Interface Setters
func (rg *ResolvableGrid[M, Context]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	for _, field := range rg.Fields {
		field.ISetFormRoute(fn)
	}
}

func (rg *ResolvableGrid[M, Context]) ISetPrefixKey(value string) {

	rg.Name = value + "+" + rg.Name
	for _, field := range rg.Fields {
		field.ISetPrefixKey(rg.Name)
	}
}

// Other
func (rg *ResolvableGrid[M, Context]) Copy() field.ResolvableFormField[context.FieldContext[M]] {
	return &ResolvableGrid[M, Context]{
		BaseResolvableFormFieldLayout: *rg.BaseResolvableFormFieldLayout.Copy(),
	}
}

func (rg *ResolvableGrid[M, Context]) Resolve(context *context.FieldContext[M], withValdation bool) field.FormField {
	return &ConcreteGrid{
		BaseConcreteFormFieldLayout: rg.BaseResolvableFormFieldLayout.Resolve(context, withValdation),
	}
}

func (rg *ResolvableGrid[M, Context]) Component(context *context.FieldContext[M]) templ.Component {
	resolvedGrid := rg.Resolve(context, false)
	return resolvedGrid.Component()
}
