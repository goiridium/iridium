package table

import (
	"maps"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/iridium/id"
	"github.com/goiridium/iridium/core/table/config"

	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	"github.com/goiridium/iridium/network/request"
)

// TableInstance is a resolved table, as its views render it. It is the same
// for every model, so the table views are compiled and registered once.
type TableInstance struct {
	*id.FEIDable
	Title                         string
	TitleIcon                     *icon.Icon
	TitleDescription              string
	PaginationPerPage             []uint
	BaseSlug                      string
	Columns                       []column.IColumnHeader
	HeaderActions                 []actions.IActionConcrete
	BulkActions                   []actions.IActionConcrete
	Filters                       []filters.ITableFilterView
	IsInfinitelyScrolling         bool
	HasInfiniteScrollingBottomBar bool
	HasLeftGroupedActionsColumn   bool
	HasRightRowActionsColumn      bool
	LoadedThroughPage             int
	IsRowsOnlyRefresh             bool
	IsLiveRefresh                 bool
	TableRowInstances             []TableRowInstance
	TableFooter                   TableFooterConcrete
	Searchable                    bool
	SearchDebounceMs              int
	BulkActionPositionStr         config.BulkActionsPosition
	ActiveFilterPositionStr       config.ActiveFilterPosition
	GroupedActionPositionStr      config.GroupedActionsPosition
	Density                       config.TableDensity
	ClickToSelect                 bool
	DragSelectRows                bool
	// ShowSortLabels surfaces active column sort(s) as chips in the
	// active-filters bar. It is enabled by default; use
	// TableDefinition.ActiveSortingLabels(false) to disable it.
	ShowSortLabels bool
	// MultiSort controls whether the client may keep more than one active sort.
	MultiSort bool
	IsLive    bool
	// HideLivePulse stops the live indicator flashing after each refresh.
	HideLivePulse   bool
	PollMs          int
	TableContentURL string
	EmptyMessage    string
	Attributes      templ.Attributes
	// Reorderable enables drag-to-reorder on the column headers.
	Reorderable bool
	// HiddenColumnKeys are the column keys resolved as hidden for this request
	// (server-side visibility). Headers/skeleton cells gate on IsColumnVisible;
	// row cells are already filtered to the visible set when built.
	HiddenColumnKeys []string
	// TableRequest is the final server-resolved state used to render this table.
	// The client hydrates from it so persistence, URL overrides, and request hooks
	// all share one source of truth.
	TableRequest request.TableRequest
	// PersistClientState tells Alpine to save this table's state in localStorage.
	PersistClientState bool
	ViewHooks          map[TableViewHook][]templ.Component
	// LoadedFromPage is the first page of an infinite table's result that
	// the response renders; LoadedThroughPage above is the last.
	LoadedFromPage int
	// TotalRecords is the number of rows in the whole result.
	TotalRecords int64
	// InfiniteRowAttributes go on the elements an infinite table loads its
	// rows through (TableDefinition.InfiniteRowAttributes).
	InfiniteRowAttributes templ.Attributes
}

// DefaultPerPage is the page size the table uses when a request does not
// carry one: the first configured option.
func (tc *TableInstance) DefaultPerPage() int {
	return tc.PerPageSizes()[0]
}

// PerPageSizes are the page sizes the table shows, the default first. A
// request for another gets the default.
func (tc *TableInstance) PerPageSizes() []int {
	return perPageSizes(tc.PaginationPerPage)
}

func (tc *TableInstance) HasViewHook(position TableViewHook) bool {
	return len(tc.ViewHooks[position]) > 0
}

// HasTopBar reports whether the table renders its top bar. A live table's
// pause toggle alone doesn't earn one: it goes in the title header, or the
// footer, instead (LiveToggleInTitle, LiveToggleInFooter).
func (tc *TableInstance) HasTopBar() bool {
	return tc.HasTopBarFilter() ||
		tc.Searchable ||
		tc.HasToggleableColumns() ||
		tc.HasResizableColumns() ||
		tc.Reorderable ||
		len(tc.HeaderActions) > 0 ||
		tc.HasViewHook(HookToolbarStart) ||
		tc.HasViewHook(HookToolbarEnd) ||
		tc.HasViewHook(HookHeaderActionsBefore) ||
		tc.HasViewHook(HookHeaderActionsAfter)
}

// HasTitleHeader reports whether the table renders its title header.
func (tc *TableInstance) HasTitleHeader() bool {
	return tc.Title != "" ||
		tc.HasViewHook(HookTitleLeft) ||
		tc.HasViewHook(HookTitleCentre) ||
		tc.HasViewHook(HookTitleRight)
}

// LiveToggleInTitle reports whether a live table's pause toggle sits in the
// title header, because it would be alone in the top bar.
func (tc *TableInstance) LiveToggleInTitle() bool {
	return tc.IsLive && !tc.HasTopBar() && tc.HasTitleHeader()
}

// LiveToggleInFooter reports whether a live table's pause toggle sits at the
// start of the footer: it has neither a top bar nor a title header to go in.
func (tc *TableInstance) LiveToggleInFooter() bool {
	return tc.IsLive && !tc.HasTopBar() && !tc.HasTitleHeader()
}

func (tc *TableInstance) HasTopBarFilter() bool {
	if tc.HasOneModalFilter() {
		return true
	}

	for _, tableFilter := range tc.Filters {
		if !tableFilter.IsHidden() && tableFilter.IsPinned() {
			return true
		}
	}

	return false
}

// IsColumnVisible reports whether the given column key should be rendered. The
// column-visibility popover still lists every toggleable column (from Columns),
// but the table header and skeleton only render the visible ones.
func (tc *TableInstance) IsColumnVisible(key string) bool {
	for _, hidden := range tc.HiddenColumnKeys {
		if hidden == key {
			return false
		}
	}
	return true
}

// HasRows reports whether the table has any data rows to render.
func (tc *TableInstance) HasRows() bool {
	return len(tc.TableRowInstances) > 0
}

// ColSpan returns the total number of <th>/<td> columns in a row, including the
// selection checkbox column and the row-actions column when present. Used to
// span the full table width for the empty-state row.
func (tc *TableInstance) ColSpan() int {
	span := len(tc.Columns) + 1
	if tc.HasSelectionColumn() {
		span++
	}
	if tc.HasLeftGroupedActions() {
		span++
	}
	if tc.HasRightRowActions() {
		span++
	}
	if span < 1 {
		span = 1
	}
	return span
}

// HasSelectionColumn reports whether rows expose the selection checkbox.
func (tc *TableInstance) HasSelectionColumn() bool {
	return tc.HasBulkActions() || tc.ClickToSelect
}

// HasResizableColumns reports whether the table exposes any manual column handles.
func (tc *TableInstance) HasResizableColumns() bool {
	for _, column := range tc.Columns {
		if column.IsResizable() {
			return true
		}
	}
	return false
}

func (tc *TableInstance) HasBulkActions() bool {
	return len(tc.BulkActions) > 0
}

func (tc *TableInstance) HasToggleableColumns() bool {
	for _, col := range tc.Columns {
		if col.IsToggleable() {
			return true
		}
	}
	return false
}

func (tc *TableInstance) GetDefaultHiddenColumnKeys() []string {
	var keys []string
	for _, col := range tc.Columns {
		if col.IsHiddenByDefault() {
			keys = append(keys, col.GetKey())
		}
	}
	return keys
}

func (tc *TableInstance) GetAllToggleableColumnKeys() []string {
	var keys []string
	for _, col := range tc.Columns {
		if col.IsToggleable() {
			keys = append(keys, col.GetKey())
		}
	}
	return keys
}

func (tc *TableInstance) HasFilters() bool {
	return len(tc.Filters) > 0
}

// ColumnLabels maps each column key to its display label, so the client can
// render a readable active-sort chip ("Sorted by Name") rather than the raw
// column key. Used only when ActiveSortingLabels is enabled.
func (tc *TableInstance) ColumnLabels() map[string]string {
	out := make(map[string]string, len(tc.Columns))
	for _, col := range tc.Columns {
		out[col.GetKey()] = col.GetLabel()
	}
	return out
}

// FilterValueLabels returns, per filter key, a map of stored-value -> display
// label for the values each option-based filter (select, tab) offers this
// request. The client uses it to render the chosen label rather than the raw
// value in the active-filters bar, and to restore a saved state only with
// values the server applies. Filters without options are omitted; a filter
// whose options are all disabled maps to no labels.
func (tc *TableInstance) FilterValueLabels() map[string]map[string]string {
	out := make(map[string]map[string]string)
	for _, f := range tc.Filters {
		if labeller, ok := f.(filters.IFilterLabels); ok {
			labels := labeller.GetValueLabels()
			if len(labels) == 0 {
				continue
			}
			// A disabled filter's values are the server's own.
			if offered, ok := f.(filters.IOfferedValues); ok && !isDisabledFilter(f) {
				maps.DeleteFunc(labels, func(value, _ string) bool { return !offered.Offers(value) })
			}
			out[f.GetKey()] = labels
		}
	}
	return out
}

// AMPMFilterKeys lists the time filters whose box shows AM and PM, so the
// client writes the times of their chips the same way.
func (tc *TableInstance) AMPMFilterKeys() []string {
	var keys []string
	for _, f := range tc.Filters {
		if clock, ok := f.(filters.IClockFilter); ok && clock.ShowsAMPM() {
			keys = append(keys, f.GetKey())
		}
	}
	return keys
}

// RequiredFilterDefaults returns, per required (non-dismissable) filter key, the
// default value the client should fall back to instead of removing the filter.
// Filters that report IsFilterRequired() are included, and disabled filters
// with a default: the server applies that default whatever the client sends
// (see lockDisabledFilters), so their chip can't be dismissed either.
func (tc *TableInstance) RequiredFilterDefaults() map[string]string {
	out := make(map[string]string)
	for _, f := range tc.Filters {
		if req, ok := f.(filters.IRequiredFilter); ok && req.IsFilterRequired() {
			out[f.GetKey()] = req.GetRequiredDefault()
		} else if isDisabledFilter(f) {
			if v := filterDefaultValue(f); v != "" {
				out[f.GetKey()] = v
			}
		}
	}
	return out
}

// DisabledFilterKeys lists the filters disabled for this request. The server
// keeps each to its default whatever the browser sends (see
// lockDisabledFilters), so the browser leaves them as they are too.
func (tc *TableInstance) DisabledFilterKeys() []string {
	keys := []string{}
	for _, f := range tc.Filters {
		if isDisabledFilter(f) {
			keys = append(keys, f.GetKey())
		}
	}
	return keys
}

// DefaultFilters returns, per filter key, the value that filter applies on the
// initial render when the request specifies none (tab default, single default
// value, or required default): a string, or a list of strings for a multiple
// filter's default values. The client seeds these into its filter state on
// init — before attaching watchers — so the control shows as selected and no
// redundant "apply default" refresh fires. The server has already rendered the
// table with these same defaults applied (see applyFilterDefaults), so the
// seeded state matches the painted DOM.
func (tc *TableInstance) DefaultFilters() map[string]any {
	out := make(map[string]any)
	for _, f := range tc.Filters {
		values := filterDefaultValues(f)
		switch {
		case len(values) == 0:
		case len(values) > 1 || isMultipleFilter(f):
			out[f.GetKey()] = values
		default:
			out[f.GetKey()] = values[0]
		}
	}
	return out
}

// HiddenActiveFilterKeys returns the keys of filters that should not appear in
// the active-filters bar and should be skipped by "Clear All" (their value left
// untouched). This includes fully hidden filters and filters with their own
// visible control.
func (tc *TableInstance) HiddenActiveFilterKeys() []string {
	keys := make([]string, 0)
	for _, f := range tc.Filters {
		if f.IsHidden() || f.IsHiddenFromActiveFilters() {
			keys = append(keys, f.GetKey())
		}
	}
	return keys
}

func (tc *TableInstance) HasColumns() bool {
	return len(tc.Columns) > 0
}

func (tc *TableInstance) HasOneModalFilter() bool {
	for _, f := range tc.Filters {
		if !f.IsHidden() && f.IsInFilterModal() {
			return true
		}
	}

	return false
}

func (tc *TableInstance) HasGroupedActions() bool {
	for _, row := range tc.TableRowInstances {
		if row.GroupedActions != nil {
			return true
		}
	}
	return false
}

func (tc *TableInstance) HasLeftGroupedActions() bool {
	return tc.HasLeftGroupedActionsColumn ||
		(tc.GroupedActionPositionStr == config.GroupedActionsLeft && tc.HasGroupedActions())
}

func (tc *TableInstance) HasRightRowActions() bool {
	if tc.HasRightRowActionsColumn {
		return true
	}
	for _, row := range tc.TableRowInstances {
		if len(row.Actions) > 0 {
			return true
		}
		if tc.GroupedActionPositionStr != config.GroupedActionsLeft && row.GroupedActions != nil {
			return true
		}
	}
	return false
}

func (tc *TableInstance) HasRowActions() bool {
	return tc.HasLeftGroupedActions() || tc.HasRightRowActions()
}

func (it *TableInstance) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.TableViewBase, it)
}
