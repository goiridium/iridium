package ctxDriver

import (
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/network/request"

	"net/http"
)

type Column struct {
	context.Context
	TableRequest           request.TableRequest
	TableFEID              string
	TableInlineUpdateRoute string
}

func NewColumnContext(request *http.Request, writer http.ResponseWriter, tableRequest request.TableRequest) *Column {
	return &Column{
		Context:      context.NewContext(request, writer),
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

// Asc indicates this sort should be done in ascending order
func (a *ColumnSortQueryContext) Asc() bool {
	return a.Value == enum.SORTASCENDING
}

// Desc indicates this sort should be done in descending order.
func (a *ColumnSortQueryContext) Desc() bool {
	return a.Value == enum.SORTDESCENDING
}

// None indicates that this column is not being sorted. This is the default sort behaviour.
func (a *ColumnSortQueryContext) None() bool {
	return a.Value == enum.SORTNONE
}
