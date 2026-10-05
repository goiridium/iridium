package layout

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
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
	return bootstrap.MustResolveViewFromConcrete(views.Card, g)
}
