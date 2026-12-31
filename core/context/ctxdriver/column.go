package ctxdriver

import (
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/network/request"

	"net/http"
)

// Table is the context of a table-level callback, such as a table's PerPageFn
// or TitleFn: the request and the table's current state (search, filters, sort
// and page).
type Table struct {
	ctxbase.Context
	TableRequest request.TableRequest
	TableFEID    string
}

// Column is the context of a per-column or per-filter callback, such as a
// column's LabelFn: the table's context and what a column needs to render.
type Column struct {
	Table
	// TableInlineUpdateRoute is where an edit in one of the table's cells is
	// posted, with the cell's {column} and row {id} left to fill in.
	TableInlineUpdateRoute string
	PaginationWindow       *PaginationWindow
}

// PaginationWindow lets server-side table refreshes request a bounded range
// without changing the user-facing page and per-page state. The range can start
// at any row, not only where a page does.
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
	return &Column{Table: Table{
		Context:      ctxbase.NewContext(request, writer),
		TableRequest: tableRequest,
	}}
}
