package fields

import (
	"github.com/asosick/iridium/core/field"
)

type Popover struct {
	field.BaseConcreteField
	Button      *Button
	Description string
	Grid        *Grid
}

func NewPopover(name string) *Popover {
	return &Popover{
		BaseConcreteField: field.BaseConcreteField{
			Name: name,
		},
		Button: NewButton("Open").SetStyle(ButtonStyleOutline),
		Grid:   NewResolvedGrid().FixedColumns(2),
	}
}

func (p *Popover) SetTitle(title string) *Popover {
	p.Label = title
	return p
}

func (p *Popover) SetDescription(description string) *Popover {
	p.Description = description
	return p
}

func (p *Popover) SetGrid(grid *Grid) *Popover {
	p.Grid = grid
	return p
}

func (p *Popover) SetFields(fields []field.Field) *Popover {
	p.Grid.SetFields(fields)
	return p
}

func (p *Popover) GetFields() []field.Field {
	return p.Grid.GetFields()
}

func (p *Popover) SetButton(b *Button) *Popover {
	p.Button = b
	return p
}

func (p *Popover) GetButton() *Button {
	return p.Button
}

func (p *Popover) SetAttributes(attributes map[string]any) *Popover {
	p.BaseConcreteField.Attributes = attributes
	return p
}
