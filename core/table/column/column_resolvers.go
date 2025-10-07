package column

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterColumnResolvers[T any]() {
	bootstrap.RegisterContextResolver[*ColumnResolvable[T], *ColumConcrete, *context.ColumnContext](
		resolvers.BaseColumnResolver,
		func(ctx *context.ColumnContext, rc *ColumnResolvable[T]) (*ColumConcrete, error) {
			return &ColumConcrete{
				Key:               rc.Key,
				LabelStr:          rc.LabelStr.Get(ctx),
				SortableBool:      rc.SortableBool.Get(ctx),
				SearchableBool:    rc.SearchableBool.Get(ctx),
				WidthStr:          "w-4",
				GormSortQueryFn:   rc.GormSortQueryFn,
				GormSearchQueryFn: rc.GormSearchQueryFn,
				ApiSortQueryFn:    rc.ApiSortQueryFn,
				ApiSearchQueryFn:  rc.ApiSearchQueryFn,
				ArraySearchQueryFn: func(items []interface{}, ctx *context.ColumnSearchQueryContext) []interface{} {
					if rc.ArraySearchQueryFn == nil {
						return items
					}

					// Convert []interface{} to []T
					typedItems := make([]T, len(items))
					for i, item := range items {
						if typed, ok := item.(T); ok {
							typedItems[i] = typed
						}
					}

					// Call the typed function
					result := rc.ArraySearchQueryFn(typedItems, ctx)

					// Convert []T back to []interface{}
					interfaceResult := make([]interface{}, len(result))
					for i, item := range result {
						interfaceResult[i] = item
					}

					return interfaceResult
				},

				ArraySortQueryFn: func(items []interface{}, ctx *context.ColumnSortQueryContext) []interface{} {
					if rc.ArraySortQueryFn == nil {
						return items
					}

					// Convert []interface{} to []T
					typedItems := make([]T, len(items))
					for i, item := range items {
						if typed, ok := item.(T); ok {
							typedItems[i] = typed
						}
					}
					logger.Debug("IN HHHHHERE!")
					// Call the typed function
					result := rc.ArraySortQueryFn(typedItems, ctx)

					// Convert []T back to []interface{}
					interfaceResult := make([]interface{}, len(result))
					for i, item := range result {
						interfaceResult[i] = item
					}

					return interfaceResult
				},
			}, nil
		},
	)
}
