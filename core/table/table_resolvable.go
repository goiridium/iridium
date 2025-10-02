package table

import (
	"strings"

	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/core/util"
)

type TableResolvable[M any] struct {
	Slug               string
	ColumnsMap         *collections.OrderedMap[string, IColumnResolvable[M]]
	BulkActionsArr     []action.IResolvableAction
	ActionsArr         []action.IResolvableAction
	Sort               []Sort
	FiltersMap         *collections.OrderedMap[string, filter.IFilters]
	PaginationOptions  PaginationOptions
	PaginateBool       bool
	InfiniteScrollBool util.Resolvable[*context.ColumnContext, bool]
	ModelDriver        driver.IDriver[M]
}

func NewTable[M any](slug string) *TableResolvable[M] {
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}
	return &TableResolvable[M]{
		Slug:           slug,
		ColumnsMap:     collections.NewOrderedMap[string, IColumnResolvable[M]](),
		BulkActionsArr: make([]action.IResolvableAction, 0),
		ActionsArr:     make([]action.IResolvableAction, 0),
		FiltersMap:     collections.NewOrderedMap[string, filter.IFilters](),
		Sort:           make([]Sort, 0),
	}
}

// Setters

func (rt *TableResolvable[T]) Driver(driver driver.IDriver[T]) *TableResolvable[T] {
	rt.ModelDriver = driver
	return rt
}

func (rt *TableResolvable[M]) Columns(columns ...IColumnResolvable[M]) *TableResolvable[M] {
	for _, c := range columns {
		rt.ColumnsMap.Set(c.GetKey(), c)
	}
	return rt
}

func (rt *TableResolvable[M]) BulkActions(actions ...action.IResolvableAction) *TableResolvable[M] {
	rt.BulkActionsArr = actions
	return rt
}

func (rt *TableResolvable[M]) Actions(actions ...action.IResolvableAction) *TableResolvable[M] {
	for _, a := range actions {
		a.ISetSlug(rt.Slug + "/action/" + a.GetName())
	}
	rt.ActionsArr = actions
	return rt
}

func (rt *TableResolvable[M]) InfiniteScroll() *TableResolvable[M] {
	util.SetFieldValue(&rt.InfiniteScrollBool, true)
	return rt
}

func (rt *TableResolvable[M]) Filters(filters ...filter.IFilters) *TableResolvable[M] {
	for _, f := range filters {
		rt.FiltersMap.Set(f.GetField().GetName(), f)
	}
	return rt
}

// Getters

func (rt *TableResolvable[M]) GetColumnList(ctx context.ColumnContext) []string {
	var columnList = make([]string, 0)
	for _, key := range rt.ColumnsMap.Keys() {
		columnList = append(columnList, key)
	}
	return columnList
}

func (rt *TableResolvable[M]) GetColumns() *collections.OrderedMap[string, IColumnResolvable[M]] {
	return rt.ColumnsMap
}

func (rt *TableResolvable[T]) GetBulkActions() []action.IResolvableAction {
	return rt.BulkActionsArr
}

func (rt *TableResolvable[T]) GetFilterList() []filter.IFilters {
	return rt.FiltersMap.Values()
}

func (rt *TableResolvable[T]) GetDriver() driver.IDriver[T] {
	return rt.ModelDriver
}

// Resolvers

func (rt *TableResolvable[M]) Resolve(context *context.ColumnContext) *TableConcrete {
	return &TableConcrete{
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

func (rt *TableResolvable[M]) resolveColumns(c *context.ColumnContext) *collections.OrderedMap[string, column.IColumn] {
	var columns = collections.NewOrderedMap[string, column.IColumn]()
	for _, pair := range rt.ColumnsMap.Items() {
		if pair.Value.IsHidden(c) {
			continue
		}
		columns.Set(pair.Key, pair.Value.Resolve(c))
	}
	return columns
}

func (rt *TableResolvable[M]) resolveBulkActions(c *context.ColumnContext) *collections.OrderedMap[string, action.IActionConcrete] {
	var actions = collections.NewOrderedMap[string, action.IActionConcrete]()
	for _, a := range rt.BulkActionsArr {
		actions.Set(a.GetName(), a.Resolve(c.Writer, c.Request))
	}
	return actions
}

func (rt *TableResolvable[M]) resolveActions(c *context.ColumnContext) *collections.OrderedMap[string, action.IActionConcrete] {
	var actions = collections.NewOrderedMap[string, action.IActionConcrete]()
	for _, a := range rt.ActionsArr {
		actions.Set(a.GetName(), a.Resolve(c.Writer, c.Request))
	}
	return actions
}

func (rt *TableResolvable[T]) ResolveColumns(ctx *context.ColumnContext) *collections.OrderedMap[string, column.IColumn] {
	var columns = collections.NewOrderedMap[string, column.IColumn]()
	for _, pair := range rt.ColumnsMap.Items() {
		columns.Set(pair.Key, pair.Value.Resolve(ctx))
	}
	return columns
}
