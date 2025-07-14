package filters

import (
	"gorm.io/gorm"
	"iridium/core"
	"iridium/view/components/fields"
)

func filterNameWrap(name string) string {
	return "filter[" + name + "]"
}

func NewFilter(name string) *core.Filter {
	return &core.Filter{
		Field: fields.NewInput(filterNameWrap(name)).SetLabel("Filter").SetInline(true),
		Query: func(query *gorm.DB, ctx core.FilterQueryContext) {
			query.Where(ctx.Name+" = ?", ctx.Value)
		},
	}
}

func NewSelectFilter(name string) *core.Filter {
	return &core.Filter{
		Field: fields.NewSelect(filterNameWrap(name)).Options(map[string]string{
			"joe":   "Joe",
			"larry": "Larry",
		}),
		Query: func(query *gorm.DB, ctx core.FilterQueryContext) {
			query.Where(ctx.Name+" = ?", ctx.Value)
		},
	}
}
