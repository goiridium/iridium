package table

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/iridium/id"
	coretable "github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
)

func renderTableComponent(t *testing.T, component templ.Component) string {
	t.Helper()
	var output bytes.Buffer
	if err := component.Render(context.Background(), &output); err != nil {
		t.Fatalf("render component: %v", err)
	}
	return output.String()
}

func TestLiveRefreshMarkupKeepsStableTargets(t *testing.T) {
	instance := &coretable.TableInstance{
		FEIDable:              id.StaticFEIDable("events"),
		IsInfinitelyScrolling: true,
	}
	table := NewTable(instance)

	body := renderTableComponent(t, table.TableBody())
	if !strings.Contains(body, `id="table-body-events"`) {
		t.Fatalf("expected stable tbody target, got %s", body)
	}
	content := renderTableComponent(t, table.TableContent())
	if strings.Contains(content, `hx-ext=`) {
		t.Fatalf("htmx 4 extensions must not use hx-ext, got %s", content)
	}
	if !strings.Contains(content, `class="ir-table-infinite-loading"`) || !strings.Contains(content, `Loading rows…`) {
		t.Fatalf("expected overlay loading status, got %s", content)
	}
	if !strings.Contains(content, `x-show="infiniteRequestInFlight && loading"`) {
		t.Fatalf("expected loading status to require an active infinite-row request, got %s", content)
	}
	if strings.Contains(body, `Loading more`) || strings.Contains(body, `x-show="loading"`) {
		t.Fatalf("expected loading status outside tbody so it cannot change table height, got %s", body)
	}

	instance.IsLiveRefresh = true
	response := renderTableComponent(t, table.RowsResponse())
	if !strings.HasPrefix(response, `<tbody id="table-body-events"`) {
		t.Fatalf("expected live response to outerMorph the tbody root, got %s", response)
	}

	footer := renderTableComponent(t, table.InfiniteScrollingBottomBar(true))
	if !strings.Contains(footer, `id="table-footer-events"`) || !strings.Contains(footer, `hx-swap-oob="outerHTML"`) {
		t.Fatalf("expected OOB footer target, got %s", footer)
	}
}

func TestPaginatedRefreshKeepsRowsMountedDuringLoading(t *testing.T) {
	instance := &coretable.TableInstance{FEIDable: id.StaticFEIDable("events")}
	content := renderTableComponent(t, NewTable(instance).TableContent())

	if strings.Contains(content, `x-if="shouldShowSkeleton"`) {
		t.Fatalf("expected paginated loading to keep the current body mounted, got %s", content)
	}
	if !strings.Contains(content, `id="table-body-events"`) {
		t.Fatalf("expected paginated content to include the stable table body, got %s", content)
	}
	overlay := strings.Index(content, `class="ir-table-loading-overlay"`)
	tableEnd := strings.Index(content, "</table>")
	if overlay < 0 || tableEnd < 0 || overlay < tableEnd {
		t.Fatalf("expected the loading indicator to be an overlay outside the table body, got %s", content)
	}
	if !strings.Contains(content, `x-show="shouldShowSkeleton"`) ||
		!strings.Contains(content, `role="status"`) {
		t.Fatalf("expected a delayed loading status overlay, got %s", content)
	}
}

func TestTopBarRendersLiveUpdateToggle(t *testing.T) {
	instance := &coretable.TableInstance{
		FEIDable: id.StaticFEIDable("events"),
		IsLive:   true,
		ViewHooks: map[coretable.TableViewHook][]templ.Component{
			coretable.HookToolbarEnd: {templ.Raw(`<span data-hook="toolbar"></span>`)},
		},
	}
	markup := renderTableComponent(t, NewTable(instance).TopBar())

	if !strings.Contains(markup, `class="ir-table-live-update-toggle"`) {
		t.Fatalf("expected live update toggle, got %s", markup)
	}
	if !strings.Contains(markup, `@click="toggleLiveUpdates"`) {
		t.Fatalf("expected toggle click handler, got %s", markup)
	}
}

// A live table whose top bar would hold only the pause toggle rendered a
// full-height top bar around a lone dot. The toggle goes in the title header
// when there is one, and otherwise at the start of the footer.
func TestLiveToggleAloneLeavesNoTopBar(t *testing.T) {
	toggle := `class="ir-table-live-update-toggle"`

	titled := &coretable.TableInstance{FEIDable: id.StaticFEIDable("events"), IsLive: true, Title: "Benches"}
	if markup := renderTableComponent(t, NewTable(titled).TopBar()); strings.Contains(markup, `class="ir-table-topbar"`) {
		t.Fatalf("a top bar holding only the live toggle was rendered: %s", markup)
	}
	if markup := renderTableComponent(t, NewTable(titled).TitleHeader()); !strings.Contains(markup, toggle) {
		t.Fatalf("expected the live toggle in the title header, got %s", markup)
	}
	if markup := renderTableComponent(t, NewTableFooter(NewTable(titled).footer()).Component()); strings.Contains(markup, toggle) {
		t.Fatalf("the live toggle is in both the title header and the footer: %s", markup)
	}

	untitled := &coretable.TableInstance{FEIDable: id.StaticFEIDable("events"), IsLive: true, TotalRecords: 3, TableFooter: coretable.TableFooterConcrete{LeftText: "3"}}
	if markup := renderTableComponent(t, NewTable(untitled).TopBar()); strings.Contains(markup, `class="ir-table-topbar"`) {
		t.Fatalf("a top bar holding only the live toggle was rendered: %s", markup)
	}
	markup := renderTableComponent(t, NewTableFooter(NewTable(untitled).footer()).Component())
	if !strings.Contains(markup, toggle) {
		t.Fatalf("expected the live toggle in the footer, got %s", markup)
	}
	if strings.Index(markup, toggle) > strings.Index(markup, "Records:") {
		t.Fatalf("expected the live toggle before the record total, got %s", markup)
	}
}

func TestTopBarOmitsLiveUpdateToggleByDefault(t *testing.T) {
	instance := &coretable.TableInstance{FEIDable: id.StaticFEIDable("events")}
	markup := renderTableComponent(t, NewTable(instance).TopBar())

	if strings.Contains(markup, `class="ir-table-live-update-toggle"`) {
		t.Fatalf("expected live update toggle to be opt-in, got %s", markup)
	}
}

func TestTopBarOmitsEmptyToolbar(t *testing.T) {
	instance := &coretable.TableInstance{FEIDable: id.StaticFEIDable("events")}
	markup := renderTableComponent(t, NewTable(instance).TopBar())

	if strings.Contains(markup, `class="ir-table-topbar"`) {
		t.Fatalf("expected empty top bar to be omitted, got %s", markup)
	}
}

func TestTableRootRendersCustomAttributes(t *testing.T) {
	instance := &coretable.TableInstance{
		FEIDable: id.StaticFEIDable("csv-preview"),
		Attributes: templ.Attributes{
			"hx-include":   "#csv-import-form",
			"data-preview": "true",
		},
	}
	markup := renderTableComponent(t, NewTable(instance).Component())

	if !strings.Contains(markup, `hx-include="#csv-import-form"`) {
		t.Fatalf("expected hx-include on the table root, got %s", markup)
	}
	if !strings.Contains(markup, `data-preview="true"`) {
		t.Fatalf("expected custom data attribute on the table root, got %s", markup)
	}
}

func TestTableRootRendersMultiSortConfiguration(t *testing.T) {
	instance := &coretable.TableInstance{
		FEIDable:  id.StaticFEIDable("events"),
		MultiSort: false,
	}
	markup := renderTableComponent(t, NewTable(instance).Component())

	if !strings.Contains(markup, `&#34;multiSort&#34;:false`) {
		t.Fatalf("expected single-sort configuration in table config, got %s", markup)
	}
}

func TestTableViewHooksRenderAroundHeaderActions(t *testing.T) {
	instance := &coretable.TableInstance{
		FEIDable: id.StaticFEIDable("events"),
		ViewHooks: map[coretable.TableViewHook][]templ.Component{
			coretable.HookHeaderActionsBefore: {templ.Raw(`<span data-hook="before"></span>`)},
			coretable.HookHeaderActionsAfter:  {templ.Raw(`<span data-hook="after"></span>`)},
		},
	}
	markup := renderTableComponent(t, NewTable(instance).TopBar())

	before := strings.Index(markup, `data-hook="before"`)
	after := strings.Index(markup, `data-hook="after"`)
	if before < 0 || after < 0 || before >= after {
		t.Fatalf("expected ordered header action hooks, got %s", markup)
	}
}

func TestTableViewHooksRenderInTitleRegions(t *testing.T) {
	instance := &coretable.TableInstance{
		FEIDable:         id.StaticFEIDable("events"),
		TitleDescription: "Schedule description",
		ViewHooks: map[coretable.TableViewHook][]templ.Component{
			coretable.HookTitleLeft:   {templ.Raw(`<span data-hook="title-left"></span>`)},
			coretable.HookTitleCentre: {templ.Raw(`<span data-hook="title-centre"></span>`)},
			coretable.HookTitleRight:  {templ.Raw(`<span data-hook="title-right"></span>`)},
		},
	}
	markup := renderTableComponent(t, NewTable(instance).TitleHeader())

	if !strings.Contains(markup, `class="ir-table-title-left"`) ||
		!strings.Contains(markup, `class="ir-table-title-centre"`) ||
		!strings.Contains(markup, `class="ir-table-title-right"`) {
		t.Fatalf("expected distinct title regions, got %s", markup)
	}
	for _, hook := range []string{"title-left", "title-centre", "title-right"} {
		if !strings.Contains(markup, `data-hook="`+hook+`"`) {
			t.Fatalf("expected %s hook, got %s", hook, markup)
		}
	}
}

func TestActiveFiltersLabelIsAClearButtonWithTooltip(t *testing.T) {
	instance := &coretable.TableInstance{FEIDable: id.StaticFEIDable("events")}
	markup := renderTableComponent(t, NewTable(instance).ActiveFilters())

	if !strings.Contains(markup, `type="button"`) || !strings.Contains(markup, `@click="clearAllFilters"`) {
		t.Fatalf("expected active filters clear button, got %s", markup)
	}
	if !strings.Contains(markup, "Remove all active filters") {
		t.Fatalf("expected active filters tooltip, got %s", markup)
	}
}

func TestColumnHeaderRendersTeleportedTooltip(t *testing.T) {
	status := columns.NewText[struct{}]("Status").
		Tooltip("Current scheduling status").
		Resolve(&ctxdriver.Column{})
	instance := &coretable.TableInstance{
		FEIDable: id.StaticFEIDable("events"),
		Columns:  []column.IColumnHeader{status},
	}
	markup := renderTableComponent(t, NewTable(instance).TableHeader())

	if !strings.Contains(markup, "Current scheduling status") || !strings.Contains(markup, `x-teleport="body"`) {
		t.Fatalf("expected teleported column tooltip, got %s", markup)
	}
}

func TestTableRowsExposeStableMorphKeys(t *testing.T) {
	row := &coretable.TableRowInstance{ID: "event-42"}
	markup := renderTableComponent(t, NewTableRow(row).Component())

	if !strings.Contains(markup, `key="event-42"`) {
		t.Fatalf("expected stable row outerMorph key, got %s", markup)
	}
}

func TestClickToSelectRowsCanHaveAnIndependentDoubleClickOperation(t *testing.T) {
	row := &coretable.TableRowInstance{
		ID:            "event-42",
		IsSelectable:  true,
		ClickToSelect: true,
		DoubleClickAttributes: templ.Attributes{
			":hx-post": "/events/42/double-click",
		},
	}
	markup := renderTableComponent(t, NewTableRow(row).Component())

	if !strings.Contains(markup, `x-on:click="selectTableRow"`) {
		t.Fatalf("expected single-click selection handler, got %s", markup)
	}
	if !strings.Contains(markup, `@dblclick="doubleClickTableRow"`) ||
		!strings.Contains(markup, `data-row-double-click-target`) {
		t.Fatalf("expected double-click operation, got %s", markup)
	}
	if !strings.Contains(markup, `:hx-post="/events/42/double-click"`) {
		t.Fatalf("expected the double-click action attributes on the event target, got %s", markup)
	}
	if strings.Contains(markup, `x-on:click="clickTableRow"`) {
		t.Fatalf("expected selection mode not to navigate on single click, got %s", markup)
	}
}

func TestRowsCanHaveIndependentSingleAndDoubleClickOperations(t *testing.T) {
	row := &coretable.TableRowInstance{
		ID: "event-42",
		RowClickAttributes: templ.Attributes{
			":hx-post": "/events/42/click",
		},
		DoubleClickAttributes: templ.Attributes{
			":hx-post": "/events/42/double-click",
		},
	}
	markup := renderTableComponent(t, NewTableRow(row).Component())

	if !strings.Contains(markup, `x-on:click="clickTableRow"`) ||
		!strings.Contains(markup, `data-row-click-target`) {
		t.Fatalf("expected a single-click event target, got %s", markup)
	}
	if !strings.Contains(markup, `@dblclick="doubleClickTableRow"`) ||
		!strings.Contains(markup, `data-row-double-click-target`) {
		t.Fatalf("expected a double-click event target, got %s", markup)
	}
	trStart := strings.Index(markup, "<tr")
	if trStart < 0 {
		t.Fatalf("expected a table row, got %s", markup)
	}
	trEnd := strings.Index(markup[trStart:], ">")
	if trEnd < 0 || strings.Contains(markup[trStart:trStart+trEnd], `hx-trigger="row-click"`) {
		t.Fatalf("expected dual operations to use separate event targets, got %s", markup)
	}
}

// An infinite table loads its rows through the spaces that stand in for the
// rows it hasn't loaded, so they carry the attributes an app gives those
// requests, such as a form whose values they include.
func TestInfiniteRowSpacesCarryTheInfiniteRowAttributes(t *testing.T) {
	instance := &coretable.TableInstance{
		FEIDable:              id.StaticFEIDable("events"),
		IsInfinitelyScrolling: true,
		InfiniteRowAttributes: templ.Attributes{"hx-include": "#csv-import-form"},
	}
	content := renderTableComponent(t, NewTable(instance).TableContent())

	above := strings.Index(content, `data-row-space="above"`)
	body := strings.Index(content, `id="table-body-events"`)
	below := strings.Index(content, `data-row-space="below"`)
	if above < 0 || body < 0 || below < 0 || !(above < body && body < below) {
		t.Fatalf("expected a space above the rows and one below them, got %s", content)
	}
	if strings.Count(content, `hx-include="#csv-import-form"`) != 2 {
		t.Fatalf("expected both spaces to carry the included form selector, got %s", content)
	}
	if strings.Count(content, `class="ir-table-row-space"`) != 2 || strings.Count(content, `aria-hidden="true" hidden`) < 2 {
		t.Fatalf("expected the spaces hidden from screen readers and from view until sized, got %s", content)
	}
	if !strings.Contains(content, `x-init="initInfiniteRows($el)"`) {
		t.Fatalf("expected the scroll area to start the table's rows, got %s", content)
	}
}

func TestPaginatedTablesHaveNoRowSpaces(t *testing.T) {
	instance := &coretable.TableInstance{FEIDable: id.StaticFEIDable("events"), TotalRecords: 2000}
	content := renderTableComponent(t, NewTable(instance).TableContent())

	if strings.Contains(content, `data-row-space`) || strings.Contains(content, `aria-rowcount`) ||
		strings.Contains(content, `initInfiniteRows`) {
		t.Fatalf("expected a paginated table to keep its plain markup, got %s", content)
	}
}

// A screen reader hears how many rows the result has and where a row is in
// it, though only some of them are loaded.
func TestInfiniteTablesNumberTheirRowsForScreenReaders(t *testing.T) {
	instance := &coretable.TableInstance{
		FEIDable:              id.StaticFEIDable("events"),
		IsInfinitelyScrolling: true,
		TotalRecords:          2000,
	}
	content := renderTableComponent(t, NewTable(instance).TableContent())
	if !strings.Contains(content, `aria-rowcount="2001"`) {
		t.Fatalf("expected the header and every row of the result counted, got %s", content)
	}
	if !strings.Contains(content, `aria-rowindex="1"`) {
		t.Fatalf("expected the header to be the first row, got %s", content)
	}

	row := renderTableComponent(t, NewTableRow(&coretable.TableRowInstance{ID: "event-42", RowNumber: 41}).Component())
	if !strings.Contains(row, `aria-rowindex="42"`) {
		t.Fatalf("expected the 41st row of the result to be the table's 42nd, got %s", row)
	}
	paginated := renderTableComponent(t, NewTableRow(&coretable.TableRowInstance{ID: "event-42"}).Component())
	if strings.Contains(paginated, `aria-rowindex`) {
		t.Fatalf("expected a paginated row without a row index, got %s", paginated)
	}
}

func TestInfiniteRowsExposeTheirSourcePage(t *testing.T) {
	row := &coretable.TableRowInstance{
		ID:           "event-42",
		InfinitePage: 4,
	}
	markup := renderTableComponent(t, NewTableRow(row).Component())

	if !strings.Contains(markup, `data-infinite-page="4"`) {
		t.Fatalf("expected infinite page marker, got %s", markup)
	}
}

func TestTableRowActionsShareOneLazyMenuSurface(t *testing.T) {
	row := &coretable.TableRowInstance{
		ID:                        "event-42",
		RightClickContextMenuBool: true,
		GroupedActions:            &tableactions.RowGroupedActionsConcrete{},
	}
	markup := renderTableComponent(t, NewTableRow(row).Component())

	if strings.Count(markup, `x-data="tableRowActionMenu"`) != 1 {
		t.Fatalf("expected one row action controller, got %s", markup)
	}
	if strings.Count(markup, `x-if="menuRendered"`) != 1 {
		t.Fatalf("expected one lazy row action menu template, got %s", markup)
	}
	if strings.Count(markup, `class="ir-menu-panel"`) != 1 {
		t.Fatalf("expected grouped and context actions to render one panel, got %s", markup)
	}
	if strings.Contains(markup, `x-data="global_menu"`) {
		t.Fatalf("expected grouped and context actions to share the row controller, got %s", markup)
	}
}

func TestTableRowsKeepEmptyActionColumnPlaceholders(t *testing.T) {
	row := &coretable.TableRowInstance{
		ID:                      "event-42",
		RenderLeftActionColumn:  true,
		RenderRightActionColumn: true,
	}
	markup := renderTableComponent(t, NewTableRow(row).Component())

	if !strings.Contains(markup, `class="ir-table-row-grouped-actions-cell"`) {
		t.Fatalf("expected empty left action placeholder, got %s", markup)
	}
	if !strings.Contains(markup, `class="ir-table-row-actions-cell"`) {
		t.Fatalf("expected empty right action placeholder, got %s", markup)
	}
}

func TestLiveRefreshCanRenderAnEmptyStateWithoutAffectingRowAppends(t *testing.T) {
	instance := &coretable.TableInstance{
		FEIDable:                      id.StaticFEIDable("events"),
		IsInfinitelyScrolling:         true,
		IsRowsOnlyRefresh:             true,
		IsLiveRefresh:                 true,
		EmptyMessage:                  "No events",
		TableRowInstances:             nil,
		HiddenColumnKeys:              nil,
		HasInfiniteScrollingBottomBar: false,
	}
	table := NewTable(instance)

	liveMarkup := renderTableComponent(t, table.TableRows())
	if !strings.Contains(liveMarkup, "No events") {
		t.Fatalf("expected live refresh empty state, got %s", liveMarkup)
	}

	instance.IsLiveRefresh = false
	appendMarkup := renderTableComponent(t, table.TableRows())
	if strings.Contains(appendMarkup, "No events") {
		t.Fatalf("row append should not render the empty state, got %s", appendMarkup)
	}
}
