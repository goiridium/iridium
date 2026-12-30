package layout

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type GridConcrete struct {
	*field.BaseFormFieldLayoutConcrete
}

func NewGridConcrete(name string) *GridConcrete {
	return &GridConcrete{
		BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name),
	}
}

func (g *GridConcrete) Schema(fields ...field.IField) *GridConcrete {
	g.Fields = fields
	return g
}

func (g *GridConcrete) GetFields() []field.IField {
	return g.Fields
}

func (g *GridConcrete) GetSchema() []field.IField {
	return g.Fields
}

func (g *GridConcrete) FixedColumns(columns int) *GridConcrete {
	g.GridColumnMap = map[string]int{"xs": columns}
	return g
}

func (g *GridConcrete) SetColumns(columns map[string]int) *GridConcrete {
	g.GridColumnMap = columns
	return g
}

func (g *GridConcrete) Component() templ.Component {
	if g.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveViewFromConcrete(viewname.Grid, g)
}
