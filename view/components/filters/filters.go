package filters

import (
	"gorm.io/gorm"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/view/components/fields"
)

func NewFilter(name string) *table.Filter {
	return &table.Filter{
		Field: fields.NewResolvedInput(name).
			SetLabel("Filter").
			SetInline(true).
			SetAttributes(map[string]any{
				"x-model": "filters." + name,
				"@change": "setFilter('" + name + "', $event.target.value)",
			}),
		Query: func(query *gorm.DB, ctx table.FilterQueryContext) {
			defaultQuery(query, ctx)
		},
	}
}

func NewSelectFilter(name string) *table.Filter {
	return &table.Filter{
		Field: fields.NewSelect(name).
			Options(map[string]string{
				"joe":   "Joe",
				"larry": "Larry",
			}).
			SetAttributes(map[string]any{
				"x-model": "filters." + name,
				"@change": "setFilter('" + name + "', $event.target.value)",
			}),
		Query: func(query *gorm.DB, ctx table.FilterQueryContext) {
			defaultQuery(query, ctx)
		},
	}
}

func NewTabFilter(name string) *table.Filter {
	return &table.Filter{
		Field: fields.NewTabButton(name).
			SetLabel("Filter").
			SetOptions(map[string]string{
				"joe":   "Jane",
				"larry": "Michael",
			}).
			SetAttributes(map[string]any{
				"x-model":  "filters." + name,
				"x-effect": "setFilter('" + name + "', value)",
			}),
		Query: func(query *gorm.DB, ctx table.FilterQueryContext) {
			defaultQuery(query, ctx)
		},
	}
}

func defaultQuery(query *gorm.DB, ctx table.FilterQueryContext) {
	query.Where("\""+ctx.Name+"\""+" = ?", ctx.Value)
}
