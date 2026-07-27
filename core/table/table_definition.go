package table

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	action2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/iridium/id"
	"github.com/iridiumgo/iridium/core/net"
	coreRoutes "github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/config"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/network/request"
	routes2 "github.com/iridiumgo/iridium/network/routes"
)

// TableDefinition is a structure that contains the required options to render out a data table in Iridium.
// They require a dedicated Driver to source the data for the table prior to rendering.
type TableDefinition[T core.Model] struct {
	*action2.Actionable
	*id.FEIDable
	TitleStr                       tools.Resolvable[*ctxDriver.Column, string]
	TitleIconObj                   tools.Resolvable[*ctxDriver.Column, *icon.Icon]
	TitleDescriptionStr            tools.Resolvable[*ctxDriver.Column, string]
	ColumnsMap                     *collections.OrderedMap[string, IColumnResolvable[T]]
	HeaderActionsArr               []actions.IActionResolvable[T]
	BulkActionsArr                 []actions.IActionResolvable[T]
	ActionsArr                     []actions.IActionResolvable[T]
	GroupedAction                  *action.RowGroupedActionsResolvable[T]
	Sort                           []Sort
	FiltersMap                     *collections.OrderedMap[string, filter.ITableFilterResolvable[T]]
	PaginationPerPageArr           tools.Resolvable[*ctxDriver.Column, []uint]
	PaginateBool                   bool
	PaginationStyleStr             tools.Resolvable[*ctxDriver.Column, config.PaginationStyle]
	InfiniteScrollBool             tools.Resolvable[*ctxDriver.Column, bool]
	InfiniteScrollingBottomBarBool tools.Resolvable[*ctxDriver.Column, bool]
	ClickURLStr                    tools.Resolvable[*ctxDriver.TableRow[T], string]
	// RowClickActionResolvable is the action that fires when the user
	// clicks anywhere on a row (outside of the bulk-select checkbox or
	// the row-actions cell, which both stop propagation).
	RowClickActionResolvable actions.IActionResolvable[T]
	// rowClickAction is the internal, table-owned action backing the Click* /
	// ClickModal* convenience methods. It's the same machinery as RowClickAction,
	// but the caller never has to construct an action themselves.
	rowClickAction           *actions.ActionResolvable[*ctxTable.TableRowAction[T], *ctxTable.TableRowAction[T], T]
	ModelDriver              tools.Resolvable[*ctxDriver.TableResolve, driver.IDriver[T]]
	BulkActionPositionStr    tools.Resolvable[*ctxDriver.Column, config.BulkActionsPosition]
	ActiveFilterPositionStr  tools.Resolvable[*ctxDriver.Column, config.ActiveFilterPosition]
	GroupedActionPositionStr tools.Resolvable[*ctxDriver.Column, config.GroupedActionsPosition]
	DensityStr               tools.Resolvable[*ctxDriver.Column, config.TableDensity]
	// ShowSortLabelsBool surfaces the active column sort(s) as chips in the
	// active-filters bar, so operators can plainly see a table is sorted.
	ShowSortLabelsBool        tools.Resolvable[*ctxDriver.Column, bool]
	LiveBool                  tools.Resolvable[*ctxDriver.Column, bool]
	PollMsInt                 tools.Resolvable[*ctxDriver.Column, int]
	SearchDebounceMsInt       tools.Resolvable[*ctxDriver.Column, int]
	PersistBool               tools.Resolvable[*ctxDriver.Column, bool]
	LoadTableStateFn          func(ctx *ctxDriver.Column, feID string) (*request.TableRequest, error)
	SaveTableStateFn          func(ctx *ctxDriver.Column, feID string, state request.TableRequest) error
	OnTableRequestFn          func(ctx *ctxDriver.Column, state request.TableRequest) request.TableRequest
	RightClickContextMenuBool tools.Resolvable[*ctxDriver.Column, bool]
	DragSelectRowsBool        tools.Resolvable[*ctxDriver.Column, bool]
	EmptyMessageStr           tools.Resolvable[*ctxDriver.Column, string]
	ReorderableBool           tools.Resolvable[*ctxDriver.Column, bool]
	AttributesMap             tools.Resolvable[*ctxDriver.Column, templ.Attributes]
	InfiniteRowAttributesMap  tools.Resolvable[*ctxDriver.Column, templ.Attributes]
	// RowAttributesObj produces extra attributes for each row's <tr>, resolved
	// per row with the row's model in context. A "class" key fully overrides the
	// default row class (include "ir-table-row" yourself to keep it); everything
	// else (style, data-*, ...) is merged over the row-click attributes. Use it
	// to style a whole row from its model (e.g. highlight a row).
	RowAttributesObj tools.Resolvable[*ctxTable.TableRowAction[T], templ.Attributes]
	// RowBackgroundColorObj is a CSS colour string for the row's background,
	// resolved per row. The framework automatically applies a contrasting text
	// colour (black or white) for readability. Use instead of manually adding
	// background-color via RowAttributes when you want automatic contrast.
	RowBackgroundColorObj tools.Resolvable[*ctxTable.TableRowAction[T], string]
	ViewHooksMap          map[TableViewHook][]tableViewHookResolvable
	hasClickAction        bool
	setClick              bool
}

func NewTable[T core.Model](d driver.IDriver[T]) *TableDefinition[T] {
	RegisterTableResolvers[T]()
	drFn := tools.Resolvable[*ctxDriver.TableResolve, driver.IDriver[T]]{IsStatic: true, StaticValue: d}
	return &TableDefinition[T]{
		FEIDable:                 id.NewFEIDable(),
		PaginationPerPageArr:     tools.Resolvable[*ctxDriver.Column, []uint]{IsStatic: true, StaticValue: []uint{10, 25, 50}},
		Actionable:               action2.NewActionable(),
		ColumnsMap:               collections.NewOrderedMap[string, IColumnResolvable[T]](),
		HeaderActionsArr:         make([]actions.IActionResolvable[T], 0),
		BulkActionsArr:           make([]actions.IActionResolvable[T], 0),
		ActionsArr:               make([]actions.IActionResolvable[T], 0),
		FiltersMap:               collections.NewOrderedMap[string, filter.ITableFilterResolvable[T]](),
		Sort:                     make([]Sort, 0),
		BulkActionPositionStr:    tools.Resolvable[*ctxDriver.Column, config.BulkActionsPosition]{IsStatic: true, StaticValue: config.BulkActionsHeader},
		ActiveFilterPositionStr:  tools.Resolvable[*ctxDriver.Column, config.ActiveFilterPosition]{IsStatic: true, StaticValue: config.ActiveFilterHeader},
		GroupedActionPositionStr: tools.Resolvable[*ctxDriver.Column, config.GroupedActionsPosition]{IsStatic: true, StaticValue: config.GroupedActionsRight},
		DensityStr:               tools.Resolvable[*ctxDriver.Column, config.TableDensity]{IsStatic: true, StaticValue: config.TableDensityDefault},
		ModelDriver:              drFn,
		SearchDebounceMsInt:      tools.Resolvable[*ctxDriver.Column, int]{IsStatic: true, StaticValue: 500},
		PaginationStyleStr:       tools.Resolvable[*ctxDriver.Column, config.PaginationStyle]{IsStatic: true, StaticValue: config.PaginationStyleFull},
		EmptyMessageStr:          tools.Resolvable[*ctxDriver.Column, string]{IsStatic: true, StaticValue: "No results found"},
		ViewHooksMap:             make(map[TableViewHook][]tableViewHookResolvable),
	}
}

// GroupedActionPosition controls whether grouped row actions render on the
// right side of the row or beside the row selection checkbox.
func (rt *TableDefinition[T]) GroupedActionPosition(position config.GroupedActionsPosition) *TableDefinition[T] {
	tools.SetFieldValue(&rt.GroupedActionPositionStr, position)
	return rt
}

// GroupedActionPositionFn is a callback alias for GroupedActionPosition.
func (rt *TableDefinition[T]) GroupedActionPositionFn(fn func(ctx *ctxDriver.Column) config.GroupedActionsPosition) *TableDefinition[T] {
	tools.SetFieldValue(&rt.GroupedActionPositionStr, fn)
	return rt
}

// RightClickContextMenu lets rows open their GroupedActions menu from the
// browser context-menu gesture.
func (rt *TableDefinition[T]) RightClickContextMenu(enabled ...bool) *TableDefinition[T] {
	on := true
	if len(enabled) > 0 {
		on = enabled[0]
	}
	tools.SetFieldValue(&rt.RightClickContextMenuBool, on)
	return rt
}

// RightClickContextMenuFn is a callback alias for RightClickContextMenu.
func (rt *TableDefinition[T]) RightClickContextMenuFn(fn func(ctx *ctxDriver.Column) bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.RightClickContextMenuBool, fn)
	return rt
}

// DragSelectRows lets selectable rows be clicked and dragged without holding
// shift. This is opt-in because it takes over normal row click behaviour.
func (rt *TableDefinition[T]) DragSelectRows(enabled ...bool) *TableDefinition[T] {
	on := true
	if len(enabled) > 0 {
		on = enabled[0]
	}
	tools.SetFieldValue(&rt.DragSelectRowsBool, on)
	return rt
}

// DragSelectRowsFn is a callback alias for DragSelectRows.
func (rt *TableDefinition[T]) DragSelectRowsFn(fn func(ctx *ctxDriver.Column) bool) *TableDefinition[T] {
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
func (rt *TableDefinition[T]) DensityFn(fn func(ctx *ctxDriver.Column) config.TableDensity) *TableDefinition[T] {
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
// Defaults to "No results found".
func (rt *TableDefinition[T]) EmptyMessage(message string) *TableDefinition[T] {
	tools.SetFieldValue(&rt.EmptyMessageStr, message)
	return rt
}

// EmptyMessageFn is a callback alias for EmptyMessage, resolving the empty-state
// message per request.
func (rt *TableDefinition[T]) EmptyMessageFn(fn func(ctx *ctxDriver.Column) string) *TableDefinition[T] {
	tools.SetFieldValue(&rt.EmptyMessageStr, fn)
	return rt
}

// Reorderable enables (default) or disables the ability for users to drag column
// headers left/right to reorder them. Reordering is resolved server-side via the
// col_order parameter; when disabled, no drag handles are rendered.
func (rt *TableDefinition[T]) Reorderable(enabled ...bool) *TableDefinition[T] {
	on := true
	if len(enabled) > 0 {
		on = enabled[0]
	}
	tools.SetFieldValue(&rt.ReorderableBool, on)
	return rt
}

// ReorderableFn is a callback alias for Reorderable, resolving whether column
// reordering is allowed per request.
func (rt *TableDefinition[T]) ReorderableFn(fn func(ctx *ctxDriver.Column) bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.ReorderableBool, fn)
	return rt
}

// ActiveSortingLabels surfaces the table's active column sort(s) as chips in the
// active-filters bar — alongside filters and search — so an operator can plainly
// see the table is sorted (and clear a sort from the chip). Off by default.
// Pass false to disable explicitly.
func (rt *TableDefinition[T]) ActiveSortingLabels(enabled ...bool) *TableDefinition[T] {
	on := true
	if len(enabled) > 0 {
		on = enabled[0]
	}
	tools.SetFieldValue(&rt.ShowSortLabelsBool, on)
	return rt
}

// ActiveSortingLabelsFn is a callback alias for ActiveSortingLabels, resolving
// whether sort chips are shown per request.
func (rt *TableDefinition[T]) ActiveSortingLabelsFn(fn func(ctx *ctxDriver.Column) bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.ShowSortLabelsBool, fn)
	return rt
}

// Live enables event-driven background refreshes and the live-update control.
func (rt *TableDefinition[T]) Live(enabled ...bool) *TableDefinition[T] {
	on := true
	if len(enabled) > 0 {
		on = enabled[0]
	}
	tools.SetFieldValue(&rt.LiveBool, on)
	return rt
}

// LiveFn resolves whether event-driven background refreshes are enabled per request.
func (rt *TableDefinition[T]) LiveFn(fn func(ctx *ctxDriver.Column) bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.LiveBool, fn)
	return rt
}

// Title sets the heading shown above the table.  Defaults to empty —
// when omitted, the table renders with no header bar.
func (rt *TableDefinition[T]) Title(title string) *TableDefinition[T] {
	tools.SetFieldValue(&rt.TitleStr, title)
	return rt
}

// TitleFn is a callback alias for Title
func (rt *TableDefinition[T]) TitleFn(fn func(ctx *ctxDriver.Column) string) *TableDefinition[T] {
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
func (rt *TableDefinition[T]) TitleDescriptionFn(fn func(ctx *ctxDriver.Column) string) *TableDefinition[T] {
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
func (rt *TableDefinition[T]) TitleIconFn(fn func(ctx *ctxDriver.Column) *icon.Icon) *TableDefinition[T] {
	tools.SetFieldValue(&rt.TitleIconObj, fn)
	return rt
}

// PerPage sets the page-size options shown in the table footer.  The
// first value in the slice is the default.  Use this to tune for the
// expected row size — heavy rows want smaller page sizes, narrow rows
// can fit more before scrolling becomes onerous.
func (rt *TableDefinition[T]) PerPage(perPage []uint) *TableDefinition[T] {
	tools.SetFieldValue(&rt.PaginationPerPageArr, perPage)
	return rt
}

// PerPageFn is the per-request variant of PerPage — useful when the
// available page sizes depend on user role / device class.
func (rt *TableDefinition[T]) PerPageFn(fn func(ctx *ctxDriver.TableRow[T]) []uint) *TableDefinition[T] {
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
func (rt *TableDefinition[T]) PaginationStyleFn(fn func(ctx *ctxDriver.TableRow[T]) config.PaginationStyle) *TableDefinition[T] {
	tools.SetFieldValue(&rt.PaginationStyleStr, fn)
	return rt
}

// Driver accepts an Iridium driver to define where to source the table's data from
func (rt *TableDefinition[T]) Driver(d driver.IDriver[T]) *TableDefinition[T] {
	dFn := tools.Resolvable[*ctxDriver.TableResolve, driver.IDriver[T]]{IsStatic: true, StaticValue: d}
	rt.ModelDriver = dFn
	return rt
}

// TODO - driver callbacks do NOT update sub action form drivers or sub action drivers...
// DriverFn is the per-request variant of Driver. The table resolver passes a
// TableResolve context with the current TableRequest; table action routes adapt
// this back to the base Resolve context that action driver wiring expects.
// CAUTION: Try to avoid swapping your drivers to a completely different driver
// type, particularly when involved with a table. Your table's column level
// callbacks like the custom sort query and search query are injected based on
// the initial definition you provide during type generation and then later
// runtime asserted. It's highly encouraged you avoid runtime swapping to
// entirely different driver types (say from GORM -> Array) here, to avoid
// potentially panicking your application.
func (rt *TableDefinition[T]) DriverFn(fn func(ctx *ctxDriver.TableResolve) driver.IDriver[T]) *TableDefinition[T] {
	rt.ModelDriver = tools.Resolvable[*ctxDriver.TableResolve, driver.IDriver[T]]{IsStatic: false, Resolver: fn}
	return rt
}

// actionModelDriver adapts the table driver resolver to the base Resolve
// context that actions still expect. Go's generic types are invariant, so the
// table-specific resolver cannot be passed directly.
func (rt *TableDefinition[T]) actionModelDriver() tools.Resolvable[*ctxDriver.Resolve, driver.IDriver[T]] {
	if rt.ModelDriver.IsStatic {
		return tools.Resolvable[*ctxDriver.Resolve, driver.IDriver[T]]{IsStatic: true, StaticValue: rt.ModelDriver.StaticValue}
	}
	return tools.Resolvable[*ctxDriver.Resolve, driver.IDriver[T]]{
		IsStatic: false,
		Resolver: func(ctx *ctxDriver.Resolve) driver.IDriver[T] {
			return rt.ModelDriver.Get(&ctxDriver.TableResolve{
				Context:      ctx.Context,
				TableRequest: request.NewTableRequestForTable(ctx.GetRequest(), ""),
			})
		},
	}
}

// Attributes adds custom attributes to the table's root element.
func (rt *TableDefinition[T]) Attributes(attributes templ.Attributes) *TableDefinition[T] {
	tools.SetFieldValue(&rt.AttributesMap, attributes)
	return rt
}

// AttributesFn resolves custom root attributes for the current table request.
func (rt *TableDefinition[T]) AttributesFn(fn func(ctx *ctxDriver.Column) templ.Attributes) *TableDefinition[T] {
	tools.SetFieldValue(&rt.AttributesMap, fn)
	return rt
}

// InfiniteRowAttributes adds custom attributes to the row that requests the next infinite-scroll page.
func (rt *TableDefinition[T]) InfiniteRowAttributes(attributes templ.Attributes) *TableDefinition[T] {
	tools.SetFieldValue(&rt.InfiniteRowAttributesMap, attributes)
	return rt
}

// InfiniteRowAttributesFn resolves custom infinite-scroll row attributes for the current table request.
func (rt *TableDefinition[T]) InfiniteRowAttributesFn(fn func(ctx *ctxDriver.Column) templ.Attributes) *TableDefinition[T] {
	tools.SetFieldValue(&rt.InfiniteRowAttributesMap, fn)
	return rt
}

// HeaderActions registers actions rendered as buttons in the table's
// header bar.  These run at the table level, not per-row — typical
// uses are "Create new", "Export CSV", "Refresh".  Each action's
// callback fires on the table-level driver, not on a specific row.
func (rt *TableDefinition[T]) HeaderActions(actions ...actions.IActionResolvable[T]) *TableDefinition[T] {
	for _, a := range actions {
		a.ISetDriver(rt.actionModelDriver())
		rt.Actionable.PrefixedSubActionable(routes2.DefaultHeaderActionsPrefix, a.GetActionable())
	}
	rt.HeaderActionsArr = actions
	return rt
}

// Columns accepts a list of column types. The name of each column should exactly match the name of the field apart
// of the underlying struct for the table.
func (rt *TableDefinition[T]) Columns(columns ...IColumnResolvable[T]) *TableDefinition[T] {
	for _, c := range columns {
		rt.ColumnsMap.Set(c.GetKey(), c)
	}
	return rt
}

// BulkActions accepts a list of bulk actions (actions that operate over 1 or more) rows as a group.
func (rt *TableDefinition[T]) BulkActions(actions ...actions.IActionResolvable[T]) *TableDefinition[T] {
	for _, a := range actions {
		a.ISetDriver(rt.actionModelDriver())
		rt.Actionable.PrefixedSubActionable("/bulk-actions/", a.GetActionable())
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
//	        MenuAction("edit").GroupName("Manage").Callback(func(ctx *ctxTable.TableRowAction[T]) error { ... }),
//	        MenuAction("delete").GroupName("Danger").Callback(...),
//	    ),
//	)
//
// Each menu action's callback receives the row context (Model, RowIndex, …), and
// its routes are registered here so the callbacks actually fire.
func (rt *TableDefinition[T]) GroupedActions(a *action.RowGroupedActionsResolvable[T]) *TableDefinition[T] {
	rt.GroupedAction = a
	for _, menuAction := range a.Menu.MenuActions {
		menuAction.ISetDriver(rt.actionModelDriver())
		menuAction.SetSlugResolver(coreRoutes.IDSlugResolver)
		rt.Actionable.PrefixedSubActionable("/grouped-actions/{id}/", menuAction.GetActionable())
	}
	return rt
}

// RowActions accepts a list of actions to render inline in your row. These actions accept callbacks to allow the user to run server side actions.
func (rt *TableDefinition[T]) RowActions(actions ...actions.IActionResolvable[T]) *TableDefinition[T] {
	for _, a := range actions {
		a.ISetDriver(rt.actionModelDriver())
		rt.Actionable.PrefixedSubActionable("/actions/", a.GetActionable())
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
//	RowAttributesFn(func(ctx *ctxTable.TableRowAction[Event]) templ.Attributes {
//	    if ctx.Model != nil && ctx.Model.ByteStatus == events.Problem {
//	        return templ.Attributes{"class": "bg-destructive/10"}
//	    }
//	    return nil
//	})
func (rt *TableDefinition[T]) RowAttributesFn(fn func(ctx *ctxTable.TableRowAction[T]) templ.Attributes) *TableDefinition[T] {
	tools.SetFieldValue(&rt.RowAttributesObj, fn)
	return rt
}

// RowBackgroundColor sets a fixed CSS colour applied as the background of every
// row's <tr>. The framework automatically picks a contrasting text colour (black
// or white) for readability. For model-dependent colours use RowBackgroundColorFn.
//
//	Table(...).RowBackgroundColor("#ff0000")
func (rt *TableDefinition[T]) RowBackgroundColor(color string) *TableDefinition[T] {
	tools.SetFieldValue(&rt.RowBackgroundColorObj, color)
	return rt
}

// RowBackgroundColorFn sets a callback that returns a CSS colour string for the
// row's background, resolved per row with the row's model in context. The
// framework automatically picks a contrasting text colour (black or white) for
// readability.
func (rt *TableDefinition[T]) RowBackgroundColorFn(fn func(ctx *ctxTable.TableRowAction[T]) string) *TableDefinition[T] {
	tools.SetFieldValue(&rt.RowBackgroundColorObj, fn)
	return rt
}

// InfiniteScroll replaces traditional pagination controls with a bounded,
// offset-paginated scrolling window. It is reliable for ordinary operational
// and administration tables, and live updates make boundary inconsistencies
// rare. The edge case occurs when page N has settled, a server-side change
// shifts records ahead of its boundary, and page N+1 loads before the live
// refresh begins; the shifted offset can repeat or skip one row. This is not a
// point-in-time audit view, so exact traversal requires a snapshot or an
// application-specific cursor workflow.
func (rt *TableDefinition[T]) InfiniteScroll() *TableDefinition[T] {
	tools.SetFieldValue(&rt.InfiniteScrollBool, true)
	return rt
}

// InfiniteScrollFn conditionally enables InfiniteScroll and has the same
// consistency guarantees described by InfiniteScroll.
func (rt *TableDefinition[T]) InfiniteScrollFn(fn func(ctx *ctxDriver.Column) bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.InfiniteScrollBool, fn)
	return rt
}

// InfiniteScrollingBottomBar shows the total record count below an infinite-scrolling table.
func (rt *TableDefinition[T]) InfiniteScrollingBottomBar(enabled ...bool) *TableDefinition[T] {
	on := true
	if len(enabled) > 0 {
		on = enabled[0]
	}
	tools.SetFieldValue(&rt.InfiniteScrollingBottomBarBool, on)
	return rt
}

// InfiniteScrollingBottomBarFn resolves the infinite-scroll footer per request.
func (rt *TableDefinition[T]) InfiniteScrollingBottomBarFn(fn func(ctx *ctxDriver.Column) bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.InfiniteScrollingBottomBarBool, fn)
	return rt
}

// Filters accepts a list of user defined table filters. Filters are displayed in the order they are provided in.
// Filters are resolvable: their label, options, visibility, defaults, etc. may be
// static or per-request callbacks, resolved into concrete filters at list time.
func (rt *TableDefinition[T]) Filters(filters ...filter.ITableFilterResolvable[T]) *TableDefinition[T] {
	for _, f := range filters {
		rt.FiltersMap.Set(f.GetKey(), f)
	}
	return rt
}

// ResolveFilters resolves every registered filter resolvable into its concrete
// form for the given request context, preserving registration order.
func (rt *TableDefinition[T]) ResolveFilters(ctx *ctxDriver.Column) *collections.OrderedMap[string, filter.ITableFilter[T]] {
	out := collections.NewOrderedMap[string, filter.ITableFilter[T]]()
	for _, pair := range rt.FiltersMap.Items() {
		out.Set(pair.Key, pair.Value.Resolve(ctx))
	}
	return out
}

// ClickURL specifies a URL to navigate to when a row is clicked.
func (rt *TableDefinition[T]) ClickURL(url string) *TableDefinition[T] {
	if rt.setClick {
		panic("Any Click, ClickURL###, or ClickModal### functions can not exist on the same table definition at the same time. Remove one.")
	}
	tools.SetFieldValue(&rt.ClickURLStr, url)
	rt.setClick = true
	return rt
}

// ClickURLFn is the per-row variant of ClickURL.
func (rt *TableDefinition[T]) ClickURLFn(fn func(ctx *ctxDriver.TableRow[T]) string) *TableDefinition[T] {
	if rt.setClick {
		panic("Any Click, ClickURL###, or ClickModal### functions can not exist on the same table definition at the same time. Remove one.")
	}
	tools.SetFieldValue(&rt.ClickURLStr, fn)
	rt.setClick = true
	return rt
}

// ensureClickAction lazily creates the table-owned row-click action and wires it
// up exactly like RowClickAction (driver + route registration) so the Click* /
// ClickModal* helpers can configure it without the caller ever touching an
// action directly.
func (rt *TableDefinition[T]) ensureClickAction() *actions.ActionResolvable[*ctxTable.TableRowAction[T], *ctxTable.TableRowAction[T], T] {
	if rt.rowClickAction == nil {
		a := action.NewRowActionResolvable[T](routes2.TableRowClick, nil)
		a.ISetDriver(rt.actionModelDriver())
		rt.rowClickAction = a
		rt.RowClickActionResolvable = a
		rt.hasClickAction = true
	}
	return rt.rowClickAction
}

// Click registers a server-side callback that runs when a row is clicked. The
// callback receives the row's context (Model, RowIndex, and helpers like
// HXRedirect / RefreshTable) — the same context a row action gets — so you can
// do whatever you want without wrapping it in an Action yourself.
func (rt *TableDefinition[T]) Click(fn func(ctx *ctxTable.TableRowAction[T]) error) *TableDefinition[T] {
	if rt.setClick {
		panic("Any Click, ClickURL###, or ClickModal### functions can not exist on the same table definition at the same time. Remove one.")
	}
	rt.ensureClickAction().Callback(fn)
	rt.Actionable.SubActionable(rt.rowClickAction.GetActionable())
	rt.setClick = true
	return rt
}

// ClickModalForm makes a row click open a modal containing the given form.
func (rt *TableDefinition[T]) ClickModalForm(definition net.ModalFormDefinition) *TableDefinition[T] {
	if rt.setClick {
		panic("Any Click### and ClickModal### functions can not exist on the same table definition at the same time. Remove one.")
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

// ClickModalSize sets the row-click modal size (see ModalSm/Md/Lg/Xl/Full for shorthands).
func (rt *TableDefinition[T]) ClickModalSize(size string) *TableDefinition[T] {
	rt.ensureClickAction().ModalSize(size)
	return rt
}

func (rt *TableDefinition[T]) ClickModalSm() *TableDefinition[T] {
	rt.ensureClickAction().ModalSm()
	return rt
}

func (rt *TableDefinition[T]) ClickModalMd() *TableDefinition[T] {
	rt.ensureClickAction().ModalMd()
	return rt
}

func (rt *TableDefinition[T]) ClickModalLg() *TableDefinition[T] {
	rt.ensureClickAction().ModalLg()
	return rt
}

func (rt *TableDefinition[T]) ClickModalXl() *TableDefinition[T] {
	rt.ensureClickAction().ModalXl()
	return rt
}

func (rt *TableDefinition[T]) ClickModalFull() *TableDefinition[T] {
	rt.ensureClickAction().ModalFull()
	return rt
}

// SearchDebounceMs specifies the debounce time in miliseconds for the table's search input
func (tr *TableDefinition[T]) SearchDebounceMs(ms int) *TableDefinition[T] {
	tools.SetFieldValue(&tr.SearchDebounceMsInt, ms)
	return tr
}

// SearchDebounceMsFn is a callback alias for SearchDebounceMs
func (tr *TableDefinition[T]) SearchDebounceMsFn(fn func(ctx *ctxDriver.Column) int) *TableDefinition[T] {
	tools.SetFieldValue(&tr.SearchDebounceMsInt, fn)
	return tr
}

// BulkActionPosition sets the position of bulk actions in the table
func (tr *TableDefinition[T]) BulkActionPosition(position config.BulkActionsPosition) *TableDefinition[T] {
	tools.SetFieldValue(&tr.BulkActionPositionStr, position)
	return tr
}

// BulkActionPositionFn is a callback alias for BulkActionPosition
func (tr *TableDefinition[T]) BulkActionPositionFn(fn func(ctx *ctxDriver.Column) config.BulkActionsPosition) *TableDefinition[T] {
	tools.SetFieldValue(&tr.BulkActionPositionStr, fn)
	return tr
}

// ActiveFilterPosition sets the position of the active filters on the table
func (tr *TableDefinition[T]) ActiveFilterPosition(position config.ActiveFilterPosition) *TableDefinition[T] {
	tools.SetFieldValue(&tr.ActiveFilterPositionStr, position)
	return tr
}

// ActiveFilterPositionFn is a callback alias for ActiveFilterPosition
func (tr *TableDefinition[T]) ActiveFilterPositionFn(fn func(ctx *ctxDriver.Column) config.ActiveFilterPosition) *TableDefinition[T] {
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
func (tr *TableDefinition[T]) PollMs(ms int) *TableDefinition[T] {
	tools.SetFieldValue(&tr.PollMsInt, ms)
	return tr
}

// PollMsFn is a callback alias for PollMs
func (tr *TableDefinition[T]) PollMsFn(fn func(ctx *ctxDriver.Column) int) *TableDefinition[T] {
	tools.SetFieldValue(&tr.PollMsInt, fn)
	return tr
}

func (rt *TableDefinition[T]) GetBulkActions() []actions.IActionResolvable[T] {
	return rt.BulkActionsArr
}

func (rt *TableDefinition[T]) GetFilterList() []filter.ITableFilterResolvable[T] {
	return rt.FiltersMap.Values()
}

func (rt *TableDefinition[T]) GetDriver() tools.Resolvable[*ctxDriver.TableResolve, driver.IDriver[T]] {
	return rt.ModelDriver
}

func (rt *TableDefinition[T]) FEID(feID string) *TableDefinition[T] {
	rt.FEIDable.SetFEID(feID)
	return rt
}

// FEIDPrefix sets the table's front-end id to the given prefix plus a short
// random suffix (e.g. FEIDPrefix("events") -> "events-1a2b3c4d"). Use this when
// many tables should be refreshable as a group via SSE
// UpdateByFeIDPrefix("events") while still keeping unique DOM ids so they don't
// trip over each other — particularly when the same table is rendered multiple
// times (e.g. under the layout manager).
func (rt *TableDefinition[T]) FEIDPrefix(prefix string) *TableDefinition[T] {
	rt.FEIDable.SetFEIDPrefix(prefix)
	return rt
}

// FEIDFn sets a per-request hook that computes the table's front-end id. Use it
// when one table definition is rendered as several independently-scoped
// instances (e.g. derive the id from a request value). Returning "" falls back
// to the echoed "feid" param, a host context override, then the static FEID.
// See id.FEIDable.ResolveFEID for the full precedence.
func (rt *TableDefinition[T]) FEIDFn(fn func(ctx *context.Context) string) *TableDefinition[T] {
	rt.FEIDable.SetFEIDFn(fn)
	return rt
}

// Persist saves table state in the browser's local storage. A stable FEID is
// required so the same table can restore its state on a later visit.
func (rt *TableDefinition[T]) Persist() *TableDefinition[T] {
	tools.SetFieldValue(&rt.PersistBool, true)
	return rt
}

// PersistFn determines per request whether table state should be persisted.
func (rt *TableDefinition[T]) PersistFn(fn func(ctx *ctxDriver.Column) bool) *TableDefinition[T] {
	tools.SetFieldValue(&rt.PersistBool, fn)
	return rt
}

// LoadTableStateUsing opts into server-backed persistence and loads table state.
func (rt *TableDefinition[T]) LoadTableStateUsing(fn func(ctx *ctxDriver.Column, feID string) (*request.TableRequest, error)) *TableDefinition[T] {
	rt.LoadTableStateFn = fn
	return rt
}

// SaveTableStateUsing opts into server-backed persistence and saves table state.
func (rt *TableDefinition[T]) SaveTableStateUsing(fn func(ctx *ctxDriver.Column, feID string, state request.TableRequest) error) *TableDefinition[T] {
	rt.SaveTableStateFn = fn
	return rt
}

// OnTableRequest mutates the effective request before filters, columns, actions,
// and the model driver resolve against it.
func (rt *TableDefinition[T]) OnTableRequest(fn func(ctx *ctxDriver.Column, state request.TableRequest) request.TableRequest) *TableDefinition[T] {
	rt.OnTableRequestFn = fn
	return rt
}
