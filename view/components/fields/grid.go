package fields

import (
	"fmt"
	"iridium/core"
	"strings"
)

type Grid struct {
	core.BaseField
	schema  []core.Field
	columns map[string]int
}

func NewGrid() *Grid {
	return &Grid{
		schema:  []core.Field{},
		columns: map[string]int{"xs": 1},
	}
}

func (g *Grid) Schema(fields ...core.Field) *Grid {
	g.schema = fields
	return g
}

func (g *Grid) SetFields(schema []core.Field) *Grid {
	g.schema = schema
	return g
}

func (g *Grid) GetFields() []core.Field {
	return g.schema
}

func (g *Grid) GetSchema() []core.Field {
	return g.schema
}

func (g *Grid) FixedColumns(columns int) *Grid {
	g.columns = map[string]int{"xs": columns}
	return g
}

func (g *Grid) Columns(columns map[string]int) *Grid {
	g.columns = columns
	return g
}

func (g *Grid) getGridClasses() string {
	var classes []string
	classes = append(classes, "grid gap-4")

	// Add responsive grid column classes
	for breakpoint, cols := range g.columns {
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
