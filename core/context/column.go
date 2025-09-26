package context

import (
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/network/request"

	"net/http"
)

type ColumnContext struct {
	Context
	TableRequest request.TableRequest
}

func NewColumnContext(request *http.Request, writer http.ResponseWriter, tableRequest request.TableRequest) *ColumnContext {
	return &ColumnContext{
		Context:      NewContext(request, writer),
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
