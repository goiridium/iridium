package table

import (
	"iridium/core"
	"iridium/view/components/fields"
)

type FilterPopover struct {
	fields.Popover
}

func NewFilterPopover(name string) *FilterPopover {
	return &FilterPopover{
		Popover: *fields.NewPopover(name),
	}
}

func (p *FilterPopover) SetFilters(filters []core.Filters) *FilterPopover {
	var filterFields []core.Field
	for _, filter := range filters {
		field := filter.GetField()
		filterFields = append(filterFields, field)
	}
	p.Popover.SetFields(filterFields)
	return p
}

func (p *FilterPopover) GetFields() []core.Field {
	return p.Popover.GetFields()
}
