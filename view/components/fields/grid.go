package fields

import (
	"fmt"
	"github.com/a-h/templ"
	"iridium/core"
	"iridium/core/context"
	"iridium/core/util"
	"strings"
)

type ResolvableGrid[M any, Context context.FieldContext[M]] struct {
	core.BaseResolvableFieldLayout[M, context.FieldContext[M]]
}

func NewFormGrid[M any](name string) *ResolvableGrid[M, context.FieldContext[M]] {
	return &ResolvableGrid[M, context.FieldContext[M]]{
		BaseResolvableFieldLayout: core.BaseResolvableFieldLayout[M, context.FieldContext[M]]{
			BaseResolvableField: core.BaseResolvableField[M, context.FieldContext[M]]{
				Name: name,
			},
			Fields: make([]core.ResolvableField[context.FieldContext[M]], 0),
		},
	}
}

func (rg *ResolvableGrid[M, Context]) SetFields(fields ...core.ResolvableField[context.FieldContext[M]]) *ResolvableGrid[M, Context] {
	rg.Fields = fields
	return rg
}

func (rg *ResolvableGrid[M, Context]) SetFixedColumns(columns int) *ResolvableGrid[M, Context] {
	rg.BaseResolvableFieldLayout.Columns = util.Resolvable[context.FieldContext[M], map[string]int]{StaticValue: map[string]int{"xs": columns}, IsStatic: true}
	return rg
}

func (rg *ResolvableGrid[M, Context]) Resolve(context *context.FieldContext[M]) core.Field {
	return &Grid{
		BaseFieldLayout: rg.BaseResolvableFieldLayout.Resolve(context),
	}
}

func (rg *ResolvableGrid[M, Context]) Component(context *context.FieldContext[M]) templ.Component {
	resolvedGrid := rg.Resolve(context)
	return resolvedGrid.Component()
}

type Grid struct {
	core.BaseFieldLayout
}

func NewResolvedGrid() *Grid {
	return &Grid{
		BaseFieldLayout: core.BaseFieldLayout{
			Fields:  []core.Field{},
			Columns: map[string]int{"xs": 1},
		},
	}
}

func (g *Grid) Schema(fields ...core.Field) *Grid {
	g.Fields = fields
	return g
}

func (g *Grid) SetFields(schema []core.Field) *Grid {
	g.Fields = schema
	return g
}

func (g *Grid) GetFields() []core.Field {
	return g.Fields
}

func (g *Grid) GetSchema() []core.Field {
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
func (g *Grid) getSpanClasses(field core.Field) string {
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
