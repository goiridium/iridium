package fields

import (
	"fmt"
	"github.com/a-h/templ"
	"iridium/core"
	"iridium/core/context"
	"iridium/core/util"
	"strings"
)

type ResolvableGrid[Context any] struct {
	core.BaseResolvableFieldLayout[Context]
}

func NewFormGrid[T any](name string) *ResolvableGrid[context.FieldContext[T]] {
	return &ResolvableGrid[context.FieldContext[T]]{
		BaseResolvableFieldLayout: core.BaseResolvableFieldLayout[context.FieldContext[T]]{
			BaseResolvableField: core.BaseResolvableField[context.FieldContext[T]]{
				Name: name,
			},
			Fields: make([]core.ResolvableField[context.FieldContext[T]], 0),
		},
	}
}

func (rg *ResolvableGrid[Context]) SetFields(fields ...core.ResolvableField[Context]) *ResolvableGrid[Context] {
	rg.Fields = fields
	return rg
}

func (rg *ResolvableGrid[Context]) SetFixedColumns(columns int) *ResolvableGrid[Context] {
	rg.BaseResolvableFieldLayout.Columns = util.Resolvable[Context, map[string]int]{StaticValue: map[string]int{"xs": columns}, IsStatic: true}
	return rg
}

func (rg *ResolvableGrid[Context]) Resolve(context *Context) core.Field {
	return &Grid{
		BaseFieldLayout: rg.BaseResolvableFieldLayout.Resolve(context),
	}
}

func (rg *ResolvableGrid[Context]) Component(context *Context) templ.Component {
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
