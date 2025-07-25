package context

import (
	"iridium/core/enum"
	"net/http"
)

type ColumnContext struct {
	request *http.Request
	writer  http.ResponseWriter
}

type ColumnSearchQueryContext struct {
	Name  string
	Value string
}

type ColumnSortQueryContext struct {
	Name  string
	Value enum.SortIconDirection
}
