package fields

import "iridium/core"

type Popover struct {
	core.BaseField
	Button      *Button
	Description string
	Grid        *Grid
}

func NewPopover(name string) *Popover {
	return &Popover{
		BaseField: core.BaseField{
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

func (p *Popover) SetFields(fields []core.Field) *Popover {
	p.Grid.SetFields(fields)
	return p
}

func (p *Popover) GetFields() []core.Field {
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
	p.BaseField.Attributes = attributes
	return p
}
