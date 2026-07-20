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
	PaginationWindow       *PaginationWindow
	CursorPagination       bool
}

// PaginationWindow lets server-side table refreshes request a bounded range
// without changing the user-facing page and per-page state.
type PaginationWindow struct {
	Offset int
	Limit  int
}

// PaginationBounds returns the effective offset and limit for a driver query.
func (c *Column) PaginationBounds() (int, int) {
	if c.PaginationWindow != nil {
		return max(c.PaginationWindow.Offset, 0), max(c.PaginationWindow.Limit, 1)
	}

	page := max(c.TableRequest.Page, 1)
	perPage := c.TableRequest.PerPage
	if perPage < 1 {
		perPage = 10
	}
	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/perPage {
		return maxInt, perPage
	}
	return perPage * (page - 1), perPage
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
