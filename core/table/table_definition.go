package table

import (
	"github.com/iridiumgo/iridium/core"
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

type TableDefinition[M core.Model] struct {
	*action2.Actionable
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
	SearchDebounceMsInt     util.Resolvable[*context.ColumnContext, int]
}

func NewTable[M core.Model](driver driver.IDriver[M]) *TableDefinition[M] {
	return &TableDefinition[M]{
		Actionable:              action2.NewActionable(),
		ColumnsMap:              collections.NewOrderedMap[string, IColumnResolvable[M]](),
		BulkActionsArr:          make([]*action.BulkActionResolvable[M], 0),
		ActionsArr:              make([]*action.RowActionResolvable[M], 0),
		FiltersMap:              collections.NewOrderedMap[string, filter.ITableFilter[M]](),
		Sort:                    make([]Sort, 0),
		BulkActionPositionStr:   util.Resolvable[*context.ColumnContext, config.BulkActionsPosition]{IsStatic: true, StaticValue: config.BulkActionsHeader},
		ActiveFilterPositionStr: util.Resolvable[*context.ColumnContext, config.ActiveFilterPosition]{IsStatic: true, StaticValue: config.ActiveFilterHeader},
		ModelDriver:             driver,
		SearchDebounceMsInt:     util.Resolvable[*context.ColumnContext, int]{IsStatic: true, StaticValue: 500},
	}
}

// Setters

func (rt *TableDefinition[T]) Driver(driver driver.IDriver[T]) *TableDefinition[T] {
	rt.ModelDriver = driver
	return rt
}

func (rt *TableDefinition[M]) Columns(columns ...IColumnResolvable[M]) *TableDefinition[M] {
	for _, c := range columns {
		rt.ColumnsMap.Set(c.GetKey(), c)
	}
	return rt
}

func (rt *TableDefinition[M]) BulkActions(actions ...*action.BulkActionResolvable[M]) *TableDefinition[M] {
	for _, a := range actions {
		if rt.ModelDriver == nil {
			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
		}
		a.SetDriver(rt.ModelDriver)
		rt.Actionable.PrefixedSubActionable("/bulk-actions/", a.Actionable)
	}
	rt.BulkActionsArr = actions
	return rt
}

func (rt *TableDefinition[M]) GroupedActions(a *action.RowGroupedActionsResolvable[M]) *TableDefinition[M] {
	rt.GroupedAction = a
	for _, subActions := range a.Menu.MenuActions {
		if rt.ModelDriver == nil {
			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
		}
		rt.Actionable.PrefixedSubActionable("/grouped-actions/", subActions.Actionable)
	}
	return rt
}

func (rt *TableDefinition[M]) RowActions(actions ...*action.RowActionResolvable[M]) *TableDefinition[M] {
	for _, a := range actions {
		if rt.ModelDriver == nil {
			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
		}
		a.SetDriver(rt.ModelDriver)
		rt.Actionable.PrefixedSubActionable("/actions/", a.Actionable)
	}
	rt.ActionsArr = actions
	return rt
}

func (rt *TableDefinition[M]) InfiniteScroll() *TableDefinition[M] {
	util.SetFieldValue(&rt.InfiniteScrollBool, true)
	return rt
}

func (rt *TableDefinition[M]) Filters(filters ...filter.ITableFilter[M]) *TableDefinition[M] {
	for _, f := range filters {
		rt.FiltersMap.Set(f.GetKey(), f)
	}
	return rt
}

func (rt *TableDefinition[M]) ClickUrl(url string) *TableDefinition[M] {
	util.SetFieldValue(&rt.ClickUrlStr, url)
	return rt
}

func (rt *TableDefinition[M]) ClickUrlFn(fn func(ctx *context.TableRowContext[M]) string) *TableDefinition[M] {
	util.SetFieldValue(&rt.ClickUrlStr, fn)
	return rt
}

func (tr *TableDefinition[M]) SearchDebounceMs(ms int) *TableDefinition[M] {
	util.SetFieldValue(&tr.SearchDebounceMsInt, ms)
	return tr
}

func (tr *TableDefinition[M]) SearchDebounceMsFn(fn func(ctx *context.ColumnContext) int) *TableDefinition[M] {
	util.SetFieldValue(&tr.SearchDebounceMsInt, fn)
	return tr
}

func (tr *TableDefinition[M]) BulkActionPosition(position config.BulkActionsPosition) *TableDefinition[M] {
	util.SetFieldValue(&tr.BulkActionPositionStr, position)
	return tr
}

func (tr *TableDefinition[M]) BulkActionPositionFn(fn func(ctx *context.ColumnContext) config.BulkActionsPosition) *TableDefinition[M] {
	util.SetFieldValue(&tr.BulkActionPositionStr, fn)
	return tr
}

func (tr *TableDefinition[M]) ActiveFilterPosition(position config.ActiveFilterPosition) *TableDefinition[M] {
	util.SetFieldValue(&tr.ActiveFilterPositionStr, position)
	return tr
}

func (tr *TableDefinition[M]) ActiveFilterPositionFn(fn func(ctx *context.ColumnContext) config.ActiveFilterPosition) *TableDefinition[M] {
	util.SetFieldValue(&tr.ActiveFilterPositionStr, fn)
	return tr
}

func (tr *TableDefinition[T]) Poll() *TableDefinition[T] {
	util.SetFieldValue(&tr.PollMsInt, DefaultPollRateMs)
	return tr
}

func (tr *TableDefinition[T]) PollFn(fn func(ctx *context.ColumnContext) bool) *TableDefinition[T] {
	util.SetFieldValue(&tr.PollMsInt, func(ctx *context.ColumnContext) int {
		val := fn(ctx)
		if val {
			return DefaultPollRateMs
		}
		return 0
	})
	return tr
}

func (tr *TableDefinition[M]) PollMs(ms int) *TableDefinition[M] {
	util.SetFieldValue(&tr.PollMsInt, ms)
	return tr
}

func (tr *TableDefinition[M]) PollMsFn(fn func(ctx *context.ColumnContext) int) *TableDefinition[M] {
	util.SetFieldValue(&tr.PollMsInt, fn)
	return tr
}

func (rt *TableDefinition[T]) GetBulkActions() []*action.BulkActionResolvable[T] {
	return rt.BulkActionsArr
}

func (rt *TableDefinition[T]) GetFilterList() []filter.ITableFilter[T] {
	return rt.FiltersMap.Values()
}

func (rt *TableDefinition[T]) GetDriver() driver.IDriver[T] {
	return rt.ModelDriver
}
