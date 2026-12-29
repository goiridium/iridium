package ctxtable

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/internal/routeparam"
	"github.com/goiridium/iridium/network/request"
	"github.com/goiridium/iridium/network/routes"
)

type TableRowAction[T core.Model] struct {
	ctxbase.Context
	TableRequest request.TableRequest
	// Model is the row's record. It is never nil in an action's callback or
	// in its Authorize, Hidden, Disabled and other per-row callbacks: a request for
	// a record that no longer exists is answered with 404 before any of them
	// runs.
	Model *T
	// RowIndex is the index of the row among the rows shown to the user. In an
	// action's callback it is the index the browser posted, so only a hint
	// about the row's position: identify the record with Model.
	RowIndex int
}

// Param returns a route value. "id" is the row's record ID, also on a page
// with an {id} of its own: such a page names its record with RecordParam for a
// row's callbacks to read it.
func (a *TableRowAction[T]) Param(name string) string {
	if a.Model != nil && (name == "id" || name == routes.TableRowParam) {
		return core.GetID[T](a.Model)
	}
	return a.Context.Param(name)
}

// IntParam validates a bounded integer route value.
func (a *TableRowAction[T]) IntParam(name string, minValue, maxValue int) (int, error) {
	return routeparam.IntValue(name, a.Param(name), minValue, maxValue)
}

func (a *TableRowAction[T]) RefreshTable() {
	a.Trigger("refresh-table", nil)
}
