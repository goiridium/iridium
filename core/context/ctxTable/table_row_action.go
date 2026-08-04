package ctxTable

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/internal/routeparam"
	"github.com/iridiumgo/iridium/network/request"
)

type TableRowAction[T core.Model] struct {
	context.Context
	TableRequest request.TableRequest
	// Model is your underlying model. Note: Can be null! Please check.
	Model *T
	// RowIndex is the index of the row in the table's data slice shown to the user
	RowIndex int
}

func (a *TableRowAction[T]) GetRouteValue(name string) string {
	if name == "id" && a.Model != nil {
		return core.GetID[T](a.Model)
	}
	return a.Context.GetRouteValue(name)
}

// Param returns a route value, including the current row's record ID.
func (a *TableRowAction[T]) Param(name string) string {
	return a.GetRouteValue(name)
}

// IntParam validates a bounded integer route value.
func (a *TableRowAction[T]) IntParam(name string, minValue, maxValue int) (int, error) {
	return routeparam.IntValue(name, a.Param(name), minValue, maxValue)
}

func (a *TableRowAction[T]) RefreshTable() {
	a.AppendHXTrigger("refresh-table", nil)
}
