package table

import (
	"fmt"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/table/column"
	"github.com/asosick/iridium/core/table/filter"
	"github.com/asosick/iridium/core/util"
	"strings"
)

type ResolvableTable[M any] struct {
	Slug           string
	Columns        *collections.OrderedMap[string, IResolvableColumn[M]]
	BulkActions    []action.IResolvableAction
	Actions        []action.IResolvableAction
	Sort           []Sort
	Filters        *collections.OrderedMap[string, filter.Filters]
	Pagination     PaginationOptions
	Paginate       bool
	InfiniteScroll util.Resolvable[context.ColumnContext, bool]
	Driver         driver.Driver[M]
}

// Make the resolvable table contain the defaults from the request.

func NewTable[M any](slug string) *ResolvableTable[M] {
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}
	return &ResolvableTable[M]{
		Slug:        slug,
		Columns:     collections.NewOrderedMap[string, IResolvableColumn[M]](),
		BulkActions: make([]action.IResolvableAction, 0),
		Actions:     make([]action.IResolvableAction, 0),
		Filters:     collections.NewOrderedMap[string, filter.Filters](),
		Sort:        make([]Sort, 0),
	}
}

func (rt *ResolvableTable[M]) SetColumns(columns ...IResolvableColumn[M]) *ResolvableTable[M] {
	for _, column := range columns {
		rt.Columns.Set(column.GetKey(), column)
	}
	return rt
}

func (rt *ResolvableTable[M]) SetBulkActions(actions ...action.IResolvableAction) *ResolvableTable[M] {
	rt.BulkActions = actions
	return rt
}

func (rt *ResolvableTable[M]) SetActions(actions ...action.IResolvableAction) *ResolvableTable[M] {
	for _, a := range actions {
		a.ISetSlug(rt.Slug + "/action/" + a.GetName())
		fmt.Println(a.GetSlug())
	}
	rt.Actions = actions
	return rt
}

func (rt *ResolvableTable[M]) SetInfiniteScroll(value any) *ResolvableTable[M] {
	util.SetFieldValue(&rt.InfiniteScroll, value)
	return rt
}

func (rt *ResolvableTable[M]) SetFilters(filters ...filter.Filters) *ResolvableTable[M] {
	for _, filter := range filters {
		rt.Filters.Set(filter.GetField().GetName(), filter)
	}
	return rt
}

func (rt *ResolvableTable[M]) Resolve(context *context.ColumnContext) *ConcreteTable {
	return &ConcreteTable{
		Slug:           rt.Slug,
		Columns:        rt.resolveColumns(context),
		BulkActions:    rt.resolveBulkActions(context).Values(),
		Actions:        rt.resolveActions(context).Values(),
		Sort:           rt.Sort,
		Filters:        rt.Filters,
		Pagination:     rt.Pagination,
		Paginate:       rt.Paginate,
		InfiniteScroll: rt.InfiniteScroll.Get(context),
	}
}

func (rt *ResolvableTable[M]) resolveColumns(c *context.ColumnContext) *collections.OrderedMap[string, column.Column] {
	var columns = collections.NewOrderedMap[string, column.Column]()
	for _, pair := range rt.Columns.Items() {
		if pair.Value.IsHidden(c) {
			continue
		}
		columns.Set(pair.Key, pair.Value.Resolve(c))
	}
	return columns
}

func (rt *ResolvableTable[M]) resolveBulkActions(c *context.ColumnContext) *collections.OrderedMap[string, action.IConcreteAction] {
	var actions = collections.NewOrderedMap[string, action.IConcreteAction]()
	for _, a := range rt.BulkActions {
		actions.Set(a.GetName(), a.Resolve(c.Writer, c.Request))
	}
	return actions
}

func (rt *ResolvableTable[M]) resolveActions(c *context.ColumnContext) *collections.OrderedMap[string, action.IConcreteAction] {
	var actions = collections.NewOrderedMap[string, action.IConcreteAction]()
	for _, a := range rt.Actions {
		actions.Set(a.GetName(), a.Resolve(c.Writer, c.Request))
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

func (rt *ResolvableTable[T]) GetBulkActions() []action.IResolvableAction {
	return rt.BulkActions
}

func (rt *ResolvableTable[T]) GetFilterList() []filter.Filters {
	return rt.Filters.Values()
}

func (rt *ResolvableTable[T]) GetDriver() driver.Driver[T] {
	return rt.Driver
}

func (rt *ResolvableTable[T]) ResolveColumns(ctx *context.ColumnContext) *collections.OrderedMap[string, column.Column] {
	var columns = collections.NewOrderedMap[string, column.Column]()
	for _, pair := range rt.Columns.Items() {
		columns.Set(pair.Key, pair.Value.Resolve(ctx))
	}
	return columns
}

func (rt *ResolvableTable[T]) SetDriver(driver driver.Driver[T]) *ResolvableTable[T] {
	rt.Driver = driver
	return rt
}
