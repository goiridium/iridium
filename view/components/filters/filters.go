package filters

import (
	"gorm.io/gorm"
	"iridium/core"
	"iridium/view/components/fields"
)

func NewFilter(name string) *core.Filter {
	return &core.Filter{
		Field: fields.NewResolvedInput(name).
			SetLabel("Filter").
			SetInline(true).
			SetAttributes(map[string]any{
				"x-model": "filters." + name,
				"@change": "setFilter('" + name + "', $event.target.value)",
			}),
		Query: func(query *gorm.DB, ctx core.FilterQueryContext) {
			defaultQuery(query, ctx)
		},
	}
}

func NewSelectFilter(name string) *core.Filter {
	return &core.Filter{
		Field: fields.NewSelect(name).
			Options(map[string]string{
				"joe":   "Joe",
				"larry": "Larry",
			}).
			SetAttributes(map[string]any{
				"x-model": "filters." + name,
				"@change": "setFilter('" + name + "', $event.target.value)",
			}),
		Query: func(query *gorm.DB, ctx core.FilterQueryContext) {
			defaultQuery(query, ctx)
		},
	}
}

func defaultQuery(query *gorm.DB, ctx core.FilterQueryContext) {
	query.Where("\""+ctx.Name+"\""+" = ?", ctx.Value)
}
