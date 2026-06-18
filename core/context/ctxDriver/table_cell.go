package ctxDriver

import (
	"net/http"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/network/request"
)

type TableCell[M core.Model] struct {
	*Column
	Model *M
	Value string
	// Driver is kept untyped here to avoid a driver <-> context import cycle.
	// Consumers that require it must assert driver.IDriver[M].
	Driver any
}

func NewTableCellContext[M core.Model](r *http.Request, w http.ResponseWriter, tableRequest request.TableRequest, model *M, value string) *TableCell[M] {
	return &TableCell[M]{
		Column: NewColumnContext(r, w, tableRequest),
		Model:  model,
		Value:  value,
	}
}
