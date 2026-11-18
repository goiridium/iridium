package ctxTable

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/network/request"
)

type TableBulkAction[T core.Model] struct {
	ctxBase.Context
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
	a.Trigger("refresh-table", nil)
}
