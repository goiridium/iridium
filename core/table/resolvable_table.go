package table

import (
	"iridium/core/action"
	"iridium/core/collections"
	"iridium/core/context"
)

type ResolvableTable[M any] struct {
	Columns     *collections.OrderedMap[string, IResolvableColumn]
	BulkActions []*action.ConcreteAction[M]
	Sort        []Sort
	Filters     *collections.OrderedMap[string, Filters]
	Pagination  PaginationOptions
	Paginate    bool
}

func NewTable[M any](columns ...IResolvableColumn) *ResolvableTable[M] {
	var columnMap collections.OrderedMap[string, IResolvableColumn]
	for _, column := range columns {
		columnMap.Set(column.GetKey(), column)
	}

	return &ResolvableTable[M]{
		Columns:     &columnMap,
		BulkActions: make([]*action.ConcreteAction[M], 0),
		Filters:     collections.NewOrderedMap[string, Filters](),
		Sort:        make([]Sort, 0),
	}
}

func (rt *ResolvableTable[M]) SetColumns(schema ...IResolvableColumn) *ResolvableTable[M] {
	for _, column := range schema {
		rt.Columns.Set(column.GetKey(), column)
	}
	return rt
}

func (rt *ResolvableTable[M]) Resolve(context *context.ColumnContext) ConcreteTable[M] {
	var columns collections.OrderedMap[string, Column]
	for _, pair := range rt.Columns.Items() {
		columns.Set(pair.Key, pair.Value.Resolve(context))
	}

	return ConcreteTable[M]{
		Columns: &columns,
	}
}
