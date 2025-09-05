package layout

import (
	"fmt"
	"strings"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type ConcreteGrid struct {
	field.BaseConcreteFormFieldLayout
}

func NewResolvedGrid() *ConcreteGrid {
	return &ConcreteGrid{
		BaseConcreteFormFieldLayout: field.BaseConcreteFormFieldLayout{
			Fields:  []field.FormField{},
			Columns: map[string]int{"xs": 1},
		},
	}
}

func (g *ConcreteGrid) Schema(fields ...field.FormField) *ConcreteGrid {
	g.Fields = fields
	return g
}

func (g *ConcreteGrid) SetFields(schema []field.FormField) *ConcreteGrid {
	g.Fields = schema
	return g
}

func (g *ConcreteGrid) GetFields() []field.FormField {
	return g.Fields
}

func (g *ConcreteGrid) GetSchema() []field.FormField {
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
	if len(classes) == 0 {
		classes = append(classes, "col-span-1")
	}

	return strings.Join(classes, " ")
}

func (g *ConcreteGrid) GetDebounceRate() string {
	return g.BaseConcreteFormFieldLayout.CDebounce
}

func (g *ConcreteGrid) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[ConcreteGrid](views.Grid, g))
}
