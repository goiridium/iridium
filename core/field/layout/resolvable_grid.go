package layout

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/util"
	"net/http"
)

type ResolvableGrid[M any, Context context.FieldContext[M]] struct {
	field.BaseResolvableFormFieldLayout[M, context.FieldContext[M]]
}

func (rg *ResolvableGrid[M, Context]) Validate(context *Context) (bool, []string, string) {
	//TODO implement me
	panic("implement me")
}

func (rg *ResolvableGrid[M, Context]) GetAfterStateHydrated() func(ctx *Context) []string {
	//TODO implement me
	panic("implement me")
}

func (rg *ResolvableGrid[M, Context]) AfterStateHydrated(state []string, ctx *Context) ([]string, error) {
	//TODO implement me
	panic("implement me")
}

func (rg *ResolvableGrid[M, Context]) AfterStateUpdated(state []string, ctx *Context) ([]string, error) {
	//TODO implement me
	panic("implement me")
}

func (rg *ResolvableGrid[M, Context]) AfterStateDehydrated(state []string, ctx *Context) ([]string, error) {
	//TODO implement me
	panic("implement me")
}

func (rg *ResolvableGrid[M, Context]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	//TODO implement me - THe resolvable grid needs to follow the form of the input where it has a base class, then form version, then its implemented by a particualr templ
	// component. This is a crutch to keep moving forward.
	logger.Warn("ISetFormRoute not implemented for ResolvableGrid")
}

func NewFormGrid[M any](name string) *ResolvableGrid[M, context.FieldContext[M]] {
	return &ResolvableGrid[M, context.FieldContext[M]]{
		BaseResolvableFormFieldLayout: field.BaseResolvableFormFieldLayout[M, context.FieldContext[M]]{
			BaseResolvableFormField: field.BaseResolvableFormField[M, context.FieldContext[M]]{
				BaseResolvableField: field.BaseResolvableField[M, context.FieldContext[M]]{
					Name: name,
				},
			},
			Fields: make([]field.ResolvableFormField[context.FieldContext[M]], 0),
		},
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

func (rg *ResolvableGrid[M, Context]) Resolve(context *context.FieldContext[M], withValdation bool) field.FormField {
	return &ConcreteGrid{
		BaseConcreteFormFieldLayout: rg.BaseResolvableFormFieldLayout.Resolve(context, withValdation),
	}
}

func (rg *ResolvableGrid[M, Context]) Component(context *context.FieldContext[M]) templ.Component {
	resolvedGrid := rg.Resolve(context, false)
	return resolvedGrid.Component()
}
