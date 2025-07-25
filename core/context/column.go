package context

import (
	"iridium/core/enum"
	"iridium/network/request"

	"net/http"
)

type ColumnContext struct {
	Request      *http.Request
	Writer       http.ResponseWriter
	TableRequest request.TableRequest
}

func NewColumnContext(request *http.Request, writer http.ResponseWriter, tableRequest request.TableRequest) *ColumnContext {
	return &ColumnContext{
		Request:      request,
		Writer:       writer,
		TableRequest: tableRequest,
	}
}

type ColumnSearchQueryContext struct {
	Name  string
	Value string
}

type ColumnSortQueryContext struct {
	Name  string
	Value enum.SortIconDirection
}
