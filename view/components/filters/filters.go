package filters

import (
	"iridium/core"
	"iridium/view/components/fields"
)

func NewFilter(name string) *core.Filter {
	return &core.Filter{
		Field: fields.NewInput(name).SetLabel("Filter").SetInline(true),
	}
}

type SelectFilter struct {
	core.Filter
}
