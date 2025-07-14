package filters

import (
	"iridium/core"
	"iridium/view/components/fields"
)

func filterNameWrap(name string) string {
	return "filter[" + name + "]"
}

func NewFilter(name string) *core.Filter {
	return &core.Filter{
		Field: fields.NewInput(filterNameWrap(name)).SetLabel("Filter").SetInline(true),
	}
}

func NewSelectFilter(name string) *core.Filter {
	return &core.Filter{
		Field: fields.NewSelect(filterNameWrap(name)).Options(map[string]string{
			"joe":   "Joe",
			"larry": "Larry",
		}),
	}
}
