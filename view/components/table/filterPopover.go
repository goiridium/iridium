package table

import (
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/table/filter"
	"github.com/asosick/iridium/view/components/fields"
)

type FilterPopover struct {
	fields.Popover
}

func NewFilterPopover(name string) *FilterPopover {
	return &FilterPopover{
		Popover: *fields.NewPopover(name),
	}
}

func (p *FilterPopover) SetFilters(filters []filter.Filters) *FilterPopover {
	var filterFields []field.Field
	for _, filter := range filters {
		field := filter.GetField()
		filterFields = append(filterFields, field)
	}
	p.Popover.SetFields(filterFields)
	return p
}

func (p *FilterPopover) GetFields() []field.Field {
	return p.Popover.GetFields()
}
