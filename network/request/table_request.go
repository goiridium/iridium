package request

import (
	"net/http"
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
}

type TableSort struct {
	Column    string
	Direction enum.SortIconDirection
}

type TableFilter struct {
	Name  string
	Value string
}

func NewTableRequest(r *http.Request) TableRequest {
	clamp := func(s string) string {
		if len(s) > MaxLength {
			return s[:MaxLength]
		}
		return s
	}

	query := r.URL.Query()

	tr := TableRequest{
		Page:    1,
		PerPage: 10,
		Filters: make([]TableFilter, 0),
		Sort:    make([]TableSort, 0),
	}

	// FiltersMap & Sorts
	for key, values := range query {
		key = clamp(key)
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
	if pageStr := query.Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page >= 1 {
			tr.Page = page
		}
	}

	if perPageStr := query.Get("per_page"); perPageStr != "" {
		if perPage, err := strconv.Atoi(perPageStr); err == nil && perPage >= 1 {
			if perPage > MaxPerPage {
				perPage = MaxPerPage
			}
			tr.PerPage = perPage
		}
	}

	// Parse search
	tr.Search = clamp(query.Get("search"))

	return tr
}
