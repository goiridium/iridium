package table

import (
	"github.com/iridiumgo/iridium/view/components/fields"
)

type FilterPopover struct {
	fields.Popover
}

// func NewFilterPopover(name string) *FilterPopover {
//	return &FilterPopover{
//		Popover: *fields.NewPopover(name),
//	}
// }
//
// func (p *FilterPopover) FiltersMap(filters []filter.FiltersMap) *FilterPopover {
//	var filterFields []field.FormField
//	for _, filter := range filters {
//		field := filter.GetField()
//		filterFields = append(filterFields, field)
//	}
//	p.Popover.SchemaArr(filterFields)
//	return p
// }
//
// func (p *FilterPopover) GetFields() []field.Field {
//	return p.Popover.GetFields()
// }
