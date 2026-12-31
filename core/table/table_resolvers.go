package table

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	actions2 "github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/internal/format"
	"github.com/goiridium/iridium/core/iridium/id"
	"github.com/goiridium/iridium/core/logger"
	coreRoutes "github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/config"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/request"
	"github.com/goiridium/iridium/network/routes"
)

// cellRouteNames gives a column the names its inline edit route is documented
// to have (ctxdriver.Column.TableInlineUpdateRoute).
var cellRouteNames = strings.NewReplacer("{"+routes.TableColumnParam+"}", "{column}", "{"+routes.TableRowParam+"}", "{id}")

func RegisterTableResolvers[T core.Model]() {
	registerTableResolverOnce[*TableResolvable[T]](func() {
		registerTableResolvers[T]()
	})
}

func registerTableResolvers[T core.Model]() {
	registry.RegisterContextResolver[*TableResolvable[T], *TableConcrete[T], *ctxdriver.Column](
		resolvers.TableResolver, func(ctx *ctxdriver.Column, rt *TableResolvable[T]) (*TableConcrete[T], error) {
			return &TableConcrete[T]{
				Slug:                           rt.RootSlug,
				ColumnsMap:                     rt.ResolveColumns(ctx),
				HeaderActionsArr:               rt.ResolveHeaderActions(ctx),
				BulkActionsArr:                 rt.ResolveBulkActions(ctx),
				ActionsArr:                     rt.TableDefinition.ActionsArr,
				GroupedActions:                 rt.TableDefinition.GroupedAction,
				SortArr:                        rt.TableDefinition.Sort,
				MultiSortBool:                  rt.TableDefinition.MultiSortBool.Get(&ctx.Table),
				FiltersMap:                     rt.TableDefinition.ResolveFilters(ctx),
				PaginationPerPageArr:           rt.TableDefinition.PaginationPerPageArr.Get(&ctx.Table),
				PaginationStyleStr:             rt.TableDefinition.PaginationStyleStr.Get(&ctx.Table),
				InfiniteScrollBool:             rt.TableDefinition.InfiniteScrollBool.Get(&ctx.Table),
				InfiniteScrollingBottomBarBool: rt.TableDefinition.InfiniteScrollingBottomBarBool.Get(&ctx.Table),
				ClickURLStr:                    rt.TableDefinition.ClickURLStr,
				ClickRecordPageTarget:          rt.TableDefinition.ClickRecordPageTarget,
				ClickToSelectBool:              rt.TableDefinition.ClickToSelectBool.Get(&ctx.Table),
				RowClickActionResolvable:       rt.TableDefinition.RowClickActionResolvable,
				DoubleClickActionResolvable:    rt.TableDefinition.DoubleClickActionResolvable,
				BulkActionPositionStr:          rt.TableDefinition.BulkActionPositionStr.Get(&ctx.Table),
				ActiveFilterPositionStr:        rt.TableDefinition.ActiveFilterPositionStr.Get(&ctx.Table),
				GroupedActionPositionStr:       rt.TableDefinition.GroupedActionPositionStr.Get(&ctx.Table),
				DensityStr:                     rt.TableDefinition.DensityStr.Get(&ctx.Table),
				RightClickContextMenuBool:      rt.TableDefinition.RightClickContextMenuBool.Get(&ctx.Table),
				DragSelectRowsBool:             rt.TableDefinition.DragSelectRowsBool.Get(&ctx.Table),
				LiveBool:                       rt.TableDefinition.LiveBool.Get(&ctx.Table),
				LivePulseBool:                  rt.TableDefinition.LivePulseBool.Get(&ctx.Table),
				PollMsInt:                      rt.TableDefinition.PollMsInt.Get(&ctx.Table),
				SearchDebounceMsInt:            searchDebounceMs(rt.TableDefinition, ctx),
			}, nil
		},
	)

	registry.RegisterContextFactory[*TableResolvable[T], *ctxdriver.Column](
		resolvers.TableResolverList,
		func(w http.ResponseWriter, r *http.Request, _ *TableResolvable[T]) (*ctxdriver.Column, error) {
			tableRequest := request.NewTableRequest(r)
			return ctxdriver.NewColumnContext(r, w, tableRequest), nil
		},
	)

	// Resolve TableResolvable[T] -> TableInstance using the column context
	registry.RegisterContextResolver[*TableResolvable[T], *TableInstance, *ctxdriver.Column](
		resolvers.TableResolverList,
		func(ctx *ctxdriver.Column, v *TableResolvable[T]) (*TableInstance, error) {
			panelPath := ctx.PanelPath()
			resolved, err := v.resolveTableQuery(ctx)
			if err != nil {
				return &TableInstance{}, err
			}
			feID, d, concreteTable := resolved.feID, resolved.driver, resolved.table
			allColumns, visibleColumns := resolved.allColumns, resolved.visibleColumns
			resolvedTableSlug, err := coreRoutes.Resolve(concreteTable.Slug, ctx.Request)
			if err != nil {
				return &TableInstance{}, err
			}
			hasLeftGroupedActionsColumn := concreteTable.GroupedActions != nil &&
				concreteTable.GroupedActionPositionStr == config.GroupedActionsLeft
			hasRightRowActionsColumn := len(concreteTable.ActionsArr) > 0 ||
				(concreteTable.GroupedActions != nil && concreteTable.GroupedActionPositionStr != config.GroupedActionsLeft)
			refreshWindow := resolveInfiniteRefreshWindow(ctx.Request, ctx.TableRequest.Page, ctx.TableRequest.PerPage, concreteTable.InfiniteScrollBool)
			isRowRoute := strings.HasSuffix(ctx.Request.URL.Path, "/table/row")
			isLiveRefresh := isLiveRefreshRequest(ctx.Request)
			query := buildDriverQuery(refreshWindow.queryContext(ctx), concreteTable, visibleColumns)
			page, err := d.Query(ctx.Request.Context(), query)
			if err != nil {
				return &TableInstance{}, err
			}
			// A page past the end (rows removed since the client last rendered,
			// or a stale page restored from the URL / persisted state) falls back
			// to the last page with rows, and an infinite table's pages to the
			// last pages. A request that only loads more rows into an infinite
			// table stays empty: that tells the table where its rows end.
			loadsRows := concreteTable.InfiniteScrollBool && isRowRoute && !isLiveRefresh
			if lastPage := lastTablePage(page.Total, ctx.TableRequest.PerPage); !loadsRows && len(page.Models) == 0 &&
				refreshWindow.pastEnd(ctx.TableRequest.Page, lastPage) {
				if refreshWindow.Active {
					refreshWindow = refreshWindow.endingAt(lastPage, ctx.TableRequest.PerPage)
				} else {
					ctx.TableRequest.Page = lastPage
				}
				query = buildDriverQuery(refreshWindow.queryContext(ctx), concreteTable, visibleColumns)
				page, err = d.Query(ctx.Request.Context(), query)
				if err != nil {
					return &TableInstance{}, err
				}
			}
			// Rows added or removed above since the loaded ones came moved the
			// rest along: the rows asked for would repeat some, or leave some
			// out. The answer brings none, and the table loads its rows again.
			from, through, joins := refreshWindow.joinedRows(len(page.Models), func(i int) string {
				return core.GetID(&page.Models[i])
			})
			if !joins && ctx.Writer != nil {
				ctx.Writer.Header().Set(InfiniteMovedHeader, "true")
			}
			if through-from != len(page.Models) {
				joined := *page
				joined.Models = page.Models[from:through]
				page = &joined
			}
			loadedFromPage := refreshWindow.FromPage
			loadedThroughPage := refreshWindow.ThroughPage
			data, err := projectTableData(page, visibleColumns, ctx, d)
			if err != nil {
				return &TableInstance{}, err
			}
			if duplicateIDs := duplicateTableRowIDs(data.Rows); len(duplicateIDs) > 0 {
				logger.Warn(
					"table %q rendered rows with duplicate IDs %q; row IDs must be unique for selection, actions, and DOM updates to behave correctly",
					feID,
					duplicateIDs,
				)
			}
			if refreshWindow.Active {
				// The bounded query still represents the retained sequence of pages.
				// Keep its final page so the next infinite request starts after it.
				data.Page = int64(loadedThroughPage)
				data.Limit = ctx.TableRequest.PerPage
			}
			tableAttributes := v.TableDefinition.AttributesMap.Get(&ctx.Table)
			var infiniteRowAttributes templ.Attributes
			// The rows before the first one rendered, which an infinite table
			// counts its rows from.
			rowOffset := 0
			if concreteTable.InfiniteScrollBool {
				infiniteRowAttributes = v.TableDefinition.InfiniteRowAttributesMap.Get(&ctx.Table)
				rowOffset = refreshWindow.rowOffset(int(data.Page), ctx.TableRequest.PerPage)
				if !refreshWindow.Active {
					loadedFromPage = int(data.Page)
					loadedThroughPage = int(data.Page)
				}
				// The table sizes the rows it hasn't loaded from the total,
				// which can change between its requests.
				if isRowRoute && ctx.Writer != nil {
					ctx.Writer.Header().Set(InfiniteTotalHeader, strconv.FormatInt(data.Count, 10))
				}
			}

			// Take the result data and instantiate columns for rendering
			var rowInstances = make([]TableRowInstance, 0)
			for index, rowResult := range data.Rows {
				var columnInstances = make([]column.IColumnCell, 0)
				var concreteActions = make([]actions2.IActionConcrete, 0)

				// Resolve Columns. rowResult.Data is index-aligned with
				// visibleColumns (the same slice passed to ListQuery).
				for i, cellData := range rowResult.Data {
					if i >= len(visibleColumns) {
						break
					}
					tableCellContext := &ctxdriver.TableCell[T]{
						Column: ctx,
						Value:  cellText(cellData),
						Values: cellData,
						Model:  &rowResult.Model,
						Driver: d,
					}
					columnInstances = append(
						columnInstances,
						visibleColumns[i].Resolve(tableCellContext),
					)
				}

				tableRowActionContext := &ctxtable.TableRowAction[T]{
					Context:      ctxbase.NewContext(ctx.Request, ctx.Writer),
					Model:        &rowResult.Model,
					RowIndex:     index,
					TableRequest: ctx.TableRequest,
				}
				for _, a := range concreteTable.ActionsArr {
					if resolved := a.Copy().Resolve(tableRowActionContext); resolved != nil {
						concreteActions = append(concreteActions, resolved)
					}
				}

				// get Row Specific Values
				rowContext := &ctxdriver.TableRow[T]{
					Column: *ctx,
					Model:  &rowResult.Model,
				}

				var concreteGroupedActions *tableactions.RowGroupedActionsConcrete
				// TODO implement copy for actions
				if concreteTable.GroupedActions != nil {
					concreteGroupedActions = concreteTable.GroupedActions.Resolve(tableRowActionContext)
					if concreteGroupedActions != nil && !concreteGroupedActions.HasVisibleActions() {
						// A group with nothing to offer shows no trigger.
						concreteGroupedActions = nil
					}
				}

				// Resolve the optional row actions down to their
				// concrete attributes — these (hx-post / hx-confirm /
				// data-modal-url / etc.) drive the same machinery as a
				// regular action button.
				var rowClickAttrs templ.Attributes
				if concreteTable.RowClickActionResolvable != nil {
					resolved := concreteTable.RowClickActionResolvable.Copy().Resolve(tableRowActionContext)
					if resolved != nil && !resolved.GetButtonBlock().IsHidden() {
						rowClickAttrs = resolved.GetButtonBlock().AttributesMap
					}
				}
				var doubleClickAttrs templ.Attributes
				if concreteTable.DoubleClickActionResolvable != nil {
					resolved := concreteTable.DoubleClickActionResolvable.Copy().Resolve(tableRowActionContext)
					if resolved != nil && !resolved.GetButtonBlock().IsHidden() {
						doubleClickAttrs = resolved.GetButtonBlock().AttributesMap
					}
				}

				// Resolve consumer-supplied per-row <tr> attributes from the
				// model (TableDefinition.RowAttributes / RowAttributesFn). Nil
				// when unset; merged/spread by the row template.
				rowAttrs := v.TableDefinition.RowAttributesObj.Get(tableRowActionContext)

				// Resolve the consumer-supplied row background colour. When non-empty,
				// RowAttributesMerged automatically injects background-color +
				// contrasting text colour into the row's style.
				rowBgColor := v.TableDefinition.RowBackgroundColorObj.Get(tableRowActionContext)

				// Create row instance
				infinitePage := 0
				rowNumber := 0
				if concreteTable.InfiniteScrollBool {
					infinitePage = int(data.Page)
					if loadedThroughPage > 1 {
						infinitePage = loadedFromPage + index/ctx.TableRequest.PerPage
					}
					rowNumber = rowOffset + index + 1
				}
				clickURL := concreteTable.ClickURLStr.Get(rowContext)
				// A record without a key, such as a uuid key nothing filled
				// in, has no record page to link to.
				if concreteTable.ClickRecordPageTarget != nil && rowResult.ID != "" {
					clickURL, err = concreteTable.ClickRecordPageTarget.URL(
						ctx.Request,
						coreRoutes.Set(concreteTable.ClickRecordPageTarget.GetRecordParam(), rowResult.ID),
					)
					if err != nil {
						return &TableInstance{}, err
					}
					clickURL = strings.TrimRight(panelPath, "/") + "/" + strings.TrimLeft(clickURL, "/")
				}
				// A row click is an htmx request, and htmx runs a js: or
				// javascript: URL as script. A URL templ would refuse in an
				// href leaves the row unclickable instead.
				if templ.URL(clickURL) == templ.FailedSanitizationURL {
					clickURL = ""
				}

				tr := TableRowInstance{
					ID:                        rowResult.ID,
					TableFEID:                 feID,
					Model:                     rowResult.Model,
					Columns:                   columnInstances,
					Actions:                   concreteActions,
					GroupedActions:            concreteGroupedActions,
					GroupedActionPositionStr:  concreteTable.GroupedActionPositionStr,
					RightClickContextMenuBool: concreteTable.RightClickContextMenuBool,
					RenderLeftActionColumn:    hasLeftGroupedActionsColumn,
					RenderRightActionColumn:   hasRightRowActionsColumn,
					IsSelectable:              concreteTable.rowsAreSelectable(),
					ClickToSelect:             concreteTable.ClickToSelectBool,
					ClickURL:                  clickURL,
					RowClickAttributes:        rowClickAttrs,
					DoubleClickAttributes:     doubleClickAttrs,
					RowAttributes:             rowAttrs,
					RowBackgroundColor:        rowBgColor,
					InfinitePage:              infinitePage,
					RowNumber:                 rowNumber,
				}
				rowInstances = append(rowInstances, tr)
			}

			viewHooks := v.TableDefinition.resolveViewHooks(ctx)
			tableFooter := NewTableFooterConcrete(ctx.GetRequest().Context(), &ctx.TableRequest, data.Count, concreteTable.PaginationPerPageArr, concreteTable.PaginationStyleStr)
			tableFooter.ViewHooks = viewHooks
			tableFooter.TableFEID = feID

			return &TableInstance{
				Title:             v.TableDefinition.TitleStr.Get(&ctx.Table),
				TitleIcon:         v.TableDefinition.TitleIconObj.Get(&ctx.Table),
				TitleDescription:  v.TableDefinition.TitleDescriptionStr.Get(&ctx.Table),
				FEIDable:          id.StaticFEIDable(feID),
				BaseSlug:          resolvedTableSlug,
				PaginationPerPage: concreteTable.PaginationPerPageArr,
				// Reordered (all) columns so the header renders in the user's
				// chosen order, matching the reordered row cells. The popover
				// still gets the full set via this same slice.
				Columns:                       columnHeaders(allColumns),
				HeaderActions:                 concreteTable.HeaderActionsArr,
				BulkActions:                   concreteTable.BulkActionsArr,
				Filters:                       filterViews(concreteTable.FiltersMap.Values()),
				IsInfinitelyScrolling:         concreteTable.InfiniteScrollBool,
				HasInfiniteScrollingBottomBar: concreteTable.InfiniteScrollingBottomBarBool,
				HasLeftGroupedActionsColumn:   hasLeftGroupedActionsColumn,
				HasRightRowActionsColumn:      hasRightRowActionsColumn,
				LoadedThroughPage:             loadedThroughPage,
				LoadedFromPage:                loadedFromPage,
				TotalRecords:                  data.Count,
				InfiniteRowAttributes:         infiniteRowAttributes,
				IsRowsOnlyRefresh:             isRowRoute,
				IsLiveRefresh:                 isLiveRefresh,
				TableRowInstances:             rowInstances,
				TableFooter:                   *tableFooter,
				Searchable:                    concreteTable.HasOneSearchableField(),
				BulkActionPositionStr:         concreteTable.BulkActionPositionStr,
				ActiveFilterPositionStr:       concreteTable.ActiveFilterPositionStr,
				GroupedActionPositionStr:      concreteTable.GroupedActionPositionStr,
				Density:                       concreteTable.DensityStr,
				ClickToSelect:                 concreteTable.ClickToSelectBool,
				DragSelectRows:                concreteTable.DragSelectRowsBool,
				ShowSortLabels:                v.TableDefinition.ShowSortLabelsBool.Get(&ctx.Table),
				MultiSort:                     concreteTable.MultiSortBool,
				IsLive:                        concreteTable.LiveBool,
				HideLivePulse:                 !concreteTable.LivePulseBool,
				PollMs:                        concreteTable.PollMsInt,
				TableContentURL:               panelPath + resolvedTableSlug + "/table/data",
				SearchDebounceMs:              concreteTable.SearchDebounceMsInt,
				EmptyMessage:                  v.TableDefinition.EmptyMessageStr.Get(&ctx.Table),
				Attributes:                    tableAttributes,
				Reorderable:                   v.TableDefinition.ReorderableBool.Get(&ctx.Table),
				HiddenColumnKeys:              hiddenKeysSlice(resolved.hiddenKeys),
				TableRequest:                  ctx.TableRequest,
				PersistClientState:            usesClientTablePersistence(v.TableDefinition, ctx),
				ViewHooks:                     viewHooks,
			}, nil
		},
	)
}

// tableQuery is what a request asks of a table: the driver to ask, and the
// table and its columns as they resolve for that request.
type tableQuery[T core.Model] struct {
	feID           string
	driver         driver.IDriver[T]
	table          *TableConcrete[T]
	allColumns     []column.IColumnConcrete[T]
	hiddenKeys     map[string]bool
	visibleColumns []column.IColumnConcrete[T]
}

// resolveTableQuery resolves what ctx's request asks of the table. Everything
// that reads the table's records for a request starts here, so no two can
// disagree about which records match.
func (rt *TableResolvable[T]) resolveTableQuery(ctx *ctxdriver.Column) (*tableQuery[T], error) {
	// Re-parse the request scoped to THIS table's FE id. On the initial
	// page load the browser URL carries each table's filters/search/sort
	// under a per-table namespace ("{feID}_search", "{feID}_filter[..]"),
	// so the un-namespaced ctx.TableRequest built by the context factory
	// misses them. NewTableRequestForTable reads the namespaced keys (and
	// falls back to un-namespaced for the data route), so the first render
	// applies the same state the client hydrates from the URL.
	// The effective FEID may be overridden per render (e.g. the layout
	// manager renders one definition many times). Resolve it once and use
	// it both for namespaced request parsing and for the rendered
	// instance's id so every consumer agrees on the same value.
	feID := rt.TableDefinition.FEIDable.ResolveFEID(&ctx.Context)
	ctx.TableFEID = feID
	inlineRoute, err := coreRoutes.ResolvePartial(rt.InlineUpdateSlug, ctx.Request)
	if err != nil {
		return nil, err
	}
	// The page's own values are filled in, so what is left is the cell's.
	ctx.TableInlineUpdateRoute = ctx.PanelPath() + cellRouteNames.Replace(inlineRoute)
	applyTableRequestLifecycle(ctx, rt.TableDefinition, feID)

	// FIRST PASS — inject filter defaults into ctx.TableRequest BEFORE
	// resolving anything else. On the initial render each filter's
	// configured default (default tab key, single default, required
	// default) is applied to the request so the very first paint already
	// reflects it: filtered data, active chips, tab highlight, AND every
	// callback that reads the filter state — header / bulk / row action
	// visibility (HiddenFn), the data query, etc.
	//
	// Filter defaults are request-independent, so we resolve the filters
	// on their own here purely to discover them. The SECOND PASS below
	// (the full table resolve) then runs every callback against this
	// defaulted request. A callback run before the defaults are in would
	// see an un-defaulted request on the first load: a RowAction whose
	// HiddenFn checks the default filter would only appear after a later
	// client request put the default into the URL.
	//
	// Scoped to the base render and deliberately NOT done on the data/row
	// refresh routes: those are client-authoritative (the URL / Alpine
	// store carries the live filter state), so injecting defaults there
	// would resurrect a filter the user just cleared.
	if !isTableRefreshRequest(ctx.Request) {
		applyFilterDefaults(ctx, rt.TableDefinition.ResolveFilters(ctx).Values())
	}

	// Resolve the driver only after the request lifecycle and the filter
	// defaults, so a DriverFn reading a filter (a date picking which day
	// to load) sees the same effective state as the rest of the table.
	d, err := rt.TableDefinition.ModelDriver.Resolve(&ctxdriver.TableResolve{
		Context:      ctx.Context,
		TableRequest: ctx.TableRequest,
	})
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, errors.New("table requires a driver: pass one to table.New/Table, call .Driver(...), or configure .DriverFn(...) to return a driver")
	}

	// SECOND PASS — resolve the full concrete table against the
	// (now possibly defaulted) request so all filter/action callbacks
	// observe the defaulted state.
	concreteTable := *rt.Resolve(ctx)

	// Column order and visibility are resolved server-side. Columns are
	// reordered to the user's preference first; hidden columns are then
	// neither queried nor rendered.
	allColumns := reorderColumns(concreteTable.GetColumnList(), ctx.TableRequest.ColumnOrder)
	hiddenKeys := resolveHiddenColumns(ctx.TableRequest, allColumns)
	visibleColumns := make([]column.IColumnConcrete[T], 0, len(allColumns))
	for _, c := range allColumns {
		if !hiddenKeys[c.GetKey()] {
			visibleColumns = append(visibleColumns, c)
		}
	}

	return &tableQuery[T]{
		feID:           feID,
		driver:         d,
		table:          &concreteTable,
		allColumns:     allColumns,
		hiddenKeys:     hiddenKeys,
		visibleColumns: visibleColumns,
	}, nil
}

// lastTablePage returns the last 1-based page for total rows, or 1 when empty.
func lastTablePage(total int64, perPage int) int {
	if perPage < 1 || total <= 0 {
		return 1
	}
	return int(min((total+int64(perPage)-1)/int64(perPage), int64(request.MaxPage)))
}

type tableQueryData[T core.Model] struct {
	Rows  []tableQueryRow[T]
	Count int64
	Page  int64
	Limit int
}

type tableQueryRow[T core.Model] struct {
	ID string
	// Data holds each column's values: one, or a list's items.
	Data  [][]string
	Model T
}

// cellText is a cell's value as text. A list's items are joined, without its
// blank ones.
func cellText(values []string) string {
	if len(values) == 1 {
		return values[0]
	}
	return format.JoinList(format.Labels{}.Shown(values))
}

func buildDriverQuery[T core.Model](ctx *ctxdriver.Column, table *TableConcrete[T], columns []column.IColumnConcrete[T]) driver.Query {
	fields := make([]driver.Field, 0, len(columns))
	searchFields := make([]string, 0, len(columns))
	sortable := make(map[string]struct{}, len(columns))
	for _, col := range columns {
		fields = append(fields, driver.Field{
			Name:         col.GetKey(),
			Relationship: col.GetRelationshipName(),
		})
		if col.IsSearchable() {
			searchFields = append(searchFields, col.GetKey())
		}
		if col.IsSortable() {
			sortable[col.GetKey()] = struct{}{}
		}
	}

	applied := make([]driver.Filter, 0, len(ctx.TableRequest.Filters))
	for _, requested := range ctx.TableRequest.Filters {
		resolved, exists := table.FiltersMap.Get(requested.Name)
		if !exists {
			continue
		}
		values := requested.GetAll()
		// A text filter matches what was typed without the spaces around it.
		if normalized, ok := any(resolved).(filters.INormalizedValues); ok {
			if values = normalizeFilterValues(normalized, values); len(values) == 0 {
				continue
			}
		}
		// A select or tab filter passes on only the options it offers this
		// request. A disabled filter's values are the server's own.
		if offered, ok := any(resolved).(filters.IOfferedValues); ok && !isDisabledFilter(resolved) {
			values = slices.DeleteFunc(values, func(value string) bool { return !offered.Offers(value) })
			if len(values) == 0 {
				continue
			}
		}
		applied = append(applied, driver.Filter{
			Name:   requested.Name,
			Values: values,
		})
	}

	sorts := make([]driver.Sort, 0, len(ctx.TableRequest.Sort))
	for _, requested := range ctx.TableRequest.Sort {
		if _, exists := sortable[requested.Column]; !exists {
			continue
		}
		direction := driver.Direction(requested.Direction.String())
		if direction != driver.Ascending && direction != driver.Descending {
			continue
		}
		sorts = append(sorts, driver.Sort{
			Field:     requested.Column,
			Direction: direction,
		})
	}
	if !table.MultiSortBool && len(sorts) > 1 {
		sorts = sorts[:1]
	}
	if len(sorts) == 0 {
		// The table's own default, set in code: it may name any field.
		for _, s := range table.SortArr {
			if direction := driver.Direction(s.Direction.String()); direction == driver.Ascending || direction == driver.Descending {
				sorts = append(sorts, driver.Sort{Field: s.Column, Direction: direction})
			}
		}
	}

	offset, limit := ctx.PaginationBounds()
	return driver.Query{
		Fields:  fields,
		Filters: applied,
		Search: driver.Search{
			Value:  ctx.TableRequest.Search,
			Fields: searchFields,
		},
		Sorts:  sorts,
		Offset: offset,
		Limit:  limit,
	}
}

func projectTableData[T core.Model](
	page *driver.Page[T],
	columns []column.IColumnConcrete[T],
	ctx *ctxdriver.Column,
	modelDriver driver.IDriver[T],
) (*tableQueryData[T], error) {
	rows := make([]tableQueryRow[T], 0, len(page.Models))
	for i := range page.Models {
		model := page.Models[i]
		values, err := form.ParseTypeToValues(ctxbase.RequestContext(ctx), &model)
		if err != nil {
			return nil, err
		}

		rowData := make([][]string, 0, len(columns))
		for _, col := range columns {
			cellValues := values[col.GetKey()]
			if state := col.GetStateCallback(); state != nil {
				cellContext := &ctxdriver.TableCell[T]{
					Column: ctx,
					Model:  &model,
					Value:  cellText(cellValues),
					Values: cellValues,
					Driver: modelDriver,
				}
				cellValues = []string{state(cellContext.Value, cellContext)}
			}
			rowData = append(rowData, cellValues)
		}

		rows = append(rows, tableQueryRow[T]{
			ID:    core.GetID(&model),
			Data:  rowData,
			Model: model,
		})
	}

	return &tableQueryData[T]{
		Rows:  rows,
		Count: page.Total,
		Page:  int64(ctx.TableRequest.Page),
		Limit: ctx.TableRequest.PerPage,
	}, nil
}

func duplicateTableRowIDs[T core.Model](rows []tableQueryRow[T]) []string {
	seen := make(map[string]struct{}, len(rows))
	duplicates := make(map[string]struct{})
	result := make([]string, 0)
	for _, row := range rows {
		if _, exists := seen[row.ID]; !exists {
			seen[row.ID] = struct{}{}
			continue
		}
		if _, alreadyReported := duplicates[row.ID]; alreadyReported {
			continue
		}
		duplicates[row.ID] = struct{}{}
		result = append(result, row.ID)
	}
	return result
}

type infiniteRefreshWindow struct {
	Active      bool
	FromPage    int
	ThroughPage int
	Offset      int
	Limit       int
	// RowBefore and RowAfter are the IDs of the loaded rows right before the
	// window and right after it, for a request that adds the window's rows to
	// the loaded ones (see joinedRows).
	RowBefore string
	RowAfter  string
}

// InfiniteTotalHeader carries the number of rows in an infinite table's whole
// result on the responses that load its rows.
const InfiniteTotalHeader = "X-Iridium-Table-Total"

// InfiniteMovedHeader says, as "true", why an answer to a request for more of
// an infinite table's rows brings none: the rows next to the loaded ones have
// moved since those came.
const InfiniteMovedHeader = "X-Iridium-Table-Moved"

// queryContext is ctx with the window's range when the window is active, and
// with the loaded rows it has to join.
func (w infiniteRefreshWindow) queryContext(ctx *ctxdriver.Column) *ctxdriver.Column {
	if !w.Active {
		return ctx
	}
	offset, limit := w.Offset, w.Limit
	if w.RowBefore != "" {
		offset--
		limit++
	}
	if w.RowAfter != "" {
		limit++
	}
	windowed := *ctx
	windowed.PaginationWindow = &ctxdriver.PaginationWindow{Offset: offset, Limit: limit}
	return &windowed
}

// joinedRows picks the window's own rows from the count rows its query found:
// those from from up to through, without the loaded rows next to them. It
// reports false when a loaded row is no longer where the table has it. id
// returns the ID of a row the query found.
func (w infiniteRefreshWindow) joinedRows(count int, id func(int) string) (from, through int, joins bool) {
	through = count
	if w.RowBefore != "" {
		if count == 0 || id(0) != w.RowBefore {
			return 0, 0, false
		}
		from = 1
	}
	if w.RowAfter != "" {
		if count-from != w.Limit+1 || id(count-1) != w.RowAfter {
			return 0, 0, false
		}
		through = count - 1
	}
	return from, through, true
}

// pastEnd reports whether the window, or the page without one, starts after
// lastPage.
func (w infiniteRefreshWindow) pastEnd(page, lastPage int) bool {
	if w.Active {
		return w.FromPage > lastPage
	}
	return page > lastPage
}

// endingAt moves the window to end at lastPage, keeping its number of pages.
func (w infiniteRefreshWindow) endingAt(lastPage, perPage int) infiniteRefreshWindow {
	pages := w.ThroughPage - w.FromPage + 1
	from := max(1, lastPage-pages+1)
	return infiniteRefreshWindow{
		Active:      true,
		FromPage:    from,
		ThroughPage: lastPage,
		Offset:      (from - 1) * perPage,
		Limit:       (lastPage - from + 1) * perPage,
	}
}

// rowOffset is the number of rows before the first one rendered.
func (w infiniteRefreshWindow) rowOffset(page, perPage int) int {
	if w.Active {
		return w.Offset
	}
	return max(0, page-1) * perPage
}

// infiniteInitialRows is the minimum number of rows rendered when an infinite
// table loads from the top. The client sizes the table to at most 10 rows and
// prefetches 320px ahead of the trigger row, so a single page of 10 would put
// the trigger in range and immediately fetch page two. Rendering whole pages
// past that point keeps a fresh load to one request.
const infiniteInitialRows = 30

// infiniteWindowMaxPages mirrors the client's retained page limit
// (infiniteWindowMaxPages in table.js); the initial window never exceeds it.
const infiniteWindowMaxPages = 10

// resolveInfiniteRefreshWindow returns the bounded page range retained by the
// client. Its row limit is fixed even when the absolute page numbers are high.
func resolveInfiniteRefreshWindow(r *http.Request, page int, perPage int, infinite bool) infiniteRefreshWindow {
	window := infiniteRefreshWindow{FromPage: 1, ThroughPage: 1}
	path := r.URL.Path
	isRowRoute := strings.HasSuffix(path, "/table/row")
	isRefreshRoute := strings.HasSuffix(path, "/table/data") || isRowRoute
	if !infinite || perPage < 1 {
		return window
	}

	throughPage, err := strconv.Atoi(r.URL.Query().Get("loaded_through_page"))
	if !isRefreshRoute || err != nil || throughPage < 1 {
		// Row appends fetch exactly the requested page. Every other render of
		// the first page starts the client's retained window.
		if isRowRoute || page > 1 {
			return window
		}
		initialPages := min(infiniteWindowMaxPages, max(1, (infiniteInitialRows+perPage-1)/perPage))
		if initialPages == 1 {
			return window
		}
		return infiniteRefreshWindow{
			Active:      true,
			FromPage:    1,
			ThroughPage: initialPages,
			Offset:      0,
			Limit:       initialPages * perPage,
		}
	}
	maxInt := int(^uint(0) >> 1)
	throughPage = min(throughPage, maxInt/perPage)

	fromPage, err := strconv.Atoi(r.URL.Query().Get("loaded_from_page"))
	if err != nil || fromPage < 1 {
		fromPage = 1
	}
	fromPage = min(fromPage, throughPage)

	// At least two pages, so a reader between two pages of the largest size
	// has both.
	maxPages := max(2, request.MaxPerPage/perPage)
	if throughPage-fromPage+1 > maxPages {
		fromPage = throughPage - maxPages + 1
	}

	window = infiniteRefreshWindow{
		Active:      true,
		FromPage:    fromPage,
		ThroughPage: throughPage,
		Offset:      (fromPage - 1) * perPage,
		Limit:       (throughPage - fromPage + 1) * perPage,
	}
	if isRowRoute && !isLiveRefreshRequest(r) {
		// Pages that start the result join no row before them.
		if window.Offset > 0 {
			window.RowBefore = r.URL.Query().Get("row_before")
		}
		window.RowAfter = r.URL.Query().Get("row_after")
	}
	return window
}

// isTableRefreshRequest reports whether the request targets one of the
// client-authoritative routes (the data, row and selection endpoints). Those
// routes carry the live filter state from the client, so server-side default
// injection must be skipped for them — otherwise a filter the user just cleared
// would be silently re-applied. Only the base table render gets defaults
// injected.
func isTableRefreshRequest(r *http.Request) bool {
	path := r.URL.Path
	return strings.HasSuffix(path, "/table/data") || strings.HasSuffix(path, "/table/row") || isSelectionRequest(r)
}

// isSelectionRequest reports whether the request asks for the records that
// match what a table shows (HandleTableSelection).
func isSelectionRequest(r *http.Request) bool {
	return strings.HasSuffix(r.URL.Path, "/table/selection")
}

// isLiveRefreshRequest reports whether the request is a live table's own, for
// fresh rows of what it already shows.
func isLiveRefreshRequest(r *http.Request) bool {
	return strings.HasSuffix(r.URL.Path, "/table/row") && r.URL.Query().Get("live_refresh") == "true"
}

// filterDefaulter is the optional capability used to discover a filter's
// configured single default value. Tab filters expose the default tab key;
// option/field filters expose a single default value. These methods are all
// already part of the concrete filter types — we assert against them
// structurally so no filter has to opt in explicitly.
type tabDefaulter interface{ GetDefaultTabKey() string }
type singleDefaulter interface{ GetSingleDefaultValue() string }

// filterDefaultValue returns the value a filter should fall back to on the
// initial render, or "" when the filter has no default. Required filters take
// precedence (their default must always be applied), then tab defaults, then a
// plain single default value.
func filterDefaultValue(f filters.ITableFilterView) string {
	if rd, ok := any(f).(filters.IRequiredFilter); ok && rd.IsFilterRequired() {
		if v := rd.GetRequiredDefault(); v != "" {
			return v
		}
	}
	if td, ok := any(f).(tabDefaulter); ok {
		if v := td.GetDefaultTabKey(); v != "" {
			return v
		}
	}
	if sd, ok := any(f).(singleDefaulter); ok {
		if v := sd.GetSingleDefaultValue(); v != "" {
			return v
		}
	}
	return ""
}

// filterDefaultValues returns every value a filter applies by default: a
// multiple filter's DefaultValueArr whole, otherwise its single default
// (required, tab or first default value), or none.
func filterDefaultValues(f filters.ITableFilterView) []string {
	if d, ok := any(f).(interface{ GetDefaultValue() []string }); ok {
		values := make([]string, 0, len(d.GetDefaultValue()))
		for _, v := range d.GetDefaultValue() {
			if v != "" {
				values = append(values, v)
			}
		}
		if len(values) > 1 {
			return values
		}
	}
	if v := filterDefaultValue(f); v != "" {
		return []string{v}
	}
	return nil
}

// isMultipleFilter reports whether a filter takes several values, which the
// client holds as a list.
func isMultipleFilter(f filters.ITableFilterView) bool {
	multiple, ok := any(f).(interface{ IsMultiple() bool })
	return ok && multiple.IsMultiple()
}

// applyFilterDefaults injects each filter's configured default into the
// request when the request has no value for that filter. An empty value is no
// value: the request parser drops filter[X]= (and an empty list), and the
// client leaves empty filters out of the URL, so a filter the user cleared
// gets its default back on a reload or from a shared link.
func applyFilterDefaults[T core.Model](ctx *ctxdriver.Column, filters []filters.ITableFilter[T]) {
	present := make(map[string]bool, len(ctx.TableRequest.Filters))
	for _, f := range ctx.TableRequest.Filters {
		present[f.Name] = true
	}

	for _, f := range filters {
		key := f.GetKey()
		if present[key] {
			continue
		}
		values := filterDefaultValues(f)
		if len(values) == 0 {
			continue
		}
		ctx.TableRequest.Filters = append(ctx.TableRequest.Filters, request.TableFilter{
			Name:     key,
			Values:   values,
			Multiple: len(values) > 1 || isMultipleFilter(f),
		})
		present[key] = true
	}
}

// func (rt *TableResolvable[M]) resolveBulkActions(c *driver.Column) *collections.OrderedMap[string, actions.IActionConcrete] {
// 	var actions = collections.NewOrderedMap[string, actions.IActionConcrete]()
// 	for _, a := range rt.BulkActionsArr {
// 		resolvedAction := bootstrap.ResolveConcreteWithRequest()
// 		actions.Set(a.GetName(), a.Resolve(c.Writer, c.Request))
// 	}
// 	return actions
// }

func (rt *TableResolvable[M]) resolveActions(c *ctxdriver.Column) *collections.OrderedMap[string, actions2.IActionConcrete] {
	var actions = collections.NewOrderedMap[string, actions2.IActionConcrete]()
	for _, a := range rt.TableDefinition.ActionsArr {
		actions.Set(a.GetName(), a.ResolveRaw(c.Writer, c.Request))
	}
	return actions
}

func (rt *TableResolvable[T]) ResolveColumns(ctx *ctxdriver.Column) *collections.OrderedMap[string, column.IColumnConcrete[T]] {
	var columns = collections.NewOrderedMap[string, column.IColumnConcrete[T]]()
	for _, pair := range rt.TableDefinition.ColumnsMap.Items() {
		if pair.Value.ShouldHide(ctx) {
			continue
		}
		resolved := pair.Value.Resolve(ctx)
		if tools.NoConcrete(resolved) {
			// Its resolver failed, which fails the request: go on without it.
			tools.ResolverFailed(ctx, "column "+pair.Key)
			continue
		}
		columns.Set(pair.Key, resolved)
	}
	return columns
}

func (rt *TableResolvable[T]) ResolveBulkActions(ctx *ctxdriver.Column) []actions2.IActionConcrete {
	visibleActions := make([]actions2.IActionConcrete, 0, len(rt.TableDefinition.BulkActionsArr))
	bulkActionCtx := &ctxtable.Table[T]{
		Context:      ctx.Context,
		TableRequest: ctx.TableRequest,
	}
	for _, a := range rt.TableDefinition.BulkActionsArr {
		resolved := a.Resolve(bulkActionCtx)
		if resolved == nil || resolved.GetButtonBlock().IsHidden() {
			continue
		}
		visibleActions = append(visibleActions, resolved)
	}
	return visibleActions
}

func (rt *TableResolvable[T]) ResolveHeaderActions(ctx *ctxdriver.Column) []actions2.IActionConcrete {
	var actions = make([]actions2.IActionConcrete, 0)
	headerActionCtx := &ctxtable.Table[T]{
		Context:      ctx.Context,
		TableRequest: ctx.TableRequest,
	}
	for _, a := range rt.TableDefinition.HeaderActionsArr {
		if resolved := a.Resolve(headerActionCtx); resolved != nil {
			actions = append(actions, resolved)
		}
	}
	return actions
}

// resolveHiddenColumns determines which column keys should be hidden for this
// request. When the client sent an explicit hidden-columns parameter that is
// authoritative (only toggleable columns may be hidden); otherwise each
// column's IsHiddenByDefault() default applies. Returns a set keyed by column
// key for O(1) lookups.
func resolveHiddenColumns[T core.Model](req request.TableRequest, columns []column.IColumnConcrete[T]) map[string]bool {
	hidden := make(map[string]bool)

	if req.HiddenColumnsSet {
		// Client selection is authoritative. Honour it only for toggleable
		// columns so a stale/forged key can't hide a column the table never
		// allowed to be toggled.
		toggleable := make(map[string]bool, len(columns))
		for _, c := range columns {
			if c.IsToggleable() {
				toggleable[c.GetKey()] = true
			}
		}
		for _, key := range req.HiddenColumns {
			if toggleable[key] {
				hidden[key] = true
			}
		}
		return hidden
	}

	// No explicit selection: fall back to per-column defaults.
	for _, c := range columns {
		if c.IsHiddenByDefault() {
			hidden[c.GetKey()] = true
		}
	}
	return hidden
}

// hiddenKeysSlice flattens a hidden-column set into a slice for the
// TableInstance (used by IsColumnVisible during rendering).
func hiddenKeysSlice(hidden map[string]bool) []string {
	keys := make([]string, 0, len(hidden))
	for k := range hidden {
		keys = append(keys, k)
	}
	return keys
}

// reorderColumns returns the columns arranged to match the user's preferred
// order (a list of column keys). Keys present in order are emitted first in
// that order; any columns not mentioned keep their original relative order and
// follow. Unknown keys in order are ignored. With an empty order the original
// slice is returned unchanged.
func reorderColumns[T core.Model](columns []column.IColumnConcrete[T], order []string) []column.IColumnConcrete[T] {
	if len(order) == 0 {
		return columns
	}

	byKey := make(map[string]column.IColumnConcrete[T], len(columns))
	for _, c := range columns {
		byKey[c.GetKey()] = c
	}

	out := make([]column.IColumnConcrete[T], 0, len(columns))
	placed := make(map[string]bool, len(columns))
	for _, key := range order {
		if c, ok := byKey[key]; ok && !placed[key] {
			out = append(out, c)
			placed[key] = true
		}
	}
	// Append any columns the order didn't mention, preserving original order.
	for _, c := range columns {
		if !placed[c.GetKey()] {
			out = append(out, c)
		}
	}
	return out
}

// searchDebounceMs is the table's own search debounce, or else the
// InputDebounceMs of the app whose request resolves the table.
func searchDebounceMs[T core.Model](definition *TableDefinition[T], ctx *ctxdriver.Column) int {
	if definition.SearchDebounceMsInt.IsSet() {
		return definition.SearchDebounceMsInt.Get(&ctx.Table)
	}
	return int(ctxbase.ConfigFor(ctx).GetInputDebounceMs())
}

// columnHeaders returns columns as the table's views read them.
func columnHeaders[T core.Model](columns []column.IColumnConcrete[T]) []column.IColumnHeader {
	headers := make([]column.IColumnHeader, len(columns))
	for i, c := range columns {
		headers[i] = c
	}
	return headers
}

// filterViews returns filters as the table's views read them.
func filterViews[T core.Model](list []filters.ITableFilter[T]) []filters.ITableFilterView {
	views := make([]filters.ITableFilterView, len(list))
	for i, f := range list {
		views[i] = f
	}
	return views
}
