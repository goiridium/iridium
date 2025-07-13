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

func NewSelectFilter(name string) *core.Filter {
	return &core.Filter{
		Field: fields.NewSelect(name).Options(map[string]string{
			"Name": "Filter",
			"Joe":  "Smith",
		}),
	}
}
