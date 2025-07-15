package request

import (
	"iridium/core"
	"net/http"
	"strconv"
	"strings"
)

type TableRequest struct {
	Filters []TableFilter
	Sort    []core.Sort
	Page    int
	PerPage int
	Search  string
}

type TableFilter struct {
	Name   string
	Value  string
	Filter core.Filter // your core.Filter field if needed
}

func NewTableRequest(r *http.Request) *TableRequest {
	query := r.URL.Query()

	tr := &TableRequest{
		Page:    1,
		PerPage: 10,
		Filters: make([]TableFilter, 0),
		Sort:    make([]core.Sort, 0),
	}

	// Filters
	for key, values := range query {
		if strings.HasPrefix(key, "filter[") && strings.HasSuffix(key, "]") {
			name := key[len("filter[") : len(key)-1]
			if len(values) > 0 {
				tr.Filters = append(tr.Filters, TableFilter{
					Name:  name,
					Value: values[0],
				})
			}
		}
		if strings.HasPrefix(key, "sort[") && strings.HasSuffix(key, "]") {
			name := key[len("sort[") : len(key)-1]
			if len(values) > 0 {
				tr.Filters = append(tr.Filters, TableFilter{
					Name:  name,
					Value: values[0],
				})
			}
		}
	}

	// Sorts

	// Parse pagination
	if pageStr := query.Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			tr.Page = page
		}
	}

	if perPageStr := query.Get("per_page"); perPageStr != "" {
		if perPage, err := strconv.Atoi(perPageStr); err == nil {
			tr.PerPage = perPage
		}
	}

	// Parse search
	tr.Search = query.Get("Search")

	return tr
}
