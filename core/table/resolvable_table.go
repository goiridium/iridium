package table

import (
	"iridium/core/action"
	"iridium/core/collections"
	"iridium/core/context"
)

type ResolvableTable[M any] struct {
	Columns     *collections.OrderedMap[string, IResolvableColumn[M]]
	BulkActions []action.ResolvableAction[context.RecordActionContext[M]]
	Actions     []action.ResolvableAction[context.RecordActionContext[M]]
	Sort        []Sort
	Filters     *collections.OrderedMap[string, Filters]
	Pagination  PaginationOptions
	Paginate    bool
}

func NewTable[M any](columns ...IResolvableColumn[M]) *ResolvableTable[M] {
	columnMap := collections.NewOrderedMap[string, IResolvableColumn[M]]()
	for _, column := range columns {
		columnMap.Set(column.GetKey(), column)
	}

	return &ResolvableTable[M]{
		Columns:     columnMap,
		BulkActions: make([]action.ResolvableAction[context.RecordActionContext[M]], 0),
		Actions:     make([]action.ResolvableAction[context.RecordActionContext[M]], 0),
		Filters:     collections.NewOrderedMap[string, Filters](),
		Sort:        make([]Sort, 0),
	}
}

func (rt *ResolvableTable[M]) SetColumns(schema ...IResolvableColumn[M]) *ResolvableTable[M] {
	for _, column := range schema {
		rt.Columns.Set(column.GetKey(), column)
	}
	return rt
}

func (rt *ResolvableTable[M]) SetBulkActions(actions ...action.ResolvableAction[context.RecordActionContext[M]]) *ResolvableTable[M] {
	rt.BulkActions = actions
	return rt
}

func (rt *ResolvableTable[M]) SetActions(actions ...action.ResolvableAction[context.RecordActionContext[M]]) *ResolvableTable[M] {
	rt.Actions = actions
	return rt
}

func (rt *ResolvableTable[M]) Resolve(context *context.ColumnContext) *ConcreteTable[M] {

	return &ConcreteTable[M]{
		Columns:     rt.resolveColumns(context),
		BulkActions: rt.resolveBulkActions(context).Values(),
		Actions:     rt.resolveActions(context).Values(),
		Sort:        rt.Sort,
		Filters:     rt.Filters,
		Pagination:  rt.Pagination,
		Paginate:    rt.Paginate,
	}
}

func (rt *ResolvableTable[M]) resolveColumns(c *context.ColumnContext) *collections.OrderedMap[string, Column] {
	var columns = collections.NewOrderedMap[string, Column]()
	for _, pair := range rt.Columns.Items() {
		if pair.Value.IsHidden(c) {
			continue
		}
		columns.Set(pair.Key, pair.Value.Resolve(c))
	}
	return columns
}

func (rt *ResolvableTable[M]) resolveBulkActions(c *context.ColumnContext) *collections.OrderedMap[string, action.ConcreteAction[context.RecordActionContext[M]]] {
	var actions = collections.NewOrderedMap[string, action.ConcreteAction[context.RecordActionContext[M]]]()
	for _, a := range rt.BulkActions {
		//if action.IsHidden(context) {
		//	continue
		//}
		ctx := &context.RecordActionContext[M]{}
		actions.Set(a.GetName(), a.Resolve(ctx))
	}
	return actions
}

func (rt *ResolvableTable[M]) resolveActions(c *context.ColumnContext) *collections.OrderedMap[string, action.ConcreteAction[context.RecordActionContext[M]]] {
	var actions = collections.NewOrderedMap[string, action.ConcreteAction[context.RecordActionContext[M]]]()
	for _, a := range rt.Actions {
		//if action.IsHidden(context) {
		//	continue
		//}
		ctx := &context.RecordActionContext[M]{}
		actions.Set(a.GetName(), a.Resolve(ctx))
	}
	return actions
}

//func (rt *ResolvableTable[M]) GetStateCallbacks() map[string]func(ctx *context.TableCellContext[M]) any {
//	var m = map[string]func(ctx *context.TableCellContext[M]) any{}
//	for _, column := range rt.Columns.Values() {
//		m[column.GetKey()] = column.GetStateCallback()
//	}
//	return m
//}

func (rt *ResolvableTable[M]) GetColumnList(ctx context.ColumnContext) []string {
	var columnList = make([]string, 0)
	for _, key := range rt.Columns.Keys() {
		columnList = append(columnList, key)
	}
	return columnList
}

func (rt *ResolvableTable[M]) GetColumns() *collections.OrderedMap[string, IResolvableColumn[M]] {
	return rt.Columns
}

func (rt *ResolvableTable[T]) GetBulkActions() []action.ResolvableAction[context.RecordActionContext[T]] {
	return rt.BulkActions
}

func (rt *ResolvableTable[T]) GetFilterList() []Filters {
	return rt.Filters.Values()
}
