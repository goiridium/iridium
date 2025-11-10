package layout

import (
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/util"
)

type SectionConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	DescriptionStr        string
	LateralBool           bool
	CollapsableBool       bool
	StartCollapsedBool    bool
	CollapseDurationMsInt int
	CollapseMinPxInt      int
	NoHeaderBool          bool
}

func NewSectionConcrete(name string) *SectionConcrete {
	return &SectionConcrete{
		BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name),
		CollapseDurationMsInt:       500,
		CollapseMinPxInt:            0,
	}
}

func (g *SectionConcrete) Schema(fields ...field.IFormField) *SectionConcrete {
	g.Fields = fields
	return g
}

func (g *SectionConcrete) SetFields(schema []field.IFormField) *SectionConcrete {
	g.Fields = schema
	return g
}

func (g *SectionConcrete) GetFields() []field.IFormField {
	return g.Fields
}

func (g *SectionConcrete) GetSchema() []field.IFormField {
	return g.Fields
}

func (g *SectionConcrete) FixedColumns(columns int) *SectionConcrete {
	g.GridColumnMap = map[string]int{"xs": columns}
	return g
}

func (g *SectionConcrete) SetColumns(columns map[string]int) *SectionConcrete {
	g.GridColumnMap = columns
	return g
}

func (g *SectionConcrete) GetGridClasses() string {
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

// Generate Tailwind CSS classes for individual grid items based on their column span
func (g *SectionConcrete) GetSpanClasses(field field.IField) string {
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

func (g *SectionConcrete) GetDebounceRate() string {
	return g.BaseFormFieldLayoutConcrete.CDebounce
}

func (g *SectionConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView(views.Section, g))
}
