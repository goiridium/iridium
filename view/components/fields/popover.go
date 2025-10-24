package fields

import (
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/layout"
)

type Popover struct {
	field.BaseFieldConcrete
	Button      *blocks.ButtonConcrete
	Description string
	Grid        *layout.GridConcrete
}

func NewPopover(name string) *Popover {
	return &Popover{
		BaseFieldConcrete: field.BaseFieldConcrete{
			NameStr: name,
		},
		Button: blocks.NewButton("Open").SetStyle(config.ButtonStylePrimary),
		Grid:   layout.NewGridConcrete(name).FixedColumns(2),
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

func (p *Popover) SetButton(b *blocks.ButtonConcrete) *Popover {
	p.Button = b
	return p
}

func (p *Popover) GetButton() *blocks.ButtonConcrete {
	return p.Button
}

func (p *Popover) SetAttributes(attributes map[string]any) *Popover {
	p.BaseFieldConcrete.AttributesMap = attributes
	return p
}
