package table

import (
	"github.com/iridiumgo/iridium/core"
	action2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/iridium/id"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/config"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/core/util"
	routes2 "github.com/iridiumgo/iridium/network/routes"
	"github.com/iridiumgo/iridium/view/icon"
)

// TableDefinition is a structure that contains the required options to render out a data table in Iridium.
// They require a dedicated Driver to source the data for the table prior to rendering.
type TableDefinition[M core.Model] struct {
	*action2.Actionable
	*id.FEIdable
	TitleStr                util.Resolvable[*context.ColumnContext, string]
	TitleIconObj            util.Resolvable[*context.ColumnContext, *icon.Icon]
	TitleDescriptionStr     util.Resolvable[*context.ColumnContext, string]
	ColumnsMap              *collections.OrderedMap[string, IColumnResolvable[M]]
	HeaderActionsArr        []*action.HeaderActionResolvable[M]
	BulkActionsArr          []*action.BulkActionResolvable[M]
	ActionsArr              []*action.RowActionResolvable[M]
	GroupedAction           *action.RowGroupedActionsResolvable[M]
	Sort                    []Sort
	FiltersMap              *collections.OrderedMap[string, filter.ITableFilter[M]]
	PaginationPerPageArr    util.Resolvable[*context.ColumnContext, []uint]
	PaginateBool            bool
	PaginationStyleStr      util.Resolvable[*context.ColumnContext, config.PaginationStyle]
	InfiniteScrollBool      util.Resolvable[*context.ColumnContext, bool]
	ClickUrlStr             util.Resolvable[*context.TableRowContext[M], string]
	ModelDriver             driver.IDriver[M]
	BulkActionPositionStr   util.Resolvable[*context.ColumnContext, config.BulkActionsPosition]
	ActiveFilterPositionStr util.Resolvable[*context.ColumnContext, config.ActiveFilterPosition]
	PollMsInt               util.Resolvable[*context.ColumnContext, int]
	SearchDebounceMsInt     util.Resolvable[*context.ColumnContext, int]
	PersistBool             util.Resolvable[*context.ColumnContext, bool]
}

func NewTable[M core.Model](driver driver.IDriver[M]) *TableDefinition[M] {
	return &TableDefinition[M]{
		FEIdable:                id.NewFEIdable(),
		PaginationPerPageArr:    util.Resolvable[*context.ColumnContext, []uint]{IsStatic: true, StaticValue: []uint{10, 25, 50}},
		Actionable:              action2.NewActionable(),
		ColumnsMap:              collections.NewOrderedMap[string, IColumnResolvable[M]](),
		HeaderActionsArr:        make([]*action.HeaderActionResolvable[M], 0),
		BulkActionsArr:          make([]*action.BulkActionResolvable[M], 0),
		ActionsArr:              make([]*action.RowActionResolvable[M], 0),
		FiltersMap:              collections.NewOrderedMap[string, filter.ITableFilter[M]](),
		Sort:                    make([]Sort, 0),
		BulkActionPositionStr:   util.Resolvable[*context.ColumnContext, config.BulkActionsPosition]{IsStatic: true, StaticValue: config.BulkActionsHeader},
		ActiveFilterPositionStr: util.Resolvable[*context.ColumnContext, config.ActiveFilterPosition]{IsStatic: true, StaticValue: config.ActiveFilterHeader},
		ModelDriver:             driver,
		SearchDebounceMsInt:     util.Resolvable[*context.ColumnContext, int]{IsStatic: true, StaticValue: 500},
		PaginationStyleStr:      util.Resolvable[*context.ColumnContext, config.PaginationStyle]{IsStatic: true, StaticValue: config.PaginationStyleFull},
	}
}

// Setters

func (rt *TableDefinition[T]) Title(title string) *TableDefinition[T] {
	util.SetFieldValue(&rt.TitleStr, title)
	return rt
}

func (rt *TableDefinition[T]) TitleDescription(description string) *TableDefinition[T] {
	util.SetFieldValue(&rt.TitleDescriptionStr, description)
	return rt
}

func (rt *TableDefinition[T]) TitleIcon(icon *icon.Icon) *TableDefinition[T] {
	util.SetFieldValue(&rt.TitleIconObj, icon)
	return rt
}

func (rt *TableDefinition[M]) PerPage(perPage []uint) *TableDefinition[M] {
	util.SetFieldValue(&rt.PaginationPerPageArr, perPage)
	return rt
}

func (rt *TableDefinition[M]) PerPageFn(fn func(ctx *context.TableRowContext[M]) []uint) *TableDefinition[M] {
	util.SetFieldValue(&rt.PaginationPerPageArr, fn)
	return rt
}

func (rt *TableDefinition[M]) PaginationStyle(style config.PaginationStyle) *TableDefinition[M] {
	util.SetFieldValue(&rt.PaginationStyleStr, style)
	return rt
}

func (rt *TableDefinition[M]) PaginationStyleFn(fn func(ctx *context.TableRowContext[M]) config.PaginationStyle) *TableDefinition[M] {
	util.SetFieldValue(&rt.PaginationStyleStr, fn)
	return rt
}

// Driver accepts an Iridium driver to define where to source the table's data from
func (rt *TableDefinition[T]) Driver(driver driver.IDriver[T]) *TableDefinition[T] {
	rt.ModelDriver = driver
	return rt
}

func (rt *TableDefinition[T]) HeaderActions(actions ...*action.HeaderActionResolvable[T]) *TableDefinition[T] {
	for _, a := range actions {
		if rt.ModelDriver == nil {
			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
		}
		a.SetDriver(rt.ModelDriver)
		rt.Actionable.PrefixedSubActionable(routes2.DefaultHeaderActionsPrefix, a.Actionable)
	}
	rt.HeaderActionsArr = actions
	return rt
}

// Columns accepts a list of column types. The name of each column should exactly match the name of the field apart
// of the underlying struct for the table.
func (rt *TableDefinition[M]) Columns(columns ...IColumnResolvable[M]) *TableDefinition[M] {
	for _, c := range columns {
		rt.ColumnsMap.Set(c.GetKey(), c)
	}
	return rt
}

// BulkActions accepts a list of bulk actions (actions that operate over 1 or more) rows as a group.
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

// To implement...
// GroupedActions accepts a list of grouped actions. Unlike RowActions that are rendered in the row, these are placed inside a dropdown.
//func (rt *TableDefinition[M]) GroupedActions(a *action.RowGroupedActionsResolvable[M]) *TableDefinition[M] {
//	rt.GroupedAction = a
//	for _, subActions := range a.Menu.MenuActions {
//		if rt.ModelDriver == nil {
//			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
//		}
//		rt.Actionable.PrefixedSubActionable("/grouped-actions/", subActions.Actionable)
//	}
//	return rt
//}

// RowActions accepts a list of actions to render inline in your row. These actions accept callbacks to allow the user to run server side actions.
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

// InfiniteScroll toggles infinite scrolling for the table. It removes the footer that contains traditional pagination options
func (rt *TableDefinition[M]) InfiniteScroll() *TableDefinition[M] {
	util.SetFieldValue(&rt.InfiniteScrollBool, true)
	return rt
}

// Filters accepts a list of user defined table filters. Filters are displayed in the order they are provided in.
func (rt *TableDefinition[M]) Filters(filters ...filter.ITableFilter[M]) *TableDefinition[M] {
	for _, f := range filters {
		rt.FiltersMap.Set(f.GetKey(), f)
	}
	return rt
}

// ClickUrl specifies a URL to navigate to when a row is clicked.
func (rt *TableDefinition[M]) ClickUrl(url string) *TableDefinition[M] {
	util.SetFieldValue(&rt.ClickUrlStr, url)
	return rt
}

// ClickUrlFn is a callback alias for ClickUrl
func (rt *TableDefinition[M]) ClickUrlFn(fn func(ctx *context.TableRowContext[M]) string) *TableDefinition[M] {
	util.SetFieldValue(&rt.ClickUrlStr, fn)
	return rt
}

func (rt *TableDefinition[M]) ClickAction(action *action.RowActionResolvable[M]) *TableDefinition[M] {
	rt.Actionable.PrefixedSubActionable("/click-actions/", action.Actionable)
	rt.ActionsArr = append(rt.ActionsArr, action)
	return rt
}

// SearchDebounceMs specifies the debounce time in miliseconds for the table's search input
func (tr *TableDefinition[M]) SearchDebounceMs(ms int) *TableDefinition[M] {
	util.SetFieldValue(&tr.SearchDebounceMsInt, ms)
	return tr
}

// SearchDebounceMsFn is a callback alias for SearchDebounceMs
func (tr *TableDefinition[M]) SearchDebounceMsFn(fn func(ctx *context.ColumnContext) int) *TableDefinition[M] {
	util.SetFieldValue(&tr.SearchDebounceMsInt, fn)
	return tr
}

// BulkActionPosition sets the position of bulk actions in the table
func (tr *TableDefinition[M]) BulkActionPosition(position config.BulkActionsPosition) *TableDefinition[M] {
	util.SetFieldValue(&tr.BulkActionPositionStr, position)
	return tr
}

// BulkActionPositionFn is a callback alias for BulkActionPosition
func (tr *TableDefinition[M]) BulkActionPositionFn(fn func(ctx *context.ColumnContext) config.BulkActionsPosition) *TableDefinition[M] {
	util.SetFieldValue(&tr.BulkActionPositionStr, fn)
	return tr
}

// ActiveFilterPosition sets the position of the active filters on the table
func (tr *TableDefinition[M]) ActiveFilterPosition(position config.ActiveFilterPosition) *TableDefinition[M] {
	util.SetFieldValue(&tr.ActiveFilterPositionStr, position)
	return tr
}

// ActiveFilterPositionFn is a callback alias for ActiveFilterPosition
func (tr *TableDefinition[M]) ActiveFilterPositionFn(fn func(ctx *context.ColumnContext) config.ActiveFilterPosition) *TableDefinition[M] {
	util.SetFieldValue(&tr.ActiveFilterPositionStr, fn)
	return tr
}

// Poll turns on polling for your table a the default rate of DefaultPollRateMs
func (tr *TableDefinition[T]) Poll() *TableDefinition[T] {
	util.SetFieldValue(&tr.PollMsInt, DefaultPollRateMs)
	return tr
}

// PollFn is a callback alias used to toggle polling on and off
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

// PollMs sets the poll rate in miliseconds for the table.
func (tr *TableDefinition[M]) PollMs(ms int) *TableDefinition[M] {
	util.SetFieldValue(&tr.PollMsInt, ms)
	return tr
}

// PollMsFn is a callback alias for PollMs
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

func (rt *TableDefinition[T]) FEId(id string) *TableDefinition[T] {
	rt.FEIdable.FeId = id
	return rt
}

// Persist enables alpine.js's persist plugin on your table, which saves state like
// filters, searches, page numbers, etc.
func (rt *TableDefinition[T]) Persist() *TableDefinition[T] {
	util.SetFieldValue(&rt.PersistBool, true)
	return rt
}
