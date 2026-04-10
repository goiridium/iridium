package layout

import (
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type FieldSetConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	BorderHiddenBool bool
}

func NewFieldSetConcrete(name string) *FieldSetConcrete {
	return &FieldSetConcrete{
		BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name),
	}
}

func (g *FieldSetConcrete) Schema(fields ...field.IField) *FieldSetConcrete {
	g.Fields = fields
	return g
}

func (g *FieldSetConcrete) GetFields() []field.IField {
	return g.Fields
}

func (g *FieldSetConcrete) GetSchema() []field.IField {
	return g.Fields
}

func (g *FieldSetConcrete) IsBorderless() bool {
	return g.BorderHiddenBool
}

func (g *FieldSetConcrete) FixedColumns(columns int) *FieldSetConcrete {
	g.GridColumnMap = map[string]int{"xs": columns}
	return g
}

func (g *FieldSetConcrete) SetColumns(columns map[string]int) *FieldSetConcrete {
	g.GridColumnMap = columns
	return g
}

func (g *FieldSetConcrete) GetGridClasses() string {
	var classes []string
	classes = append(classes, "grid gap-4")

	// Add responsive grid column classes
	for breakpoint, cols := range g.GridColumnMap {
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

// GetSpanClasses generates Tailwind CSS classes for individual grid items based on their column span
func (g *FieldSetConcrete) GetSpanClasses(field field.IField) string {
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

func (g *FieldSetConcrete) Component() templ.Component {
	if g.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveViewFromConcrete(views.FieldSet, g)
}
