package table

import (
	"fmt"
	"strings"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/util"
)

type TableResolvable[M any] struct {
	Slug               string
	ColumnsMap         *collections.OrderedMap[string, IColumnResolvable[M]]
	BulkActionsArr     []actions.IActionResolvable[*context.RecordActionContext[M]]
	ActionsArr         []*action.RowActionResolvable[M]
	Sort               []Sort
	FiltersMap         *collections.OrderedMap[string, driver.IDriverFilter[M]]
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
		BulkActionsArr: make([]actions.IActionResolvable[*context.RecordActionContext[M]], 0),
		ActionsArr:     make([]*action.RowActionResolvable[M], 0),
		FiltersMap:     collections.NewOrderedMap[string, driver.IDriverFilter[M]](),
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

func (rt *TableResolvable[M]) BulkActions(actions ...actions.IActionResolvable[*context.RecordActionContext[M]]) *TableResolvable[M] {
	for _, a := range actions {

		a.ISetSlug(rt.Slug + "/table/bulk-action/" + a.GetSlug())
	}
	rt.BulkActionsArr = actions
	return rt
}

func (rt *TableResolvable[M]) Actions(actions ...*action.RowActionResolvable[M]) *TableResolvable[M] {
	for _, a := range actions {
		a.ISetSlug(rt.Slug + "/table/actions/{id}/" + a.GetName())
		a.SetDriver(rt.ModelDriver)
		// Register the custom action routes
		bootstrap.RegisterAction[*action.RowActionResolvable[M], *context.TableRowActionContext[M]](
			a.GetSlug(),
			a.CallbackFn,
		)
	}
	for _, a := range actions {
		fmt.Printf("LMAO %v", a.GetSlug())
	}
	rt.ActionsArr = actions
	return rt
}

func (rt *TableResolvable[M]) InfiniteScroll() *TableResolvable[M] {
	util.SetFieldValue(&rt.InfiniteScrollBool, true)
	return rt
}

func (rt *TableResolvable[M]) Filters(filters ...driver.IDriverFilter[M]) *TableResolvable[M] {
	for _, f := range filters {
		rt.FiltersMap.Set(f.GetKey(), f)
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

func (rt *TableResolvable[T]) GetBulkActions() []actions.IActionResolvable[*context.RecordActionContext[T]] {
	return rt.BulkActionsArr
}

func (rt *TableResolvable[T]) GetFilterList() []driver.IDriverFilter[T] {
	return rt.FiltersMap.Values()
}

func (rt *TableResolvable[T]) GetDriver() driver.IDriver[T] {
	return rt.ModelDriver
}

// Resolvers

func (rt *TableResolvable[M]) Resolve(ctx *context.ColumnContext) *TableConcrete[M] {
	return bootstrap.MustResolveConcreteWithContext[*TableResolvable[M], *TableConcrete[M], *context.ColumnContext](
		ctx, resolvers.TableResolver, rt,
	)
}
