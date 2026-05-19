package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/field"
)

type ColorConcrete struct {
	*field.BaseFormFieldConcrete
	*bfield.ColorBlock
}

func NewColorConcrete(name string) *ColorConcrete {
	return &ColorConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		ColorBlock:            bfield.NewColorBlock(),
	}
}

func (c *ColorConcrete) GetName() string {
	return c.DataPathStr
}

func (c *ColorConcrete) Component() templ.Component {
	if c.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.FormColor, c)
}
