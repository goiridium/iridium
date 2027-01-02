package table

import (
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	action2 "github.com/goiridium/iridium/core/action/traits"
	blocksconfig "github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/iridium/id"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/net"
	coreRoutes "github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/table/config"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/request"
	routes2 "github.com/goiridium/iridium/network/routes"
)

// TableDefinition is a structure that contains the required options to render out a data table in Iridium.
// They require a dedicated Driver to source the data for the table prior to rendering.
type TableDefinition[T core.Model] struct {
	*action2.Actionable
	*id.FEIDable
	TitleStr                       tools.Resolvable[*ctxdriver.Table, string]
	TitleIconObj                   tools.Resolvable[*ctxdriver.Table, *icon.Icon]
	TitleDescriptionStr            tools.Resolvable[*ctxdriver.Table, string]
	ColumnsMap                     *collections.OrderedMap[string, IColumnResolvable[T]]
	HeaderActionsArr               []actions.IActionResolvable[T]
	BulkActionsArr                 []actions.IActionResolvable[T]
	ActionsArr                     []actions.IActionResolvable[T]
	GroupedAction                  *tableactions.RowGroupedActionsResolvable[T]
	Sort                           []Sort
	FiltersMap                     *collections.OrderedMap[string, filters.ITableFilterResolvable[T]]
	PaginationPerPageArr           tools.Resolvable[*ctxdriver.Table, []uint]
	PaginationStyleStr             tools.Resolvable[*ctxdriver.Table, config.PaginationStyle]
	InfiniteScrollBool             tools.Resolvable[*ctxdriver.Table, bool]
	InfiniteScrollingBottomBarBool tools.Resolvable[*ctxdriver.Table, bool]
	ClickURLStr                    tools.Resolvable[*ctxdriver.TableRow[T], string]
	ClickRecordPageTarget          coreRoutes.RecordURLTarget
	ClickToSelectBool              tools.Resolvable[*ctxdriver.Table, bool]
	// RowClickActionResolvable is the action that fires when the user
	// clicks anywhere on a row (outside of the bulk-select checkbox or
	// the row-actions cell, which both stop propagation).
	RowClickActionResolvable actions.IActionResolvable[T]
	// DoubleClickActionResolvable is the optional action that fires when a row
	// is double-clicked, independently of its single-click behaviour.
	DoubleClickActionResolvable actions.IActionResolvable[T]
	// rowClickAction is the internal, table-owned action backing the Click* /
	// ClickModal* convenience methods. It's the same machinery as RowClickAction,
	// but the caller never has to construct an action themselves.
	rowClickAction           *actions.ActionResolvable[*ctxtable.TableRowAction[T], *ctxtable.TableRowAction[T], T]
	doubleClickAction        *actions.ActionResolvable[*ctxtable.TableRowAction[T], *ctxtable.TableRowAction[T], T]
	ModelDriver              driver.Resolvable[*ctxdriver.TableResolve, T]
	BulkActionPositionStr    tools.Resolvable[*ctxdriver.Table, config.BulkActionsPosition]
	ActiveFilterPositionStr  tools.Resolvable[*ctxdriver.Table, config.ActiveFilterPosition]
	GroupedActionPositionStr tools.Resolvable[*ctxdriver.Table, config.GroupedActionsPosition]
	DensityStr               tools.Resolvable[*ctxdriver.Table, config.TableDensity]
	// ShowSortLabelsBool surfaces the active column sort(s) as chips in the
	// active-filters bar, so operators can plainly see a table is sorted. It is
	// enabled by default and can be disabled with ActiveSortingLabels(false).
	ShowSortLabelsBool tools.Resolvable[*ctxdriver.Table, bool]
	// MultiSortBool controls whether more than one column can be sorted at once.
	MultiSortBool tools.Resolvable[*ctxdriver.Table, bool]
	LiveBool      tools.Resolvable[*ctxdriver.Table, bool]
	// LivePulseBool controls whether a live table's indicator flashes after
	// each refresh. It is on by default.
	LivePulseBool             tools.Resolvable[*ctxdriver.Table, bool]
	PollMsInt                 tools.Resolvable[*ctxdriver.Table, int]
	SearchDebounceMsInt       tools.Resolvable[*ctxdriver.Table, int]
	PersistBool               tools.Resolvable[*ctxdriver.Table, bool]
	LoadTableStateFn          func(ctx *ctxdriver.Table, feID string) (*request.TableRequest, error)
	SaveTableStateFn          func(ctx *ctxdriver.Table, feID string, state request.TableRequest) error
	OnTableRequestFn          func(ctx *ctxdriver.Table, state request.TableRequest) request.TableRequest
	RightClickContextMenuBool tools.Resolvable[*ctxdriver.Table, bool]
	DragSelectRowsBool        tools.Resolvable[*ctxdriver.Table, bool]
	EmptyMessageStr           tools.Resolvable[*ctxdriver.Table, string]
	ReorderableBool           tools.Resolvable[*ctxdriver.Table, bool]
	AttributesMap             tools.Resolvable[*ctxdriver.Table, templ.Attributes]
	InfiniteRowAttributesMap  tools.Resolvable[*ctxdriver.Table, templ.Attributes]
	// RowAttributesObj produces extra attributes for each row's <tr>, resolved
	// per row with the row's model in context. A "class" key fully overrides the
	// default row class (include "ir-table-row" yourself to keep it); everything
	// else (style, data-*, ...) is merged over the row-click attributes. Use it
	// to style a whole row from its model (e.g. highlight a row).
	RowAttributesObj tools.Resolvable[*ctxtable.TableRowAction[T], templ.Attributes]
	// RowBackgroundColorObj is a CSS colour string for the row's background,
	// resolved per row. The framework automatically applies a contrasting text
	// colour (black or white) for readability. Use instead of manually adding
	// background-color via RowAttributes when you want automatic contrast.
	RowBackgroundColorObj tools.Resolvable[*ctxtable.TableRowAction[T], string]
	ViewHooksMap          map[TableViewHook][]tableViewHookResolvable
	hasClickAction        bool
	setClick              bool
	setDoubleClick        bool
}

// ClickToSelect makes a selectable row toggle its selection on a single click.
// It cannot be combined with Click, ClickURL, ClickRecordPage, or a click-modal
// configuration. Use DoubleClick to add an independent double-click operation.
func (rt *TableDefinition[T]) ClickToSelect(on ...bool) *TableDefinition[T] {
	enable := len(on) == 0 || on[0]
	if enable && (rt.setClick || rt.hasClickAction) {
		panic("ClickToSelect can not be combined with Click, ClickURL, or ClickModal functions. Choose one single-click behaviour.")
	}
	tools.SetFieldValue(&rt.ClickToSelectBool, enable)
	if enable {
		rt.setClick = true
	}
	return rt
}

// ClickToSelectFn resolves the click-to-select behaviour per request.
func (rt *TableDefinition[T]) ClickToSelectFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	if rt.setClick || rt.hasClickAction {
		panic("ClickToSelectFn can not be combined with Click, ClickURL, or ClickModal functions. Choose one single-click behaviour.")
	}
	tools.SetFieldValue(&rt.ClickToSelectBool, fn)
	rt.setClick = true
	return rt
}

// New starts a table definition that reads its rows from d. A definition
// belongs to one page or widget: its actions keep the route they were
// registered at last, so two pages sharing one would both post to the last
// page's routes (this is logged). Build a new definition for each page, from
// a function that returns it.
func New[T core.Model](d driver.IDriver[T]) *TableDefinition[T] {
	RegisterTableResolvers[T]()
	drFn := driver.Static[*ctxdriver.TableResolve, T](d)
	return &TableDefinition[T]{
		FEIDable:                 id.NewFEIDable(),
		PaginationPerPageArr:     tools.Resolvable[*ctxdriver.Table, []uint]{IsStatic: true, StaticValue: []uint{10, 25, 50}},
		Actionable:               action2.NewActionable(),
		ColumnsMap:               collections.NewOrderedMap[string, IColumnResolvable[T]](),
		HeaderActionsArr:         make([]actions.IActionResolvable[T], 0),
		BulkActionsArr:           make([]actions.IActionResolvable[T], 0),
		ActionsArr:               make([]actions.IActionResolvable[T], 0),
		FiltersMap:               collections.NewOrderedMap[string, filters.ITableFilterResolvable[T]](),
		Sort:                     make([]Sort, 0),
		ShowSortLabelsBool:       tools.Resolvable[*ctxdriver.Table, bool]{IsStatic: true, StaticValue: true},
		MultiSortBool:            tools.Resolvable[*ctxdriver.Table, bool]{IsStatic: true, StaticValue: true},
		LivePulseBool:            tools.Resolvable[*ctxdriver.Table, bool]{IsStatic: true, StaticValue: true},
		BulkActionPositionStr:    tools.Resolvable[*ctxdriver.Table, config.BulkActionsPosition]{IsStatic: true, StaticValue: config.BulkActionsHeader},
		ActiveFilterPositionStr:  tools.Resolvable[*ctxdriver.Table, config.ActiveFilterPosition]{IsStatic: true, StaticValue: config.ActiveFilterHeader},
		GroupedActionPositionStr: tools.Resolvable[*ctxdriver.Table, config.GroupedActionsPosition]{IsStatic: true, StaticValue: config.GroupedActionsRight},
		DensityStr:               tools.Resolvable[*ctxdriver.Table, config.TableDensity]{IsStatic: true, StaticValue: config.TableDensityDefault},
		ModelDriver:              drFn,
		PaginationStyleStr:       tools.Resolvable[*ctxdriver.Table, config.PaginationStyle]{IsStatic: true, StaticValue: config.PaginationStyleFull},
		EmptyMessageStr: tools.Resolvable[*ctxdriver.Table, string]{
			Resolver: func(ctx *ctxdriver.Table) (string, error) { return i18n.T(ctx, "ui.table.empty"), nil },
		},
		ViewHooksMap: make(map[TableViewHook][]tableViewHookResolvable),
	}
}

// GroupedActionPosition controls whether grouped row actions render on the
// right side of the row or beside the row selection checkbox.
func (rt *TableDefinition[T]) GroupedActionPosition(position config.GroupedActionsPosition) *TableDefinition[T] {
	tools.SetFieldValue(&rt.GroupedActionPositionStr, position)
	return rt
}

// GroupedActionPositionFn is a callback alias for GroupedActionPosition.
func (rt *TableDefinition[T]) GroupedActionPositionFn(fn func(ctx *ctxdriver.Table) (config.GroupedActionsPosition, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.GroupedActionPositionStr, fn)
	return rt
}

// RightClickContextMenu lets rows open their GroupedActions menu from the
// browser context-menu gesture.
func (rt *TableDefinition[T]) RightClickContextMenu(on ...bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.RightClickContextMenuBool, len(on) == 0 || on[0])
	return rt
}

// RightClickContextMenuFn is a callback alias for RightClickContextMenu.
func (rt *TableDefinition[T]) RightClickContextMenuFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.RightClickContextMenuBool, fn)
	return rt
}

// DragSelectRows lets selectable rows be clicked and dragged without holding
// shift. This is opt-in because it takes over normal row click behaviour.
func (rt *TableDefinition[T]) DragSelectRows(on ...bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.DragSelectRowsBool, len(on) == 0 || on[0])
	return rt
}

// DragSelectRowsFn is a callback alias for DragSelectRows.
func (rt *TableDefinition[T]) DragSelectRowsFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.DragSelectRowsBool, fn)
	return rt
}

func (rt *TableDefinition[T]) GroupedActionLeft() *TableDefinition[T] {
	tools.SetFieldValue(&rt.GroupedActionPositionStr, config.GroupedActionsLeft)
	return rt
}

// Density controls the vertical spacing used by the table chrome and rows.
func (rt *TableDefinition[T]) Density(density config.TableDensity) *TableDefinition[T] {
	tools.SetFieldValue(&rt.DensityStr, density)
	return rt
}

// DensityFn is a callback alias for Density, resolving the table density per request.
func (rt *TableDefinition[T]) DensityFn(fn func(ctx *ctxdriver.Table) (config.TableDensity, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.DensityStr, fn)
	return rt
}

// Compact uses tighter padding for tables where scanning more rows matters.
func (rt *TableDefinition[T]) Compact() *TableDefinition[T] {
	return rt.Density(config.TableDensityCompact)
}

// Mini uses compact table chrome with the tightest row padding.
func (rt *TableDefinition[T]) Mini() *TableDefinition[T] {
	return rt.Density(config.TableDensityMini)
}

// EmptyMessage sets the message shown centered in the table body when there are
// no rows to display (empty dataset or a search/filter that matched nothing).
// Defaults to the translated empty-state message.
func (rt *TableDefinition[T]) EmptyMessage(message string) *TableDefinition[T] {
	tools.SetFieldValue(&rt.EmptyMessageStr, message)
	return rt
}

// EmptyMessageFn is a callback alias for EmptyMessage, resolving the empty-state
// message per request.
func (rt *TableDefinition[T]) EmptyMessageFn(fn func(ctx *ctxdriver.Table) (string, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.EmptyMessageStr, fn)
	return rt
}

// Reorderable lets users drag column headers left/right to reorder them;
// Reorderable(false) turns it off again. A table is not reorderable until it
// is set. Reordering is resolved server-side via the col_order parameter; when
// disabled, no drag handles are rendered.
func (rt *TableDefinition[T]) Reorderable(on ...bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.ReorderableBool, len(on) == 0 || on[0])
	return rt
}

// ReorderableFn is a callback alias for Reorderable, resolving whether column
// reordering is allowed per request.
func (rt *TableDefinition[T]) ReorderableFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.ReorderableBool, fn)
	return rt
}

// ActiveSortingLabels surfaces the table's active column sort(s) as chips in the
// active-filters bar — alongside filters and search — so an operator can plainly
// see the table is sorted (and clear a sort from the chip). Enabled by default.
// Pass false to disable explicitly.
func (rt *TableDefinition[T]) ActiveSortingLabels(on ...bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.ShowSortLabelsBool, len(on) == 0 || on[0])
	return rt
}

// ActiveSortingLabelsFn is a callback alias for ActiveSortingLabels, resolving
// whether sort chips are shown per request.
func (rt *TableDefinition[T]) ActiveSortingLabelsFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.ShowSortLabelsBool, fn)
	return rt
}

// DefaultSort orders the rows by a model field while the user has not sorted
// by a column, for example DefaultSort("CreatedAt", driver.Descending) for the
// newest first. The field need not be a column. Call it again to add a
// tie-breaker; a sort the user picks replaces them all.
func (rt *TableDefinition[T]) DefaultSort(field string, direction driver.Direction) *TableDefinition[T] {
	rt.Sort = append(rt.Sort, Sort{Column: field, Direction: enum.SortIconDirection(direction)})
	return rt
}

// MultiSort enables or disables sorting by more than one column at a time.
// It is enabled by default. When disabled, selecting a new column replaces the
// existing sort and the server accepts only the highest-priority sort.
func (rt *TableDefinition[T]) MultiSort(on ...bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.MultiSortBool, len(on) == 0 || on[0])
	return rt
}

// MultiSortFn resolves whether multiple column sorting is allowed per request.
func (rt *TableDefinition[T]) MultiSortFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.MultiSortBool, fn)
	return rt
}

// Live enables event-driven background refreshes and the live-update control.
func (rt *TableDefinition[T]) Live(on ...bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.LiveBool, len(on) == 0 || on[0])
	return rt
}

// LiveFn decides whether event-driven background refreshes are enabled as the
// table's page renders. An open page keeps the answer it was rendered with.
func (rt *TableDefinition[T]) LiveFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.LiveBool, fn)
	return rt
}

// LivePulse sets whether a live table's indicator flashes each time a refresh
// arrives. It is on by default. LivePulse(false) keeps the indicator and its
// pause button but stops the flash, for tables that refresh often enough that
// it would flash all the time.
func (rt *TableDefinition[T]) LivePulse(on ...bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.LivePulseBool, len(on) == 0 || on[0])
	return rt
}

// LivePulseFn decides whether the live indicator flashes as the table's page
// renders. An open page keeps the answer it was rendered with.
func (rt *TableDefinition[T]) LivePulseFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.LivePulseBool, fn)
	return rt
}

// Title sets the heading shown above the table.  Defaults to empty —
// when omitted, the table renders with no header bar.
func (rt *TableDefinition[T]) Title(title string) *TableDefinition[T] {
	tools.SetFieldValue(&rt.TitleStr, title)
	return rt
}

// TitleFn is a callback alias for Title
func (rt *TableDefinition[T]) TitleFn(fn func(ctx *ctxdriver.Table) (string, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.TitleStr, fn)
	return rt
}

// TitleDescription sets the descriptive subtitle shown below the title.
// Empty values are skipped — there's no header sub-section unless this
// is set.
func (rt *TableDefinition[T]) TitleDescription(description string) *TableDefinition[T] {
	tools.SetFieldValue(&rt.TitleDescriptionStr, description)
	return rt
}

// TitleDescriptionFn is a callback alias for TitleDescription
func (rt *TableDefinition[T]) TitleDescriptionFn(fn func(ctx *ctxdriver.Table) (string, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.TitleDescriptionStr, fn)
	return rt
}

// TitleIcon sets a leading icon next to the title.  Pair with Title to
// give the table a visual identity in dashboards or split-pane views.
func (rt *TableDefinition[T]) TitleIcon(icon *icon.Icon) *TableDefinition[T] {
	tools.SetFieldValue(&rt.TitleIconObj, icon)
	return rt
}

// TitleIconFn is a callback alias for TitleIcon
func (rt *TableDefinition[T]) TitleIconFn(fn func(ctx *ctxdriver.Table) (*icon.Icon, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.TitleIconObj, fn)
	return rt
}

// PerPage sets the page-size options shown in the table footer:
// PerPage(25, 50, 100). The first is the default, which a link or a stored
// state asking for any other size gets too. Use this to tune for the
// expected row size — heavy rows want smaller page sizes, narrow rows
// can fit more before scrolling becomes onerous.
func (rt *TableDefinition[T]) PerPage(perPage ...uint) *TableDefinition[T] {
	tools.SetFieldValue(&rt.PaginationPerPageArr, perPage)
	return rt
}

// PerPageFn is the per-request variant of PerPage — useful when the
// available page sizes depend on user role / device class.
func (rt *TableDefinition[T]) PerPageFn(fn func(ctx *ctxdriver.Table) ([]uint, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.PaginationPerPageArr, fn)
	return rt
}

// PaginationStyle picks between the supported pagination layouts in
// config.PaginationStyle (numbered, simple prev/next, etc.).
func (rt *TableDefinition[T]) PaginationStyle(style config.PaginationStyle) *TableDefinition[T] {
	tools.SetFieldValue(&rt.PaginationStyleStr, style)
	return rt
}

// PaginationStyleFn is the per-request variant of PaginationStyle.
func (rt *TableDefinition[T]) PaginationStyleFn(fn func(ctx *ctxdriver.Table) (config.PaginationStyle, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.PaginationStyleStr, fn)
	return rt
}

// Driver accepts an Iridium driver to define where to source the table's data from
func (rt *TableDefinition[T]) Driver(d driver.IDriver[T]) *TableDefinition[T] {
	dFn := driver.Static[*ctxdriver.TableResolve, T](d)
	rt.ModelDriver = dFn
	return rt
}

// DriverFn is the per-request variant of Driver. The table resolver passes a
// TableResolve context with the current TableRequest; table action routes adapt
// this back to the base Resolve context that action driver wiring expects.
func (rt *TableDefinition[T]) DriverFn(fn func(ctx *ctxdriver.TableResolve) (driver.IDriver[T], error)) *TableDefinition[T] {
	rt.ModelDriver = driver.Dynamic[*ctxdriver.TableResolve, T](fn)
	return rt
}

// actionModelDriver adapts the table driver resolver to the base Resolve
// context that actions still expect. Go's generic types are invariant, so the
// table-specific resolver cannot be passed directly. The table driver is read
// when the action runs, not when the action is attached, so Driver/DriverFn
// may be called before or after RowActions/BulkActions/Click etc.
func (rt *TableDefinition[T]) actionModelDriver() driver.Resolvable[*ctxdriver.Resolve, T] {
	return driver.Dynamic[*ctxdriver.Resolve, T](
		func(ctx *ctxdriver.Resolve) (driver.IDriver[T], error) {
			return rt.ModelDriver.Resolve(&ctxdriver.TableResolve{
				Context:      ctx.Context,
				TableRequest: request.NewTableRequestForTable(ctx.GetRequest(), ""),
			})
		},
	)
}

// Attributes adds custom attributes to the table's root element. The root is
// the table's Alpine component, so an x-data given here is dropped, and
// asserts: put yours on an element around the table.
func (rt *TableDefinition[T]) Attributes(attributes templ.Attributes) *TableDefinition[T] {
	tools.SetFieldValue(&rt.AttributesMap, attributes)
	return rt
}

// AttributesFn resolves custom root attributes for the current table request.
func (rt *TableDefinition[T]) AttributesFn(fn func(ctx *ctxdriver.Table) (templ.Attributes, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.AttributesMap, fn)
	return rt
}

// InfiniteRowAttributes adds attributes to the elements an infinite table
// loads its rows through: the spaces above and below its loaded rows, which
// stand in for the rows not loaded. Every row request is sent from one of
// them, so an attribute such as hx-include applies to each.
func (rt *TableDefinition[T]) InfiniteRowAttributes(attributes templ.Attributes) *TableDefinition[T] {
	tools.SetFieldValue(&rt.InfiniteRowAttributesMap, attributes)
	return rt
}

// InfiniteRowAttributesFn resolves the InfiniteRowAttributes for the current
// table request.
func (rt *TableDefinition[T]) InfiniteRowAttributesFn(fn func(ctx *ctxdriver.Table) (templ.Attributes, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.InfiniteRowAttributesMap, fn)
	return rt
}

// The action setters replace a set of actions, and these name the routes each
// set adds, so a setter's next call drops the routes of actions it replaced.
const (
	headerActionsRoutes  = "table/header-actions"
	bulkActionsRoutes    = "table/bulk-actions"
	groupedActionsRoutes = "table/grouped-actions"
	rowActionsRoutes     = "table/row-actions"
)

// HeaderActions replaces the table's header actions, rendered as buttons
// in its header bar: pass them all in one call.  These run at the table
// level, not per-row — typical uses are "Create new", "Export CSV",
// "Refresh".  Each action's callback fires on the table-level driver, not
// on a specific row.
func (rt *TableDefinition[T]) HeaderActions(actions ...actions.IActionResolvable[T]) *TableDefinition[T] {
	rt.Actionable.RemoveSource(headerActionsRoutes)
	for _, a := range actions {
		a.SetDriver(rt.actionModelDriver())
		rt.Actionable.PrefixedSubActionableFrom(headerActionsRoutes, routes2.DefaultHeaderActionsPrefix, a.GetActionable())
	}
	rt.HeaderActionsArr = actions
	return rt
}

// Columns adds or replaces columns by key (merges). The name of each column should exactly match the name of the field apart
// of the underlying struct for the table. A table has one column per key: a later call replaces the column of the same
// key, and two columns of the same key in one call are a mistake (the first would be lost), which asserts.
func (rt *TableDefinition[T]) Columns(columns ...IColumnResolvable[T]) *TableDefinition[T] {
	seen := make(map[string]bool, len(columns))
	for _, c := range columns {
		key := c.GetKey()
		if seen[key] {
			logger.Assert("table %q: two columns are named %q; a table has one column per name, so the first is replaced. Give each column its own name.", rt.GetFEID(), key)
		}
		seen[key] = true
		rt.ColumnsMap.Set(key, c)
	}
	return rt
}

// BulkActions replaces the table's bulk actions (actions that operate over 1 or more) rows as a group.
func (rt *TableDefinition[T]) BulkActions(actions ...actions.IActionResolvable[T]) *TableDefinition[T] {
	rt.Actionable.RemoveSource(bulkActionsRoutes)
	for _, a := range actions {
		a.SetDriver(rt.actionModelDriver())
		rt.Actionable.PrefixedSubActionableFrom(bulkActionsRoutes, "", a.GetActionable())
	}
	rt.BulkActionsArr = actions
	return rt
}

// GroupedActions attaches a dropdown "actions menu" to each table row — a single
// trigger (defaults to a ⋮ button) that opens a menu of actions. Unlike
// RowActions, which render inline in the row, these are grouped behind one
// trigger. Build the menu with the GroupedActions() alias + MenuActions(...):
//
//	Table(...).GroupedActions(
//	    GroupedActions().ShowGroupNames().MenuActions(
//	        MenuAction("edit").GroupName("Manage").Callback(func(ctx *ctxtable.TableRowAction[T]) error { ... }),
//	        MenuAction("delete").GroupName("Danger").Callback(...),
//	    ),
//	)
//
// Each menu action's callback receives the row context (Model, RowIndex, …), and
// its routes are registered here so the callbacks actually fire.
func (rt *TableDefinition[T]) GroupedActions(a *tableactions.RowGroupedActionsResolvable[T]) *TableDefinition[T] {
	rt.GroupedAction = a
	rt.Actionable.RemoveSource(groupedActionsRoutes)
	for _, menuAction := range a.Menu.MenuActions {
		menuAction.SetDriver(rt.actionModelDriver())
		menuAction.SetRecordParam(routes2.TableRowParam)
		menuAction.SetSlugResolver(coreRoutes.RequestSlugResolver)
		menuAction.SetMenuDisabled(&a.Trigger.DisabledBool)
		rt.Actionable.PrefixedSubActionableFrom(groupedActionsRoutes, "/grouped-actions/{"+routes2.TableRowParam+"}/", menuAction.GetActionable())
	}
	return rt
}

// RowActions replaces the table's row actions (rendered inline in your row). These actions accept callbacks to allow the user to run server side actions.
func (rt *TableDefinition[T]) RowActions(actions ...actions.IActionResolvable[T]) *TableDefinition[T] {
	rt.Actionable.RemoveSource(rowActionsRoutes)
	for _, a := range actions {
		a.SetDriver(rt.actionModelDriver())
		rt.Actionable.PrefixedSubActionableFrom(rowActionsRoutes, "/actions/", a.GetActionable())
	}
	rt.ActionsArr = actions
	return rt
}

// RowAttributes sets a fixed set of HTML attributes applied to every row's
// <tr>. A "class" entry fully replaces the default "ir-table-row" class (include
// it yourself to keep the base styling); other attributes (style, data-*, etc.)
// are applied as-is. For model-dependent styling use RowAttributesFn.
func (rt *TableDefinition[T]) RowAttributes(attrs templ.Attributes) *TableDefinition[T] {
	tools.SetFieldValue(&rt.RowAttributesObj, attrs)
	return rt
}

// RowAttributesFn sets a callback that returns the <tr> attributes for each
// row, with the row's model available on the context (ctx.Model). Use it to
// style an entire row from its data — e.g. highlight the background:
//
//	RowAttributesFn(func(ctx *ctxtable.TableRowAction[Event]) (templ.Attributes, error) {
//	    if ctx.Model != nil && ctx.Model.ByteStatus == events.Problem {
//	        return templ.Attributes{"class": "bg-destructive/10"}, nil
//	    }
//	    return nil, nil
//	})
func (rt *TableDefinition[T]) RowAttributesFn(fn func(ctx *ctxtable.TableRowAction[T]) (templ.Attributes, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.RowAttributesObj, fn)
	return rt
}

// RowBackgroundColor sets a fixed CSS colour applied as the background of every
// row's <tr>. For an opaque hex colour the framework picks a contrasting text
// colour (black or white) for readability; any other colour, such as a
// translucent hex or color-mix() tint, keeps the theme's text colour. For
// model-dependent colours use RowBackgroundColorFn.
//
//	Table(...).RowBackgroundColor("#ff0000")
func (rt *TableDefinition[T]) RowBackgroundColor(color string) *TableDefinition[T] {
	tools.SetFieldValue(&rt.RowBackgroundColorObj, color)
	return rt
}

// RowBackgroundColorFn sets a callback that returns a CSS colour string for the
// row's background, resolved per row with the row's model in context. The text
// colour follows the same rule as RowBackgroundColor.
func (rt *TableDefinition[T]) RowBackgroundColorFn(fn func(ctx *ctxtable.TableRowAction[T]) (string, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.RowBackgroundColorObj, fn)
	return rt
}

// InfiniteScroll replaces the pagination controls with one scrolling list of
// the whole result. Its scrollbar stands for every row: a drag, a click in the
// track, Home, End and the page keys go straight to their place, and the rows
// there load once the scrolling pauses, with placeholder lines until they
// arrive. Only the pages around the reader stay loaded, so a long result stays
// light however far it is scrolled.
//
// Pages are loaded by offset, and new rows have to join the loaded ones: when
// a change to the records has moved them, the table loads all of its rows
// again, so none is left out or shown twice. Rows removed or added above the
// loaded pages move the rows a live refresh brings by as many. This is not a
// point-in-time audit view: a reader can pass a record that moves from below
// them to above while they scroll, so exact traversal requires a snapshot or an
// application-specific cursor workflow.
func (rt *TableDefinition[T]) InfiniteScroll(on ...bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.InfiniteScrollBool, len(on) == 0 || on[0])
	return rt
}

// InfiniteScrollFn conditionally enables InfiniteScroll and has the same
// consistency guarantees described by InfiniteScroll.
func (rt *TableDefinition[T]) InfiniteScrollFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.InfiniteScrollBool, fn)
	return rt
}

// InfiniteScrollingBottomBar shows the total record count below an infinite-scrolling table.
func (rt *TableDefinition[T]) InfiniteScrollingBottomBar(on ...bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.InfiniteScrollingBottomBarBool, len(on) == 0 || on[0])
	return rt
}

// InfiniteScrollingBottomBarFn resolves the infinite-scroll footer per request.
func (rt *TableDefinition[T]) InfiniteScrollingBottomBarFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.InfiniteScrollingBottomBarBool, fn)
	return rt
}

// Filters adds or replaces filters by key (merges). Filters are displayed in the order they are provided in.
// Filters are resolvable: their label, options, visibility, defaults, etc. may be
// static or per-request callbacks, resolved into concrete filters at list time.
//
// Filters narrow what a user sees; they are not access control. The table's
// listing drops a select or tab filter value outside the options offered for
// the request (a filter without options takes any value), but a request can
// still leave a filter out, and a DriverFn and
// table action routes read the table state as the request sent it. Scope the
// rows a user may see in the driver (DriverFn, WithGlobalQuery), or lock a
// filter to its default with Disabled or DisabledFn.
func (rt *TableDefinition[T]) Filters(filters ...filters.ITableFilterResolvable[T]) *TableDefinition[T] {
	for _, f := range filters {
		rt.FiltersMap.Set(f.GetKey(), f)
	}
	return rt
}

// ResolveFilters resolves every registered filter resolvable into its concrete
// form for the given request context, preserving registration order.
func (rt *TableDefinition[T]) ResolveFilters(ctx *ctxdriver.Column) *collections.OrderedMap[string, filters.ITableFilter[T]] {
	out := collections.NewOrderedMap[string, filters.ITableFilter[T]]()
	for _, pair := range rt.FiltersMap.Items() {
		out.Set(pair.Key, pair.Value.Resolve(ctx))
	}
	return out
}

// ClickURL specifies a URL to navigate to when a row is clicked. A URL with
// a scheme other than http, https, mailto, tel, ftp or ftps (javascript:,
// for one) leaves the row unclickable.
func (rt *TableDefinition[T]) ClickURL(url string) *TableDefinition[T] {
	if rt.setClick {
		panic("Any ClickToSelect, Click, ClickURL, or ClickModal function can not exist on the same table definition at the same time. Choose one single-click behaviour.")
	}
	tools.SetFieldValue(&rt.ClickURLStr, url)
	rt.setClick = true
	return rt
}

// ClickURLFn is the per-row variant of ClickURL.
func (rt *TableDefinition[T]) ClickURLFn(fn func(ctx *ctxdriver.TableRow[T]) (string, error)) *TableDefinition[T] {
	if rt.setClick {
		panic("Any ClickToSelect, Click, ClickURL, or ClickModal function can not exist on the same table definition at the same time. Choose one single-click behaviour.")
	}
	tools.SetFieldValue(&rt.ClickURLStr, fn)
	rt.setClick = true
	return rt
}

// ClickRecordPage navigates a clicked row to a record page in the active panel.
// Ancestor route parameters come from the request and the row ID fills the
// page's named record parameter.
func (rt *TableDefinition[T]) ClickRecordPage(target coreRoutes.RecordURLTarget) *TableDefinition[T] {
	if rt.setClick {
		panic("Any ClickToSelect, Click, ClickURL, or ClickModal function can not exist on the same table definition at the same time. Choose one single-click behaviour.")
	}
	if target == nil {
		panic("ClickRecordPage requires a record page")
	}
	rt.ClickRecordPageTarget = target
	rt.setClick = true
	return rt
}

// ensureClickAction lazily creates the table-owned row-click action and wires it
// up exactly like RowClickAction (driver + route registration) so the Click* /
// ClickModal* helpers can configure it without the caller ever touching an
// action directly.
func (rt *TableDefinition[T]) ensureClickAction() *actions.ActionResolvable[*ctxtable.TableRowAction[T], *ctxtable.TableRowAction[T], T] {
	if rt.rowClickAction == nil {
		a := tableactions.NewRowAction[T](routes2.TableRowClick)
		a.SetDriver(rt.actionModelDriver())
		rt.rowClickAction = a
		rt.RowClickActionResolvable = a
		rt.hasClickAction = true
	}
	return rt.rowClickAction
}

// ensureDoubleClickAction lazily creates the table-owned double-click action.
func (rt *TableDefinition[T]) ensureDoubleClickAction() *actions.ActionResolvable[*ctxtable.TableRowAction[T], *ctxtable.TableRowAction[T], T] {
	if rt.doubleClickAction == nil {
		a := tableactions.NewRowAction[T](routes2.TableRowDoubleClick)
		a.SetDriver(rt.actionModelDriver())
		rt.doubleClickAction = a
		rt.DoubleClickActionResolvable = a
	}
	return rt.doubleClickAction
}

// Click registers a server-side callback that runs when a row is clicked. The
// callback receives the row's context (Model, RowIndex, and helpers like
// Redirect / RefreshTable) — the same context a row action gets — so you can
// do whatever you want without wrapping it in an Action yourself.
func (rt *TableDefinition[T]) Click(fn func(ctx *ctxtable.TableRowAction[T]) error) *TableDefinition[T] {
	if rt.setClick {
		panic("Any ClickToSelect, Click, ClickURL, or ClickModal function can not exist on the same table definition at the same time. Choose one single-click behaviour.")
	}
	rt.ensureClickAction().Callback(fn)
	rt.Actionable.SubActionable(rt.rowClickAction.GetActionable())
	rt.setClick = true
	return rt
}

// DoubleClick registers an independent server-side callback that runs when a
// row is double-clicked. It can be combined with any single-click behaviour,
// including ClickToSelect, Click, ClickURL, or ClickRecordPage.
func (rt *TableDefinition[T]) DoubleClick(fn func(ctx *ctxtable.TableRowAction[T]) error) *TableDefinition[T] {
	if rt.setDoubleClick {
		panic("Any DoubleClick or DoubleClickModalForm function can not exist on the same table definition at the same time. Choose one double-click behaviour.")
	}
	rt.ensureDoubleClickAction().Callback(fn)
	rt.Actionable.SubActionable(rt.doubleClickAction.GetActionable())
	rt.setDoubleClick = true
	return rt
}

// DoubleClickModalForm makes a double-click open a modal containing the given
// form. It is independent of the table's single-click behaviour.
func (rt *TableDefinition[T]) DoubleClickModalForm(definition net.ModalFormDefinition) *TableDefinition[T] {
	if rt.setDoubleClick {
		panic("Any DoubleClick or DoubleClickModalForm function can not exist on the same table definition at the same time. Choose one double-click behaviour.")
	}
	rt.ensureDoubleClickAction().ModalForm(definition)
	rt.Actionable.SubActionable(rt.doubleClickAction.GetActionable())
	rt.setDoubleClick = true
	return rt
}

// ClickModalForm makes a row click open a modal containing the given form.
func (rt *TableDefinition[T]) ClickModalForm(definition net.ModalFormDefinition) *TableDefinition[T] {
	if rt.setClick {
		panic("Any ClickToSelect, Click, ClickURL, or ClickModal function can not exist on the same table definition at the same time. Choose one single-click behaviour.")
	}
	rt.ensureClickAction().ModalForm(definition)
	rt.Actionable.SubActionable(rt.rowClickAction.GetActionable())
	rt.setClick = true
	return rt
}

// ClickModalTitle sets the title of the row-click modal.
func (rt *TableDefinition[T]) ClickModalTitle(title string) *TableDefinition[T] {
	rt.ensureClickAction().ModalTitle(title)
	return rt
}

// ClickModalDescription sets the description shown under the row-click modal title.
func (rt *TableDefinition[T]) ClickModalDescription(description string) *TableDefinition[T] {
	rt.ensureClickAction().ModalDescription(description)
	return rt
}

// ClickModalSubmitLabel overrides the submit-button label of the row-click modal.
func (rt *TableDefinition[T]) ClickModalSubmitLabel(label string) *TableDefinition[T] {
	rt.ensureClickAction().ModalSubmitLabel(label)
	return rt
}

// ClickModalTitleFn is the per-request variant of ClickModalTitle; fn gets the row.
func (rt *TableDefinition[T]) ClickModalTitleFn(fn func(ctx *ctxtable.TableRowAction[T]) (string, error)) *TableDefinition[T] {
	rt.ensureClickAction().ModalTitleFn(fn)
	return rt
}

// ClickModalDescriptionFn is the per-request variant of ClickModalDescription.
func (rt *TableDefinition[T]) ClickModalDescriptionFn(fn func(ctx *ctxtable.TableRowAction[T]) (string, error)) *TableDefinition[T] {
	rt.ensureClickAction().ModalDescriptionFn(fn)
	return rt
}

// ClickModalSubmitLabelFn is the per-request variant of ClickModalSubmitLabel.
func (rt *TableDefinition[T]) ClickModalSubmitLabelFn(fn func(ctx *ctxtable.TableRowAction[T]) (string, error)) *TableDefinition[T] {
	rt.ensureClickAction().ModalSubmitLabelFn(fn)
	return rt
}

// ClickModalSize sets the row-click modal size (see ModalSM/MD/LG/XL/Full for shorthands).
func (rt *TableDefinition[T]) ClickModalSize(size blocksconfig.ModalSize) *TableDefinition[T] {
	rt.ensureClickAction().ModalSize(size)
	return rt
}

func (rt *TableDefinition[T]) ClickModalSM() *TableDefinition[T] {
	rt.ensureClickAction().ModalSM()
	return rt
}

func (rt *TableDefinition[T]) ClickModalMD() *TableDefinition[T] {
	rt.ensureClickAction().ModalMD()
	return rt
}

func (rt *TableDefinition[T]) ClickModalLG() *TableDefinition[T] {
	rt.ensureClickAction().ModalLG()
	return rt
}

func (rt *TableDefinition[T]) ClickModalXL() *TableDefinition[T] {
	rt.ensureClickAction().ModalXL()
	return rt
}

func (rt *TableDefinition[T]) ClickModalFull() *TableDefinition[T] {
	rt.ensureClickAction().ModalFull()
	return rt
}

// ClickHiddenFn turns the Click or ClickModalForm action off on rows where fn
// returns true. Those rows get no click attributes and the action's route
// refuses them. ClickToSelect, ClickURL and ClickRecordPage are not actions;
// use ClickToSelectFn to switch click-to-select per request.
func (rt *TableDefinition[T]) ClickHiddenFn(fn func(ctx *ctxtable.TableRowAction[T]) (bool, error)) *TableDefinition[T] {
	rt.ensureClickAction().HiddenFn(fn)
	return rt
}

// DoubleClickHiddenFn turns the double-click off on rows where fn returns
// true, such as for users who opened rows from a View action instead. Those
// rows get no double-click attributes and the action's route refuses them.
func (rt *TableDefinition[T]) DoubleClickHiddenFn(fn func(ctx *ctxtable.TableRowAction[T]) (bool, error)) *TableDefinition[T] {
	rt.ensureDoubleClickAction().HiddenFn(fn)
	return rt
}

// DoubleClickModalTitle sets the title of the double-click modal.
func (rt *TableDefinition[T]) DoubleClickModalTitle(title string) *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalTitle(title)
	return rt
}

// DoubleClickModalDescription sets the description shown under the double-click modal title.
func (rt *TableDefinition[T]) DoubleClickModalDescription(description string) *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalDescription(description)
	return rt
}

// DoubleClickModalSubmitLabel overrides the submit-button label of the double-click modal.
func (rt *TableDefinition[T]) DoubleClickModalSubmitLabel(label string) *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalSubmitLabel(label)
	return rt
}

// DoubleClickModalTitleFn is the per-request variant of DoubleClickModalTitle; fn gets the row.
func (rt *TableDefinition[T]) DoubleClickModalTitleFn(fn func(ctx *ctxtable.TableRowAction[T]) (string, error)) *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalTitleFn(fn)
	return rt
}

// DoubleClickModalDescriptionFn is the per-request variant of DoubleClickModalDescription.
func (rt *TableDefinition[T]) DoubleClickModalDescriptionFn(fn func(ctx *ctxtable.TableRowAction[T]) (string, error)) *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalDescriptionFn(fn)
	return rt
}

// DoubleClickModalSubmitLabelFn is the per-request variant of DoubleClickModalSubmitLabel.
func (rt *TableDefinition[T]) DoubleClickModalSubmitLabelFn(fn func(ctx *ctxtable.TableRowAction[T]) (string, error)) *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalSubmitLabelFn(fn)
	return rt
}

// DoubleClickModalSize sets the double-click modal size (see DoubleClickModalSM/MD/LG/XL/Full for shorthands).
func (rt *TableDefinition[T]) DoubleClickModalSize(size blocksconfig.ModalSize) *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalSize(size)
	return rt
}

func (rt *TableDefinition[T]) DoubleClickModalSM() *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalSM()
	return rt
}

func (rt *TableDefinition[T]) DoubleClickModalMD() *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalMD()
	return rt
}

func (rt *TableDefinition[T]) DoubleClickModalLG() *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalLG()
	return rt
}

func (rt *TableDefinition[T]) DoubleClickModalXL() *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalXL()
	return rt
}

func (rt *TableDefinition[T]) DoubleClickModalFull() *TableDefinition[T] {
	rt.ensureDoubleClickAction().ModalFull()
	return rt
}

// SearchDebounce waits d after the user stops typing in the table's search
// before it refreshes.
func (tr *TableDefinition[T]) SearchDebounce(d time.Duration) *TableDefinition[T] {
	tools.SetFieldValue(&tr.SearchDebounceMsInt, int(tools.Milliseconds(d)))
	return tr
}

// SearchDebounceFn is a callback alias for SearchDebounce
func (tr *TableDefinition[T]) SearchDebounceFn(fn func(ctx *ctxdriver.Table) (time.Duration, error)) *TableDefinition[T] {
	tools.SetFieldValue(&tr.SearchDebounceMsInt, tools.MapFn(fn, func(debounce time.Duration) int { return int(tools.Milliseconds(debounce)) }))
	return tr
}

// BulkActionPosition sets the position of bulk actions in the table
func (tr *TableDefinition[T]) BulkActionPosition(position config.BulkActionsPosition) *TableDefinition[T] {
	tools.SetFieldValue(&tr.BulkActionPositionStr, position)
	return tr
}

// BulkActionPositionFn is a callback alias for BulkActionPosition
func (tr *TableDefinition[T]) BulkActionPositionFn(fn func(ctx *ctxdriver.Table) (config.BulkActionsPosition, error)) *TableDefinition[T] {
	tools.SetFieldValue(&tr.BulkActionPositionStr, fn)
	return tr
}

// ActiveFilterPosition sets the position of the active filters on the table
func (tr *TableDefinition[T]) ActiveFilterPosition(position config.ActiveFilterPosition) *TableDefinition[T] {
	tools.SetFieldValue(&tr.ActiveFilterPositionStr, position)
	return tr
}

// ActiveFilterPositionFn is a callback alias for ActiveFilterPosition
func (tr *TableDefinition[T]) ActiveFilterPositionFn(fn func(ctx *ctxdriver.Table) (config.ActiveFilterPosition, error)) *TableDefinition[T] {
	tools.SetFieldValue(&tr.ActiveFilterPositionStr, fn)
	return tr
}

// Poll turns on polling for your table at the default rate of DefaultPollRateMs.
// Poll(false) turns it off.
func (tr *TableDefinition[T]) Poll(on ...bool) *TableDefinition[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&tr.PollMsInt, 0)
		return tr
	}
	tools.SetFieldValue(&tr.PollMsInt, DefaultPollRateMs)
	return tr
}

// PollFn is a callback alias used to toggle polling on and off
func (tr *TableDefinition[T]) PollFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	tools.SetFieldValue(&tr.PollMsInt, tools.MapFn(fn, func(poll bool) int {
		if poll {
			return DefaultPollRateMs
		}
		return 0
	}))
	return tr
}

// PollInterval turns on polling for the table, refreshing it every d. Poll
// does the same at the default rate.
func (tr *TableDefinition[T]) PollInterval(d time.Duration) *TableDefinition[T] {
	tools.SetFieldValue(&tr.PollMsInt, int(tools.Milliseconds(d)))
	return tr
}

// PollIntervalFn is a callback alias for PollInterval; zero turns polling off.
func (tr *TableDefinition[T]) PollIntervalFn(fn func(ctx *ctxdriver.Table) (time.Duration, error)) *TableDefinition[T] {
	tools.SetFieldValue(&tr.PollMsInt, tools.MapFn(fn, func(interval time.Duration) int { return int(tools.Milliseconds(interval)) }))
	return tr
}

func (rt *TableDefinition[T]) GetBulkActions() []actions.IActionResolvable[T] {
	return rt.BulkActionsArr
}

func (rt *TableDefinition[T]) GetFilterList() []filters.ITableFilterResolvable[T] {
	return rt.FiltersMap.Values()
}

func (rt *TableDefinition[T]) GetDriver() driver.Resolvable[*ctxdriver.TableResolve, T] {
	return rt.ModelDriver
}

// ID sets the table's front-end id, the DOM id that SSE refreshes and saved
// table state address it by.
func (rt *TableDefinition[T]) ID(feID string) *TableDefinition[T] {
	rt.FEIDable.SetFEID(feID)
	return rt
}

// IDPrefix sets the table's front-end id to the given prefix plus a short
// random suffix (e.g. IDPrefix("events") -> "events-1a2b3c4d"). Use this when
// many tables should be refreshable as a group via SSE
// UpdateByFEIDPrefix("events") while still keeping unique DOM ids so they don't
// trip over each other — particularly when the same table is rendered multiple
// times (e.g. under the layout manager).
func (rt *TableDefinition[T]) IDPrefix(prefix string) *TableDefinition[T] {
	rt.FEIDable.SetFEIDPrefix(prefix)
	return rt
}

// IDFn sets a per-request hook that computes the table's front-end id. Use it
// when one table definition is rendered as several independently-scoped
// instances (e.g. derive the id from a request value). Returning "" falls back
// to the echoed "feid" param, a host context override, then the static ID;
// an error fails the request (see callbackerr). See id.FEIDable.ResolveFEID
// for the full precedence.
func (rt *TableDefinition[T]) IDFn(fn func(ctx *ctxbase.Context) (string, error)) *TableDefinition[T] {
	rt.FEIDable.SetFEIDFn(fn)
	return rt
}

// Persist saves table state in the browser's local storage. A stable FEID is
// required so the same table can restore its state on a later visit.
func (rt *TableDefinition[T]) Persist(on ...bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.PersistBool, len(on) == 0 || on[0])
	return rt
}

// PersistFn determines per request whether table state should be persisted.
func (rt *TableDefinition[T]) PersistFn(fn func(ctx *ctxdriver.Table) (bool, error)) *TableDefinition[T] {
	tools.SetFieldValue(&rt.PersistBool, fn)
	return rt
}

// LoadTableStateUsing loads a table's persisted state from your own store (a
// user's saved view, say) when the table persists: it runs only with Persist
// or a PersistFn that returns true, which it does not turn on itself. It runs
// when the table's page loads, and on each request the table sends as the user
// searches, filters, sorts, pages or scrolls, so that only a changed state is
// saved. A live refresh, which changes none, doesn't run it.
func (rt *TableDefinition[T]) LoadTableStateUsing(fn func(ctx *ctxdriver.Table, feID string) (*request.TableRequest, error)) *TableDefinition[T] {
	rt.LoadTableStateFn = fn
	return rt
}

// SaveTableStateUsing saves a table's state to your own store when it differs
// from the one LoadTableStateUsing returns, if the table persists (Persist or
// PersistFn, which it does not turn on itself): as the user changes it, and
// when they open a link that carries one. A filter at its default is left out,
// so a default that changes from day to day still applies.
func (rt *TableDefinition[T]) SaveTableStateUsing(fn func(ctx *ctxdriver.Table, feID string, state request.TableRequest) error) *TableDefinition[T] {
	rt.SaveTableStateFn = fn
	return rt
}

// OnTableRequest mutates the effective request before filters, columns, actions,
// and the model driver resolve against it. It runs after disabled filters are
// set to their defaults, so a value it gives one of them is kept.
func (rt *TableDefinition[T]) OnTableRequest(fn func(ctx *ctxdriver.Table, state request.TableRequest) request.TableRequest) *TableDefinition[T] {
	rt.OnTableRequestFn = fn
	return rt
}
