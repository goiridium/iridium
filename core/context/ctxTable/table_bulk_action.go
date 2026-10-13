package ctxTable

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/network/request"
)

type TableBulkAction[T core.Model] struct {
	context.Context
	TableRequest request.TableRequest
	Models       []T
}

func (a *TableBulkAction[T]) HasModels() bool {
	return a.Models != nil && len(a.Models) > 0
}

func (a *TableBulkAction[T]) GetModels() []T {
	return a.Models
}

// RefreshTable asks the client to refresh its tables, keeping the other
// triggers already on the response, as Table.RefreshTable does.
func (a *TableBulkAction[T]) RefreshTable() {
	a.AppendHXTrigger("refresh-table", nil)
}
