package table

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	action2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/config"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/core/util"
)

const DefaultPollRateMs = 4000

type TableResolvable[M any] struct {
	*action2.Actionable
	Slug                    string
	ColumnsMap              *collections.OrderedMap[string, IColumnResolvable[M]]
	BulkActionsArr          []*action.BulkActionResolvable[M]
	ActionsArr              []*action.RowActionResolvable[M]
	GroupedAction           *action.RowGroupedActionsResolvable[M]
	Sort                    []Sort
	FiltersMap              *collections.OrderedMap[string, filter.ITableFilter[M]]
	PaginationOptions       PaginationOptions
	PaginateBool            bool
	InfiniteScrollBool      util.Resolvable[*context.ColumnContext, bool]
	ClickUrlStr             util.Resolvable[*context.TableRowContext[M], string]
	ModelDriver             driver.IDriver[M]
	BulkActionPositionStr   util.Resolvable[*context.ColumnContext, config.BulkActionsPosition]
	ActiveFilterPositionStr util.Resolvable[*context.ColumnContext, config.ActiveFilterPosition]
	PollMsInt               util.Resolvable[*context.ColumnContext, int]
}

func NewTable[M any](slug string) *TableResolvable[M] {
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}
	return &TableResolvable[M]{
		Actionable:              action2.NewActionable(),
		Slug:                    slug,
		ColumnsMap:              collections.NewOrderedMap[string, IColumnResolvable[M]](),
		BulkActionsArr:          make([]*action.BulkActionResolvable[M], 0),
		ActionsArr:              make([]*action.RowActionResolvable[M], 0),
		FiltersMap:              collections.NewOrderedMap[string, filter.ITableFilter[M]](),
		Sort:                    make([]Sort, 0),
		BulkActionPositionStr:   util.Resolvable[*context.ColumnContext, config.BulkActionsPosition]{IsStatic: true, StaticValue: config.BulkActionsHeader},
		ActiveFilterPositionStr: util.Resolvable[*context.ColumnContext, config.ActiveFilterPosition]{IsStatic: true, StaticValue: config.ActiveFilterHeader},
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

func (rt *TableResolvable[M]) BulkActions(actions ...*action.BulkActionResolvable[M]) *TableResolvable[M] {
	for _, a := range actions {
		if rt.ModelDriver == nil {
			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
		}
		a.SetDriver(rt.ModelDriver)
		rt.Actionable.PrefixedSubActionable(rt.Slug+"/bulk-actions/", a.Actionable)
	}
	rt.BulkActionsArr = actions
	return rt
}

func (rt *TableResolvable[M]) GroupedActions(a *action.RowGroupedActionsResolvable[M]) *TableResolvable[M] {
	rt.GroupedAction = a
	for _, subActions := range a.Menu.MenuActions {
		if rt.ModelDriver == nil {
			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
		}
		rt.Actionable.PrefixedSubActionable(rt.Slug+"/grouped-actions/", subActions.Actionable)
	}
	return rt
}

func (rt *TableResolvable[M]) RowActions(actions ...*action.RowActionResolvable[M]) *TableResolvable[M] {
	for _, a := range actions {
		if rt.ModelDriver == nil {
			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
		}
		a.SetDriver(rt.ModelDriver)
		rt.Actionable.PrefixedSubActionable(rt.Slug+"/actions/", a.Actionable)
	}
	rt.ActionsArr = actions
	return rt
}

func (rt *TableResolvable[M]) InfiniteScroll() *TableResolvable[M] {
	util.SetFieldValue(&rt.InfiniteScrollBool, true)
	return rt
}

func (rt *TableResolvable[M]) Filters(filters ...filter.ITableFilter[M]) *TableResolvable[M] {
	for _, f := range filters {
		rt.FiltersMap.Set(f.GetKey(), f)
	}
	return rt
}

func (rt *TableResolvable[M]) ClickUrl(url string) *TableResolvable[M] {
	util.SetFieldValue(&rt.ClickUrlStr, url)
	return rt
}

func (rt *TableResolvable[M]) ClickUrlFn(fn func(ctx *context.TableRowContext[M]) string) *TableResolvable[M] {
	util.SetFieldValue(&rt.ClickUrlStr, fn)
	return rt
}

func (tr *TableResolvable[M]) BulkActionPosition(position config.BulkActionsPosition) *TableResolvable[M] {
	util.SetFieldValue(&tr.BulkActionPositionStr, position)
	return tr
}

func (tr *TableResolvable[M]) BulkActionPositionFn(fn func(ctx *context.ColumnContext) config.BulkActionsPosition) *TableResolvable[M] {
	util.SetFieldValue(&tr.BulkActionPositionStr, fn)
	return tr
}

func (tr *TableResolvable[M]) ActiveFilterPosition(position config.ActiveFilterPosition) *TableResolvable[M] {
	util.SetFieldValue(&tr.ActiveFilterPositionStr, position)
	return tr
}

func (tr *TableResolvable[M]) ActiveFilterPositionFn(fn func(ctx *context.ColumnContext) config.ActiveFilterPosition) *TableResolvable[M] {
	util.SetFieldValue(&tr.ActiveFilterPositionStr, fn)
	return tr
}

func (tr *TableResolvable[T]) Poll() *TableResolvable[T] {
	util.SetFieldValue(&tr.PollMsInt, DefaultPollRateMs)
	return tr
}

func (tr *TableResolvable[T]) PollFn(fn func(ctx *context.ColumnContext) bool) *TableResolvable[T] {
	util.SetFieldValue(&tr.PollMsInt, func(ctx *context.ColumnContext) int {
		val := fn(ctx)
		if val {
			return DefaultPollRateMs
		}
		return 0
	})
	return tr
}

func (tr *TableResolvable[M]) PollMs(ms int) *TableResolvable[M] {
	util.SetFieldValue(&tr.PollMsInt, ms)
	return tr
}

func (tr *TableResolvable[M]) PollMsFn(fn func(ctx *context.ColumnContext) int) *TableResolvable[M] {
	util.SetFieldValue(&tr.PollMsInt, fn)
	return tr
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

func (rt *TableResolvable[T]) GetBulkActions() []*action.BulkActionResolvable[T] {
	return rt.BulkActionsArr
}

func (rt *TableResolvable[T]) GetFilterList() []filter.ITableFilter[T] {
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

func (rt *TableResolvable[M]) ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) templ.Component {
	tableInstace := bootstrap.MustResolveConcreteWithRequest[*TableResolvable[M], *TableInstance[M], *context.ColumnContext](
		httpWriter, httpRequest, resolvers.TableResolverList, rt,
	)
	return tableInstace.Component()
}
