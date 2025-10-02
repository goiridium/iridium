package filters

import (
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/table/filter"
)

func NewFilter(name string) *filter.Filter {
	return &filter.Filter{
		Field: components.NewInputConcrete(name).
			SetLabel("Filter").
			SetInline(true).
			SetAttributes(
				map[string]any{
					"x-model": "filters." + name,
					"@change": "setFilter('" + name + "', $event.target.value)",
				},
			),
		QueryFn: func(query *gorm.DB, ctx filter.FilterQueryContext) {
			defaultQuery(query, ctx)
		},
	}
}

func NewSelectFilter(name string) *filter.Filter {
	// return &filter.Filter{
	// 	Field: fields.NewSelect(name).
	// 		OptionsArr(
	// 			map[string]string{
	// 				"joe":   "Joe",
	// 				"larry": "Larry",
	// 			},
	// 		).
	// 		SetAttributes(
	// 			map[string]any{
	// 				"x-model": "filters." + name,
	// 				"@change": "setFilter('" + name + "', $event.target.value)",
	// 			},
	// 		),
	// 	QueryFn: func(query *gorm.DB, ctx filter.FilterQueryContext) {
	// 		defaultQuery(query, ctx)
	// 	},
	// }
	return nil
}

func NewTabFilter(name string) *filter.Filter {
	// return &filter.Filter{
	// 	Field: blocks.NewTabButton(name).
	// 		SetLabel("Filter").
	// 		SetOptions(
	// 			map[string]string{
	// 				"joe":   "Jane",
	// 				"larry": "Michael",
	// 			},
	// 		).
	// 		SetAttributes(
	// 			map[string]any{
	// 				"x-model":  "filters." + name,
	// 				"x-effect": "setFilter('" + name + "', value)",
	// 			},
	// 		),
	// 	QueryFn: func(query *gorm.DB, ctx filter.FilterQueryContext) {
	// 		defaultQuery(query, ctx)
	// 	},
	// }
	return &filter.Filter{
		Field: nil,
	}
}

func defaultQuery(query *gorm.DB, ctx filter.FilterQueryContext) {
	query.Where("\""+ctx.Name+"\""+" = ?", ctx.Value)
}
