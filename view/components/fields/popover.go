package fields

import (
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
)

type Popover struct {
	field.BaseFieldConcrete
	Button      *components.ButtonConcrete
	Description string
	Grid        *layout.GridConcrete
}

func NewPopover(name string) *Popover {
	return &Popover{
		BaseFieldConcrete: field.BaseFieldConcrete{
			NameStr: name,
		},
		Button: components.NewButton("Open").SetStyle(components.ButtonStylePrimary),
		Grid:   layout.NewGridConcrete().FixedColumns(2),
	}
}

func (p *Popover) SetTitle(title string) *Popover {
	p.LabelStr = title
	return p
}

func (p *Popover) SetDescription(description string) *Popover {
	p.Description = description
	return p
}

func (p *Popover) SetGrid(grid *layout.GridConcrete) *Popover {
	p.Grid = grid
	return p
}

func (p *Popover) SetFields(fields []field.IFormField) *Popover {
	p.Grid.SetFields(fields)
	return p
}

func (p *Popover) GetFields() []field.IFormField {
	return p.Grid.GetFields()
}

func (p *Popover) SetButton(b *components.ButtonConcrete) *Popover {
	p.Button = b
	return p
}

func (p *Popover) GetButton() *components.ButtonConcrete {
	return p.Button
}

func (p *Popover) SetAttributes(attributes map[string]any) *Popover {
	p.BaseFieldConcrete.AttributesMap = attributes
	return p
}
