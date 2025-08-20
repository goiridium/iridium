package fields

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/util"
	"strings"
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
	return &Grid{
		BaseConcreteFieldLayout: rg.BaseResolvableFieldLayout.Resolve(context, withValdation),
	}
}

func (rg *ResolvableGrid[M, Context]) Component(context *context.FieldContext[M]) templ.Component {
	resolvedGrid := rg.Resolve(context, false)
	return resolvedGrid.Component()
}

type Grid struct {
	field.BaseConcreteFieldLayout
}

func NewResolvedGrid() *Grid {
	return &Grid{
		BaseConcreteFieldLayout: field.BaseConcreteFieldLayout{
			Fields:  []field.Field{},
			Columns: map[string]int{"xs": 1},
		},
	}
}

func (g *Grid) Schema(fields ...field.Field) *Grid {
	g.Fields = fields
	return g
}

func (g *Grid) SetFields(schema []field.Field) *Grid {
	g.Fields = schema
	return g
}

func (g *Grid) GetFields() []field.Field {
	return g.Fields
}

func (g *Grid) GetSchema() []field.Field {
	return g.Fields
}

func (g *Grid) FixedColumns(columns int) *Grid {
	g.Columns = map[string]int{"xs": columns}
	return g
}

func (g *Grid) SetColumns(columns map[string]int) *Grid {
	g.Columns = columns
	return g
}

func (g *Grid) getGridClasses() string {
	var classes []string
	classes = append(classes, "grid gap-4")

	// Add responsive grid column classes
	for breakpoint, cols := range g.Columns {
		var prefix string
		switch breakpoint {
		case "xs":
			prefix = ""
		case "sm":
			prefix = "sm:"
		case "md":
			prefix = "md:"
		case "lg":
			prefix = "lg:"
		case "xl":
			prefix = "xl:"
		case "2xl":
			prefix = "2xl:"
		default:
			prefix = ""
		}

		classes = append(classes, fmt.Sprintf("%sgrid-cols-%d", prefix, cols))
	}

	return strings.Join(classes, " ")
}

// Generate Tailwind CSS classes for individual grid items based on their column span
func (g *Grid) getSpanClasses(field field.Field) string {
	var classes []string

	for breakpoint, span := range field.GetColumnSpan() {
		var prefix string
		switch breakpoint {
		case "xs":
			prefix = ""
		case "sm":
			prefix = "sm:"
		case "md":
			prefix = "md:"
		case "lg":
			prefix = "lg:"
		case "xl":
			prefix = "xl:"
		case "2xl":
			prefix = "2xl:"
		default:
			prefix = ""
		}

		classes = append(classes, fmt.Sprintf("%scol-span-%d", prefix, span))
	}

	return strings.Join(classes, " ")
}
