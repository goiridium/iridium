package table

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	action2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/iridium/id"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/config"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/core/tools"
	routes2 "github.com/iridiumgo/iridium/network/routes"
)

// TableDefinition is a structure that contains the required options to render out a data table in Iridium.
// They require a dedicated Driver to source the data for the table prior to rendering.
type TableDefinition[M core.Model] struct {
	*action2.Actionable
	*id.FEIdable
	TitleStr             tools.Resolvable[*ctxDriver.Column, string]
	TitleIconObj         tools.Resolvable[*ctxDriver.Column, *icon.Icon]
	TitleDescriptionStr  tools.Resolvable[*ctxDriver.Column, string]
	ColumnsMap           *collections.OrderedMap[string, IColumnResolvable[M]]
	HeaderActionsArr     []actions.IActionResolvable[M]
	BulkActionsArr       []actions.IActionResolvable[M]
	ActionsArr           []actions.IActionResolvable[M]
	GroupedAction        *action.RowGroupedActionsResolvable[M]
	Sort                 []Sort
	FiltersMap           *collections.OrderedMap[string, filter.ITableFilter[M]]
	PaginationPerPageArr tools.Resolvable[*ctxDriver.Column, []uint]
	PaginateBool         bool
	PaginationStyleStr   tools.Resolvable[*ctxDriver.Column, config.PaginationStyle]
	InfiniteScrollBool   tools.Resolvable[*ctxDriver.Column, bool]
	ClickUrlStr          tools.Resolvable[*ctxDriver.TableRow[M], string]
	// RowClickActionResolvable is the action that fires when the user
	// clicks anywhere on a row (outside of the bulk-select checkbox or
	// the row-actions cell, which both stop propagation).  The action's
	// resolved button attributes (hx-post / hx-get / hx-confirm /
	// data-modal-url / etc.) are spread directly onto the <tr>, so
	// row-click actions can do anything a regular action can — open a
	// modal, fire a callback, navigate via HX-Redirect, you name it.
	//
	// When both ClickUrl and RowClickAction are set, the action wins;
	// ClickUrl is the legacy URL-only path and remains for backwards
	// compatibility but is superseded by this richer action-based
	// pattern.
	RowClickActionResolvable actions.IActionResolvable[M]
	ModelDriver              driver.IDriver[M]
	BulkActionPositionStr    tools.Resolvable[*ctxDriver.Column, config.BulkActionsPosition]
	ActiveFilterPositionStr  tools.Resolvable[*ctxDriver.Column, config.ActiveFilterPosition]
	PollMsInt                tools.Resolvable[*ctxDriver.Column, int]
	SearchDebounceMsInt      tools.Resolvable[*ctxDriver.Column, int]
	PersistBool              tools.Resolvable[*ctxDriver.Column, bool]
	hasClickAction           bool
}

func NewTable[M core.Model](driver driver.IDriver[M]) *TableDefinition[M] {
	return &TableDefinition[M]{
		FEIdable:                id.NewFEIdable(),
		PaginationPerPageArr:    tools.Resolvable[*ctxDriver.Column, []uint]{IsStatic: true, StaticValue: []uint{10, 25, 50}},
		Actionable:              action2.NewActionable(),
		ColumnsMap:              collections.NewOrderedMap[string, IColumnResolvable[M]](),
		HeaderActionsArr:        make([]actions.IActionResolvable[M], 0),
		BulkActionsArr:          make([]actions.IActionResolvable[M], 0),
		ActionsArr:              make([]actions.IActionResolvable[M], 0),
		FiltersMap:              collections.NewOrderedMap[string, filter.ITableFilter[M]](),
		Sort:                    make([]Sort, 0),
		BulkActionPositionStr:   tools.Resolvable[*ctxDriver.Column, config.BulkActionsPosition]{IsStatic: true, StaticValue: config.BulkActionsHeader},
		ActiveFilterPositionStr: tools.Resolvable[*ctxDriver.Column, config.ActiveFilterPosition]{IsStatic: true, StaticValue: config.ActiveFilterHeader},
		ModelDriver:             driver,
		SearchDebounceMsInt:     tools.Resolvable[*ctxDriver.Column, int]{IsStatic: true, StaticValue: 500},
		PaginationStyleStr:      tools.Resolvable[*ctxDriver.Column, config.PaginationStyle]{IsStatic: true, StaticValue: config.PaginationStyleFull},
	}
}

// ---------- Setters ----------

// Title sets the heading shown above the table.  Defaults to empty —
// when omitted, the table renders with no header bar.
func (rt *TableDefinition[T]) Title(title string) *TableDefinition[T] {
	tools.SetFieldValue(&rt.TitleStr, title)
	return rt
}

// TitleDescription sets the descriptive subtitle shown below the title.
// Empty values are skipped — there's no header sub-section unless this
// is set.
func (rt *TableDefinition[T]) TitleDescription(description string) *TableDefinition[T] {
	tools.SetFieldValue(&rt.TitleDescriptionStr, description)
	return rt
}

// TitleIcon sets a leading icon next to the title.  Pair with Title to
// give the table a visual identity in dashboards or split-pane views.
func (rt *TableDefinition[T]) TitleIcon(icon *icon.Icon) *TableDefinition[T] {
	tools.SetFieldValue(&rt.TitleIconObj, icon)
	return rt
}

// PerPage sets the page-size options shown in the table footer.  The
// first value in the slice is the default.  Use this to tune for the
// expected row size — heavy rows want smaller page sizes, narrow rows
// can fit more before scrolling becomes onerous.
func (rt *TableDefinition[M]) PerPage(perPage []uint) *TableDefinition[M] {
	tools.SetFieldValue(&rt.PaginationPerPageArr, perPage)
	return rt
}

// PerPageFn is the per-request variant of PerPage — useful when the
// available page sizes depend on user role / device class.
func (rt *TableDefinition[M]) PerPageFn(fn func(ctx *ctxDriver.TableRow[M]) []uint) *TableDefinition[M] {
	tools.SetFieldValue(&rt.PaginationPerPageArr, fn)
	return rt
}

// PaginationStyle picks between the supported pagination layouts in
// config.PaginationStyle (numbered, simple prev/next, etc.).
func (rt *TableDefinition[M]) PaginationStyle(style config.PaginationStyle) *TableDefinition[M] {
	tools.SetFieldValue(&rt.PaginationStyleStr, style)
	return rt
}

// PaginationStyleFn is the per-request variant of PaginationStyle.
func (rt *TableDefinition[M]) PaginationStyleFn(fn func(ctx *ctxDriver.TableRow[M]) config.PaginationStyle) *TableDefinition[M] {
	tools.SetFieldValue(&rt.PaginationStyleStr, fn)
	return rt
}

// Driver accepts an Iridium driver to define where to source the table's data from
func (rt *TableDefinition[T]) Driver(driver driver.IDriver[T]) *TableDefinition[T] {
	rt.ModelDriver = driver
	return rt
}

// HeaderActions registers actions rendered as buttons in the table's
// header bar.  These run at the table level, not per-row — typical
// uses are "Create new", "Export CSV", "Refresh".  Each action's
// callback fires on the table-level driver, not on a specific row.
//
// Will panic if no driver has been registered yet — call .Driver()
// first (or NewTable / Table().Driver chain) before adding actions.
func (rt *TableDefinition[T]) HeaderActions(actions ...actions.IActionResolvable[T]) *TableDefinition[T] {
	for _, a := range actions {
		if rt.ModelDriver == nil {
			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
		}
		a.ISetDriver(rt.ModelDriver)
		rt.Actionable.PrefixedSubActionable(routes2.DefaultHeaderActionsPrefix, a.GetActionable())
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
func (rt *TableDefinition[M]) BulkActions(actions ...actions.IActionResolvable[M]) *TableDefinition[M] {
	for _, a := range actions {
		if rt.ModelDriver == nil {
			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
		}
		a.ISetDriver(rt.ModelDriver)
		rt.Actionable.PrefixedSubActionable("/bulk-actions/", a.GetActionable())
	}
	rt.BulkActionsArr = actions
	return rt
}

// To implement...
// GroupedActions accepts a list of grouped actions. Unlike RowActions that are rendered in the row, these are placed inside a dropdown.
// func (rt *TableDefinition[M]) GroupedActions(a *action.RowGroupedActionsResolvable[M]) *TableDefinition[M] {
//	rt.GroupedAction = a
//	for _, subActions := range a.Menu.MenuActions {
//		if rt.ModelDriver == nil {
//			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
//		}
//		rt.Actionable.PrefixedSubActionable("/grouped-actions/", subActions.Actionable)
//	}
//	return rt
// }

// RowActions accepts a list of actions to render inline in your row. These actions accept callbacks to allow the user to run server side actions.
func (rt *TableDefinition[M]) RowActions(actions ...actions.IActionResolvable[M]) *TableDefinition[M] {
	for _, a := range actions {
		if rt.ModelDriver == nil {
			logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
		}
		a.ISetDriver(rt.ModelDriver)
		rt.Actionable.PrefixedSubActionable("/actions/", a.GetActionable())
	}
	rt.ActionsArr = actions
	return rt
}

// InfiniteScroll toggles infinite scrolling for the table. It removes the footer that contains traditional pagination options
func (rt *TableDefinition[M]) InfiniteScroll() *TableDefinition[M] {
	tools.SetFieldValue(&rt.InfiniteScrollBool, true)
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
//
// Deprecated: prefer RowClickAction for new tables — actions can do
// everything ClickUrl does (via HX-Redirect from the callback) plus
// open modals, run server-side side effects, gate on confirmation,
// etc.  ClickUrl is retained for backwards compatibility.
func (rt *TableDefinition[M]) ClickUrl(url string) *TableDefinition[M] {
	tools.SetFieldValue(&rt.ClickUrlStr, url)
	return rt
}

// ClickUrlFn is the per-row variant of ClickUrl.
//
// Deprecated: see ClickUrl.
func (rt *TableDefinition[M]) ClickUrlFn(fn func(ctx *ctxDriver.TableRow[M]) string) *TableDefinition[M] {
	tools.SetFieldValue(&rt.ClickUrlStr, fn)
	return rt
}

// RowClickAction wires an action that fires when the user clicks
// anywhere on a row.  This replaces the URL-only ClickUrl with the
// full action machinery — the action can:
//
//   - open a modal form (.ModalForm(...))
//   - fire a server-side callback that mutates state
//   - navigate via Hx-Redirect from inside the callback
//   - require confirmation before firing
//
// The action receives the row's model in its callback context
// (*ctxTable.TableRowAction[T]), so it knows which row was clicked.
// Construct via the generated alias RowAction("name").Callback(...)
// — same builder used for inline row actions, the only difference
// is where the action is registered on the table.
//
// Clicks on the bulk-select checkbox or the row-actions cell don't
// fire RowClickAction — both stop propagation so the user can still
// select / use inline actions without triggering the row-level click.
func (rt *TableDefinition[M]) RowClickAction(a actions.IActionResolvable[M]) *TableDefinition[M] {
	if rt.ModelDriver == nil {
		logger.Assert("CAN NOT SET ACTIONS WITHOUT DRIVER")
	}
	a.ISetDriver(rt.ModelDriver)
	rt.Actionable.PrefixedSubActionable("/row-click-action/", a.GetActionable())
	rt.RowClickActionResolvable = a
	return rt
}

// SearchDebounceMs specifies the debounce time in miliseconds for the table's search input
func (tr *TableDefinition[M]) SearchDebounceMs(ms int) *TableDefinition[M] {
	tools.SetFieldValue(&tr.SearchDebounceMsInt, ms)
	return tr
}

// SearchDebounceMsFn is a callback alias for SearchDebounceMs
func (tr *TableDefinition[M]) SearchDebounceMsFn(fn func(ctx *ctxDriver.Column) int) *TableDefinition[M] {
	tools.SetFieldValue(&tr.SearchDebounceMsInt, fn)
	return tr
}

// BulkActionPosition sets the position of bulk actions in the table
func (tr *TableDefinition[M]) BulkActionPosition(position config.BulkActionsPosition) *TableDefinition[M] {
	tools.SetFieldValue(&tr.BulkActionPositionStr, position)
	return tr
}

// BulkActionPositionFn is a callback alias for BulkActionPosition
func (tr *TableDefinition[M]) BulkActionPositionFn(fn func(ctx *ctxDriver.Column) config.BulkActionsPosition) *TableDefinition[M] {
	tools.SetFieldValue(&tr.BulkActionPositionStr, fn)
	return tr
}

// ActiveFilterPosition sets the position of the active filters on the table
func (tr *TableDefinition[M]) ActiveFilterPosition(position config.ActiveFilterPosition) *TableDefinition[M] {
	tools.SetFieldValue(&tr.ActiveFilterPositionStr, position)
	return tr
}

// ActiveFilterPositionFn is a callback alias for ActiveFilterPosition
func (tr *TableDefinition[M]) ActiveFilterPositionFn(fn func(ctx *ctxDriver.Column) config.ActiveFilterPosition) *TableDefinition[M] {
	tools.SetFieldValue(&tr.ActiveFilterPositionStr, fn)
	return tr
}

// Poll turns on polling for your table a the default rate of DefaultPollRateMs
func (tr *TableDefinition[T]) Poll() *TableDefinition[T] {
	tools.SetFieldValue(&tr.PollMsInt, DefaultPollRateMs)
	return tr
}

// PollFn is a callback alias used to toggle polling on and off
func (tr *TableDefinition[T]) PollFn(fn func(ctx *ctxDriver.Column) bool) *TableDefinition[T] {
	tools.SetFieldValue(&tr.PollMsInt, func(ctx *ctxDriver.Column) int {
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
	tools.SetFieldValue(&tr.PollMsInt, ms)
	return tr
}

// PollMsFn is a callback alias for PollMs
func (tr *TableDefinition[M]) PollMsFn(fn func(ctx *ctxDriver.Column) int) *TableDefinition[M] {
	tools.SetFieldValue(&tr.PollMsInt, fn)
	return tr
}

func (rt *TableDefinition[T]) GetBulkActions() []actions.IActionResolvable[T] {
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
	tools.SetFieldValue(&rt.PersistBool, true)
	return rt
}
