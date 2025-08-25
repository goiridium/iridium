package layout

import (
	"fmt"
	"github.com/asosick/iridium/core/field"
	"strings"
)

type ConcreteGrid struct {
	field.BaseConcreteFieldLayout
}

func NewResolvedGrid() *ConcreteGrid {
	return &ConcreteGrid{
		BaseConcreteFieldLayout: field.BaseConcreteFieldLayout{
			Fields:  []field.Field{},
			Columns: map[string]int{"xs": 1},
		},
	}
}

func (g *ConcreteGrid) Schema(fields ...field.Field) *ConcreteGrid {
	g.Fields = fields
	return g
}

func (g *ConcreteGrid) SetFields(schema []field.Field) *ConcreteGrid {
	g.Fields = schema
	return g
}

func (g *ConcreteGrid) GetFields() []field.Field {
	return g.Fields
}

func (g *ConcreteGrid) GetSchema() []field.Field {
	return g.Fields
}

func (g *ConcreteGrid) FixedColumns(columns int) *ConcreteGrid {
	g.Columns = map[string]int{"xs": columns}
	return g
}

func (g *ConcreteGrid) SetColumns(columns map[string]int) *ConcreteGrid {
	g.Columns = columns
	return g
}

func (g *ConcreteGrid) GetGridClasses() string {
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
func (g *ConcreteGrid) GetSpanClasses(field field.Field) string {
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
