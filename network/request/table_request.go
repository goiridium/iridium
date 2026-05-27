package request

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/network/helpers"
)

// MaxLength is a maximum length for searches, and filter and sort keys as a security measure
// against CPU exhaustion attacks.
var MaxLength = 255

// MaxPerPage caps per-page page size to stop clients from asking the database
// to materialise huge result sets. Pick a number large enough for legitimate
// exports but small enough to keep a single query bounded.
const MaxPerPage = 500

type TableRequest struct {
	Filters []TableFilter
	Sort    []TableSort
	Page    int
	PerPage int
	Search  string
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
	Name  string
	Value string
}

// NewTableRequest parses table state (filters, sort, search, pagination) from
// the un-namespaced query keys (search, filter[..], sort[..], page, per_page).
// This is what the table's data route receives (the client strips the
// per-table namespace when calling /table/data).
func NewTableRequest(r *http.Request) TableRequest {
	return parseTableRequest(r.URL.Query(), "")
}

// NewTableRequestForTable parses table state for a specific table identified by
// feId. On the initial page load the browser URL carries each table's state
// under a per-table namespace ("{feId}_search", "{feId}_filter[..]", ...) so that
// multiple tables on one page don't clash. If the URL contains any namespaced
// key for this table we parse those; otherwise we fall back to the un-namespaced
// keys (the data route, which is already scoped to a single table). This makes
// the initial server render apply the same filters/search/sort the client
// hydrates from the URL.
func NewTableRequestForTable(r *http.Request, feId string) TableRequest {
	query := r.URL.Query()
	if feId == "" {
		return parseTableRequest(query, "")
	}

	prefix := feId + "_"
	for key := range query {
		if strings.HasPrefix(key, prefix) {
			return parseTableRequest(query, prefix)
		}
	}
	return parseTableRequest(query, "")
}

// parseTableRequest does the actual parsing. When prefix is non-empty only keys
// beginning with that prefix are considered (the prefix is then stripped before
// matching filter[..]/sort[..]/search/page/per_page).
func parseTableRequest(query url.Values, prefix string) TableRequest {
	clamp := func(s string) string {
		if len(s) > MaxLength {
			return s[:MaxLength]
		}
		return s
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
				tr.Filters = append(
					tr.Filters, TableFilter{
						Name:  name,
						Value: clamp(values[0]),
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

	// Parse pagination. Clamp to sensible bounds so a hostile or malformed
	// request cannot request negative offsets or arbitrarily large pages.
	if pageStr := query.Get(prefix + "page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page >= 1 {
			tr.Page = page
		}
	}

	if perPageStr := query.Get(prefix + "per_page"); perPageStr != "" {
		if perPage, err := strconv.Atoi(perPageStr); err == nil && perPage >= 1 {
			if perPage > MaxPerPage {
				perPage = MaxPerPage
			}
			tr.PerPage = perPage
		}
	}

	// Parse search
	tr.Search = clamp(query.Get(prefix + "search"))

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
