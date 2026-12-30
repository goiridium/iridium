package layout

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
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

func (g *FieldSetConcrete) Component() templ.Component {
	if g.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveViewFromConcrete(viewname.FieldSet, g)
}
