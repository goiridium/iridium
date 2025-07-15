package filters

import (
	"gorm.io/gorm"
	"iridium/core"
	"iridium/network/helpers"
	"iridium/view/components/fields"
)

func NewFilter(name string) *core.Filter {
	return &core.Filter{
		Field: fields.NewInput(helpers.WrapFilterName(name)).SetLabel("Filter").SetInline(true),
		Query: func(query *gorm.DB, ctx core.FilterQueryContext) {
			defaultQuery(query, ctx)
		},
	}
}

func NewSelectFilter(name string) *core.Filter {
	return &core.Filter{
		Field: fields.NewSelect(helpers.WrapFilterName(name)).Options(map[string]string{
			"joe":   "Joe",
			"larry": "Larry",
		}),
		Query: func(query *gorm.DB, ctx core.FilterQueryContext) {
			defaultQuery(query, ctx)
		},
	}
}

func defaultQuery(query *gorm.DB, ctx core.FilterQueryContext) {
	query.Where("\""+ctx.Name+"\""+" = ?", ctx.Value)
}
