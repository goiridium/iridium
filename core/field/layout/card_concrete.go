package layout

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type CardConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	DescriptionStr        string
	InlineBool            bool
	AsideBool             bool
	CollapsibleBool       bool
	StartCollapsedBool    bool
	CollapseDurationMsInt int
	CollapseMinPxInt      int
	NoHeaderBool          bool
	HeaderPositionStr     string
}

func NewCardConcrete(name string) *CardConcrete {
	return &CardConcrete{
		BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name),
		CollapseDurationMsInt:       500,
		CollapseMinPxInt:            0,
	}
}

func (g *CardConcrete) Schema(fields ...field.IField) *CardConcrete {
	g.Fields = fields
	return g
}

func (g *CardConcrete) GetFields() []field.IField {
	return g.Fields
}

func (g *CardConcrete) GetSchema() []field.IField {
	return g.Fields
}

func (g *CardConcrete) FixedColumns(columns int) *CardConcrete {
	g.GridColumnMap = map[string]int{"xs": columns}
	return g
}

func (g *CardConcrete) SetColumns(columns map[string]int) *CardConcrete {
	g.GridColumnMap = columns
	return g
}

func (g *CardConcrete) Component() templ.Component {
	if g.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveViewFromConcrete(viewname.Card, g)
}
