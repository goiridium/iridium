package request

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/network/helpers"
)

// MaxLength is a maximum length for searches, filter values, and filter and sort keys, as a
// security measure against CPU exhaustion attacks.
var MaxLength = 255

// MaxPerPage caps per-page page size to stop clients from asking the database
// to materialise huge result sets. Pick a number large enough for legitimate
// exports but small enough to keep a single query bounded.
const MaxPerPage = 500

// MaxPage caps the requested page number so a hostile or malformed request
// cannot push the pagination OFFSET to an unbounded (and expensive) value.
const MaxPage = 100000

const (
	maxTableFilters       = 20
	maxTableSorts         = 20
	maxTableColumnChoices = 100
	// maxTableFilterValues caps the values one multiple filter keeps.
	maxTableFilterValues = 100
)

type TableRequest struct {
	Filters []TableFilter
	Sort    []TableSort
	Page    int
	PerPage int
	// PerPageSet reports whether the request carried a page size. When it did
	// not, a table uses the first of its configured page sizes.
	PerPageSet bool
	Search     string
	// HiddenColumns lists the column keys the user has toggled off. Column
	// visibility is server-side: hidden columns are not rendered (or even
	// fetched from the driver) at all.
	HiddenColumns []string
	// HiddenColumnsSet reports whether the request explicitly carried a
	// hidden-columns parameter. When false, the server falls back to each
	// column's IsHiddenByDefault() default; when true, the client's selection
	// is authoritative (an empty list means "show everything").
	HiddenColumnsSet bool
	// ColumnOrder is the user's preferred left-to-right column order (by key).
	// Keys present here are rendered first in this order; any columns not listed
	// keep their original definition order afterwards.
	ColumnOrder []string
}

type TableSort struct {
	Column    string
	Direction enum.SortIconDirection
}

type TableFilter struct {
	Name     string
	Values   []string
	Multiple bool
}

// Filter returns the first filter matching name.
func (tr TableRequest) Filter(name string) (TableFilter, bool) {
	for _, filter := range tr.Filters {
		if filter.Name == name {
			return filter, true
		}
	}
	return TableFilter{}, false
}

// FilterValue returns the first submitted value for the named filter.
func (tr TableRequest) FilterValue(name string) (string, bool) {
	filter, ok := tr.Filter(name)
	if !ok {
		return "", false
	}
	return filter.Get(), true
}

// FilterValues returns a copy of all submitted values for the named filter.
func (tr TableRequest) FilterValues(name string) ([]string, bool) {
	filter, ok := tr.Filter(name)
	if !ok {
		return nil, false
	}
	return filter.GetAll(), true
}

// SortFor returns the first sort directive matching column.
func (tr TableRequest) SortFor(column string) (TableSort, bool) {
	for _, sort := range tr.Sort {
		if sort.Column == column {
			return sort, true
		}
	}
	return TableSort{}, false
}

// IsSortedBy reports whether column has an active sort directive.
func (tr TableRequest) IsSortedBy(column string) bool {
	_, ok := tr.SortFor(column)
	return ok
}

// Get returns the first value of a specific TableFilter
func (f TableFilter) Get() string {
	if len(f.Values) == 0 {
		return ""
	}
	return f.Values[0]
}

// GetAll returns all values of a specific TableFilter (useful for multivalue filters like SelectFilter().Multiple())
func (f TableFilter) GetAll() []string {
	return append([]string(nil), f.Values...)
}

// NewTableRequest parses table state (filters, sort, search, pagination) from
// the un-namespaced query keys (search, filter[..], sort[..], page, per_page).
// This is what the table's data route receives (the client strips the
// per-table namespace when calling /table/data).
func NewTableRequest(r *http.Request) TableRequest {
	return parseTableRequest(r.URL.Query(), "")
}

// NewTableRequestForTable parses table state for a specific table identified by
// feID. On the initial page load the browser URL carries each table's state
// under a per-table namespace ("{feID}_search", "{feID}_filter[..]", ...) so that
// multiple tables on one page don't clash. If the URL contains any namespaced
// key for this table we parse those; otherwise we fall back to the un-namespaced
// keys (the data route, which is already scoped to a single table). This makes
// the initial server render apply the same filters/search/sort the client
// hydrates from the URL.
func NewTableRequestForTable(r *http.Request, feID string) TableRequest {
	query := r.URL.Query()
	if feID == "" {
		return parseTableRequest(query, "")
	}

	prefix := feID + "_"
	for key := range query {
		if strings.HasPrefix(key, prefix) {
			return parseTableRequest(query, prefix)
		}
	}
	return parseTableRequest(query, "")
}

// HasTableStateForTable reports whether the request explicitly carries table
// state for feID. The feid routing parameter itself is not table state.
func HasTableStateForTable(r *http.Request, feID string) bool {
	query := r.URL.Query()
	prefix := ""
	if feID != "" {
		namespacedPrefix := feID + "_"
		for key := range query {
			if strings.HasPrefix(key, namespacedPrefix) {
				prefix = namespacedPrefix
				break
			}
		}
	}

	for key := range query {
		if prefix != "" {
			if !strings.HasPrefix(key, prefix) {
				continue
			}
			key = strings.TrimPrefix(key, prefix)
		}
		if key == "search" || key == "page" || key == "per_page" || key == "sort_order" ||
			key == "hidden_cols" || key == "col_order" ||
			(strings.HasPrefix(key, "filter[") && strings.HasSuffix(key, "]")) ||
			(strings.HasPrefix(key, "sort[") && strings.HasSuffix(key, "]")) {
			return true
		}
	}
	return false
}

// cleanText returns a text of a request as every database takes it: without
// NULs, which Postgres refuses, and as valid UTF-8, cut to MaxLength bytes
// between two runes.
func cleanText(value string) string {
	value = strings.ToValidUTF8(strings.ReplaceAll(value, "\x00", ""), "\uFFFD")
	if len(value) <= MaxLength {
		return value
	}
	end := MaxLength
	for end > 0 && !utf8.RuneStart(value[end]) {
		end--
	}
	return value[:end]
}

// parseFilterValues reads a filter's value from a request: a JSON array for a
// multiple filter, else one value. The array is parsed whole, then each value
// is cut to MaxLength and at most maxTableFilterValues are kept. Cutting the
// array to MaxLength first broke any whose values added up to more than that:
// it no longer parsed, and the broken text became one value matching nothing.
// Text too long to be such an array is cut as one value.
func parseFilterValues(raw string) (values []string, multiple bool) {
	if strings.HasPrefix(raw, "[") && len(raw) <= maxMultipleFilterBytes() && json.Unmarshal([]byte(raw), &values) == nil {
		// Drop empty entries so an empty or all-blank array cannot register a
		// filter that matches nothing.
		kept := values[:0]
		for _, value := range values {
			if value = cleanText(value); value != "" {
				kept = append(kept, value)
				if len(kept) == maxTableFilterValues {
					break
				}
			}
		}
		return kept, true
	}
	if value := cleanText(raw); value != "" {
		return []string{value}, false
	}
	return nil, false
}

// maxMultipleFilterBytes bounds the JSON a multiple filter may send, so its
// parsing stays cheap: maxTableFilterValues values of MaxLength bytes, each
// byte escaped to at most six, quoted and separated.
func maxMultipleFilterBytes() int {
	return maxTableFilterValues*(MaxLength*6+3) + 2
}

// NormalizeTableRequest applies the same safety bounds to table state supplied
// by callbacks or persistence backends as state parsed from a URL, including
// the cap on how many filters it may carry.
func NormalizeTableRequest(tr TableRequest) TableRequest {
	if len(tr.Filters) > maxTableFilters {
		tr.Filters = tr.Filters[:maxTableFilters]
	}
	return BoundTableRequest(tr)
}

// BoundTableRequest clamps page, page size, search, filter, sort and column
// values as NormalizeTableRequest does, but drops no filter. Use it for state
// the server built itself (disabled filters locked, OnTableRequest run), so
// filters a client sent can never push out filters the server set.
func BoundTableRequest(tr TableRequest) TableRequest {
	clamp := func(value string) string {
		return cleanText(value)
	}

	if tr.Page < 1 {
		tr.Page = 1
	}
	if tr.PerPage < 1 {
		tr.PerPage = 10
	} else if tr.PerPage > MaxPerPage {
		tr.PerPage = MaxPerPage
	}
	tr.Search = clamp(strings.TrimSpace(tr.Search))
	if tr.Filters == nil {
		tr.Filters = make([]TableFilter, 0)
	}
	if tr.Sort == nil {
		tr.Sort = make([]TableSort, 0)
	}
	if tr.HiddenColumns == nil {
		tr.HiddenColumns = make([]string, 0)
	}
	if tr.ColumnOrder == nil {
		tr.ColumnOrder = make([]string, 0)
	}

	for i := range tr.Filters {
		tr.Filters[i].Name = clamp(tr.Filters[i].Name)
		for valueIndex := range tr.Filters[i].Values {
			tr.Filters[i].Values[valueIndex] = clamp(tr.Filters[i].Values[valueIndex])
		}
	}

	if len(tr.Sort) > maxTableSorts {
		tr.Sort = tr.Sort[:maxTableSorts]
	}
	for i := range tr.Sort {
		tr.Sort[i].Column = clamp(tr.Sort[i].Column)
		tr.Sort[i].Direction = enum.SortDirectionFromKey(string(tr.Sort[i].Direction))
	}

	if len(tr.HiddenColumns) > maxTableColumnChoices {
		tr.HiddenColumns = tr.HiddenColumns[:maxTableColumnChoices]
	}
	for i := range tr.HiddenColumns {
		tr.HiddenColumns[i] = clamp(tr.HiddenColumns[i])
	}
	if len(tr.ColumnOrder) > maxTableColumnChoices {
		tr.ColumnOrder = tr.ColumnOrder[:maxTableColumnChoices]
	}
	for i := range tr.ColumnOrder {
		tr.ColumnOrder[i] = clamp(tr.ColumnOrder[i])
	}

	return tr
}

// parseTableRequest does the actual parsing. When prefix is non-empty only keys
// beginning with that prefix are considered (the prefix is then stripped before
// matching filter[..]/sort[..]/search/page/per_page).
func parseTableRequest(query url.Values, prefix string) TableRequest {
	clamp := func(s string) string {
		return cleanText(s)
	}

	tr := TableRequest{
		Page:    1,
		PerPage: 10,
		Filters: make([]TableFilter, 0),
		Sort:    make([]TableSort, 0),
	}

	// FiltersMap & Sorts
	for key, values := range query {
		key = clamp(key)
		if prefix != "" {
			if !strings.HasPrefix(key, prefix) {
				continue
			}
			key = strings.TrimPrefix(key, prefix)
		}
		if strings.HasPrefix(key, "filter[") && strings.HasSuffix(key, "]") {
			name, ok := helpers.UnWrapFilterName(key)
			if len(values) > 0 && ok {
				multipleValues, multiple := parseFilterValues(values[0])
				if len(multipleValues) == 0 {
					// An empty filter value means "no filter" — skip it so the
					// server never applies (or re-renders) a blank filter.
					continue
				}
				tr.Filters = append(
					tr.Filters, TableFilter{
						Name:     name,
						Values:   multipleValues,
						Multiple: multiple,
					},
				)
			}
		}
		if strings.HasPrefix(key, "sort[") && strings.HasSuffix(key, "]") {
			if len(values) > 0 {
				name, ok := helpers.UnWrapSortName(key)
				if ok {
					tr.Sort = append(
						tr.Sort, TableSort{
							Column:    name,
							Direction: enum.SortDirectionFromKey(values[0]),
						},
					)
				}
			}
		}
	}

	// url.Values is map-backed, so preserve the client's explicit compound-sort
	// priority separately. Older requests without sort_order remain stable by
	// falling back to column-name order.
	sortOrder := strings.Split(clamp(query.Get(prefix+"sort_order")), ",")
	tr.Sort = orderTableSorts(tr.Sort, sortOrder)

	// Parse pagination. Clamp to sensible bounds so a hostile or malformed
	// request cannot request negative offsets or arbitrarily large pages.
	if pageStr := query.Get(prefix + "page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page >= 1 {
			if page > MaxPage {
				page = MaxPage
			}
			tr.Page = page
		}
	}

	if perPageStr := query.Get(prefix + "per_page"); perPageStr != "" {
		if perPage, err := strconv.Atoi(perPageStr); err == nil && perPage >= 1 {
			if perPage > MaxPerPage {
				perPage = MaxPerPage
			}
			tr.PerPage = perPage
			tr.PerPageSet = true
		}
	}

	// Parse search. It's matched without the spaces around it, which pasted
	// text often carries: " Ada " finds Ada, and a search of only spaces is none.
	tr.Search = clamp(strings.TrimSpace(query.Get(prefix + "search")))

	// Parse hidden columns. We must distinguish "parameter absent" (initial
	// load -> use per-column defaults) from "parameter present but empty"
	// (user has explicitly shown every column), so we check key presence on the
	// raw map rather than relying on Get returning "".
	if vals, ok := query[prefix+"hidden_cols"]; ok {
		tr.HiddenColumnsSet = true
		if len(vals) > 0 && vals[0] != "" {
			for _, k := range strings.Split(vals[0], ",") {
				k = clamp(strings.TrimSpace(k))
				if k != "" {
					tr.HiddenColumns = append(tr.HiddenColumns, k)
				}
			}
		}
	}

	// Parse the user's preferred column order (comma-separated keys).
	if orderStr := query.Get(prefix + "col_order"); orderStr != "" {
		for _, k := range strings.Split(orderStr, ",") {
			k = clamp(strings.TrimSpace(k))
			if k != "" {
				tr.ColumnOrder = append(tr.ColumnOrder, k)
			}
		}
	}

	return tr
}

func orderTableSorts(sorts []TableSort, order []string) []TableSort {
	byColumn := make(map[string]TableSort, len(sorts))
	for _, tableSort := range sorts {
		if tableSort.Column == "" {
			continue
		}
		byColumn[tableSort.Column] = tableSort
	}

	result := make([]TableSort, 0, len(byColumn))
	for _, column := range order {
		column = strings.TrimSpace(column)
		if tableSort, ok := byColumn[column]; ok {
			result = append(result, tableSort)
			delete(byColumn, column)
		}
	}

	remaining := make([]string, 0, len(byColumn))
	for column := range byColumn {
		remaining = append(remaining, column)
	}
	sort.Strings(remaining)
	for _, column := range remaining {
		result = append(result, byColumn[column])
	}
	return result
}

// RowIndexParam carries a row action's row index: the clicked row's position
// among the rows the user saw.
const RowIndexParam = "_row_index"

// RowIndex reads a row action's posted row index. It comes from the browser,
// so it is only a hint about the row's position (0 when absent, negative or
// malformed, or when the body is too large to read); the action's Model
// identifies the record.
func RowIndex(r *http.Request) int {
	if r == nil || helpers.ParseRequestForm(r) != nil {
		return 0
	}
	index, err := strconv.Atoi(r.Form.Get(RowIndexParam))
	if err != nil || index < 0 {
		return 0
	}
	return index
}
