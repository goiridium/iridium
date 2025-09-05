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

type GridConcrete struct {
	field.BaseFormFieldLayoutConcrete
}

func NewGridConcrete() *GridConcrete {
	return &GridConcrete{
		BaseFormFieldLayoutConcrete: field.BaseFormFieldLayoutConcrete{
			Fields:  []field.IFormField{},
			Columns: map[string]int{"xs": 1},
		},
	}
}

func (g *GridConcrete) Schema(fields ...field.IFormField) *GridConcrete {
	g.Fields = fields
	return g
}

func (g *GridConcrete) SetFields(schema []field.IFormField) *GridConcrete {
	g.Fields = schema
	return g
}

func (g *GridConcrete) GetFields() []field.IFormField {
	return g.Fields
}

func (g *GridConcrete) GetSchema() []field.IFormField {
	return g.Fields
}

func (g *GridConcrete) FixedColumns(columns int) *GridConcrete {
	g.Columns = map[string]int{"xs": columns}
	return g
}

func (g *GridConcrete) SetColumns(columns map[string]int) *GridConcrete {
	g.Columns = columns
	return g
}

func (g *GridConcrete) GetGridClasses() string {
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
func (g *GridConcrete) GetSpanClasses(field field.IField) string {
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

func (g *GridConcrete) GetDebounceRate() string {
	return g.BaseFormFieldLayoutConcrete.CDebounce
}

func (g *GridConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[GridConcrete](views.Grid, g))
}
