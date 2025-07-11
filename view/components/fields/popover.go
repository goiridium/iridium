package fields

import "iridium/core"

type Popover struct {
	core.BaseField
	title string
}

func NewPopover(field string) *Popover {
	return &Popover{
		BaseField: core.BaseField{
			StructField: field,
		},
		title: field,
	}
}
