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

type ConcreteSection struct {
	field.BaseConcreteFormFieldLayout
}

func NewConcreteSection() *ConcreteSection {
	return &ConcreteSection{
		BaseConcreteFormFieldLayout: field.BaseConcreteFormFieldLayout{
			Fields:  []field.FormField{},
			Columns: map[string]int{"xs": 1},
		},
	}
}

func (g *ConcreteSection) Schema(fields ...field.FormField) *ConcreteSection {
	g.Fields = fields
	return g
}

func (g *ConcreteSection) SetFields(schema []field.FormField) *ConcreteSection {
	g.Fields = schema
	return g
}

func (g *ConcreteSection) GetFields() []field.FormField {
	return g.Fields
}

func (g *ConcreteSection) GetSchema() []field.FormField {
	return g.Fields
}

func (g *ConcreteSection) FixedColumns(columns int) *ConcreteSection {
	g.Columns = map[string]int{"xs": columns}
	return g
}

func (g *ConcreteSection) SetColumns(columns map[string]int) *ConcreteSection {
	g.Columns = columns
	return g
}

func (g *ConcreteSection) GetGridClasses() string {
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
func (g *ConcreteSection) GetSpanClasses(field field.Field) string {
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

func (g *ConcreteSection) GetDebounceRate() string {
	return g.BaseConcreteFormFieldLayout.CDebounce
}

func (g *ConcreteSection) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[ConcreteSection](views.Section, g))
}
