package table

import (
	"strings"

	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/table/column"
	"github.com/asosick/iridium/core/table/filter"
	"github.com/asosick/iridium/core/util"
)

type ResolvableTable[M any] struct {
	Slug               string
	ColumnsMap         *collections.OrderedMap[string, IResolvableColumn[M]]
	BulkActionsArr     []action.IResolvableAction
	ActionsArr         []action.IResolvableAction
	Sort               []Sort
	FiltersMap         *collections.OrderedMap[string, filter.Filters]
	PaginationOptions  PaginationOptions
	PaginateBool       bool
	InfiniteScrollBool util.Resolvable[context.ColumnContext, bool]
	ModelDriver        driver.Driver[M]
}

func NewTable[M any](slug string) *ResolvableTable[M] {
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}
	return &ResolvableTable[M]{
		Slug:           slug,
		ColumnsMap:     collections.NewOrderedMap[string, IResolvableColumn[M]](),
		BulkActionsArr: make([]action.IResolvableAction, 0),
		ActionsArr:     make([]action.IResolvableAction, 0),
		FiltersMap:     collections.NewOrderedMap[string, filter.Filters](),
		Sort:           make([]Sort, 0),
	}
}

// Setters

func (rt *ResolvableTable[T]) Driver(driver driver.Driver[T]) *ResolvableTable[T] {
	rt.ModelDriver = driver
	return rt
}

func (rt *ResolvableTable[M]) Columns(columns ...IResolvableColumn[M]) *ResolvableTable[M] {
	for _, c := range columns {
		rt.ColumnsMap.Set(c.GetKey(), c)
	}
	return rt
}

func (rt *ResolvableTable[M]) BulkActions(actions ...action.IResolvableAction) *ResolvableTable[M] {
	rt.BulkActionsArr = actions
	return rt
}

func (rt *ResolvableTable[M]) Actions(actions ...action.IResolvableAction) *ResolvableTable[M] {
	for _, a := range actions {
		a.ISetSlug(rt.Slug + "/action/" + a.GetName())
	}
	rt.ActionsArr = actions
	return rt
}

func (rt *ResolvableTable[M]) InfiniteScroll() *ResolvableTable[M] {
	util.SetFieldValue(&rt.InfiniteScrollBool, true)
	return rt
}

func (rt *ResolvableTable[M]) Filters(filters ...filter.Filters) *ResolvableTable[M] {
	for _, f := range filters {
		rt.FiltersMap.Set(f.GetField().GetName(), f)
	}
	return rt
}

// Getters

func (rt *ResolvableTable[M]) GetColumnList(ctx context.ColumnContext) []string {
	var columnList = make([]string, 0)
	for _, key := range rt.ColumnsMap.Keys() {
		columnList = append(columnList, key)
	}
	return columnList
}

func (rt *ResolvableTable[M]) GetColumns() *collections.OrderedMap[string, IResolvableColumn[M]] {
	return rt.ColumnsMap
}

func (rt *ResolvableTable[T]) GetBulkActions() []action.IResolvableAction {
	return rt.BulkActionsArr
}

func (rt *ResolvableTable[T]) GetFilterList() []filter.Filters {
	return rt.FiltersMap.Values()
}

func (rt *ResolvableTable[T]) GetDriver() driver.Driver[T] {
	return rt.ModelDriver
}

// Resolvers

func (rt *ResolvableTable[M]) Resolve(context *context.ColumnContext) *ConcreteTable {
	return &ConcreteTable{
		Slug:               rt.Slug,
		ColumnsMap:         rt.resolveColumns(context),
		BulkActionsArr:     rt.resolveBulkActions(context).Values(),
		ActionsArr:         rt.resolveActions(context).Values(),
		SortArr:            rt.Sort,
		FiltersMap:         rt.FiltersMap,
		PaginationOptions:  rt.PaginationOptions,
		PaginateBool:       rt.PaginateBool,
		InfiniteScrollBool: rt.InfiniteScrollBool.Get(context),
	}
}

func (rt *ResolvableTable[M]) resolveColumns(c *context.ColumnContext) *collections.OrderedMap[string, column.Column] {
	var columns = collections.NewOrderedMap[string, column.Column]()
	for _, pair := range rt.ColumnsMap.Items() {
		if pair.Value.IsHidden(c) {
			continue
		}
		columns.Set(pair.Key, pair.Value.Resolve(c))
	}
	return columns
}

func (rt *ResolvableTable[M]) resolveBulkActions(c *context.ColumnContext) *collections.OrderedMap[string, action.IConcreteAction] {
	var actions = collections.NewOrderedMap[string, action.IConcreteAction]()
	for _, a := range rt.BulkActionsArr {
		actions.Set(a.GetName(), a.Resolve(c.Writer, c.Request))
	}
	return actions
}

func (rt *ResolvableTable[M]) resolveActions(c *context.ColumnContext) *collections.OrderedMap[string, action.IConcreteAction] {
	var actions = collections.NewOrderedMap[string, action.IConcreteAction]()
	for _, a := range rt.ActionsArr {
		actions.Set(a.GetName(), a.Resolve(c.Writer, c.Request))
	}
	return actions
}

func (rt *ResolvableTable[T]) ResolveColumns(ctx *context.ColumnContext) *collections.OrderedMap[string, column.Column] {
	var columns = collections.NewOrderedMap[string, column.Column]()
	for _, pair := range rt.ColumnsMap.Items() {
		columns.Set(pair.Key, pair.Value.Resolve(ctx))
	}
	return columns
}
