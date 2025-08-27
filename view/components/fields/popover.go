package fields

import (
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/field/layout"
)

type Popover struct {
	field.BaseConcreteField
	Button      *components.Button
	Description string
	Grid        *layout.ConcreteGrid
}

func NewPopover(name string) *Popover {
	return &Popover{
		BaseConcreteField: field.BaseConcreteField{
			NameStr: name,
		},
		Button: components.NewButton("Open").SetStyle(components.ButtonStylePrimary),
		Grid:   layout.NewResolvedGrid().FixedColumns(2),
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

func (p *Popover) SetGrid(grid *layout.ConcreteGrid) *Popover {
	p.Grid = grid
	return p
}

func (p *Popover) SetFields(fields []field.FormField) *Popover {
	p.Grid.SetFields(fields)
	return p
}

func (p *Popover) GetFields() []field.FormField {
	return p.Grid.GetFields()
}

func (p *Popover) SetButton(b *components.Button) *Popover {
	p.Button = b
	return p
}

func (p *Popover) GetButton() *components.Button {
	return p.Button
}

func (p *Popover) SetAttributes(attributes map[string]any) *Popover {
	p.BaseConcreteField.AttributesMap = attributes
	return p
}
