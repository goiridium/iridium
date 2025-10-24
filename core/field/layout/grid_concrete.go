package layout

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/util"
)

type GridConcrete struct {
	*field.BaseFormFieldLayoutConcrete
}

func NewGridConcrete(name string) *GridConcrete {
	return &GridConcrete{
		BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name),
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
	g.GridColumnMap = map[string]int{"xs": columns}
	return g
}

func (g *GridConcrete) SetColumns(columns map[string]int) *GridConcrete {
	g.GridColumnMap = columns
	return g
}

func (g *GridConcrete) GetDebounceRate() string {
	return g.BaseFormFieldLayoutConcrete.CDebounce
}

func (g *GridConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView(views.Grid, g))
}
