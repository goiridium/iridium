package layout

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/util"
)

type ResolvableGrid[M any, Context context.FieldContext[M]] struct {
	field.BaseResolvableFieldLayout[M, context.FieldContext[M]]
}

func (rg *ResolvableGrid[M, Context]) ISetFormRoute(route string) {
	//TODO implement me - THe resolvable grid needs to follow the form of the input where it has a base class, then form version, then its implemented by a particualr templ
	// component. This is a crutch to keep moving forward.
	logger.Warn("ISetFormRoute not implemented for ResolvableGrid")
}

func NewFormGrid[M any](name string) *ResolvableGrid[M, context.FieldContext[M]] {
	return &ResolvableGrid[M, context.FieldContext[M]]{
		BaseResolvableFieldLayout: field.BaseResolvableFieldLayout[M, context.FieldContext[M]]{
			BaseResolvableField: field.BaseResolvableField[M, context.FieldContext[M]]{
				Name: name,
			},
			Fields: make([]field.ResolvableField[context.FieldContext[M]], 0),
		},
	}
}

func (rg *ResolvableGrid[M, Context]) SetFields(fields ...field.ResolvableField[context.FieldContext[M]]) *ResolvableGrid[M, Context] {
	rg.Fields = fields
	return rg
}

func (rg *ResolvableGrid[M, Context]) SetFixedColumns(columns int) *ResolvableGrid[M, Context] {
	rg.BaseResolvableFieldLayout.Columns = util.Resolvable[context.FieldContext[M], map[string]int]{StaticValue: map[string]int{"xs": columns}, IsStatic: true}
	return rg
}

func (rg *ResolvableGrid[M, Context]) Resolve(context *context.FieldContext[M], withValdation bool) field.Field {
	return &ConcreteGrid{
		BaseConcreteFieldLayout: rg.BaseResolvableFieldLayout.Resolve(context, withValdation),
	}
}

func (rg *ResolvableGrid[M, Context]) Component(context *context.FieldContext[M]) templ.Component {
	resolvedGrid := rg.Resolve(context, false)
	return resolvedGrid.Component()
}
