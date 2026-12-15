package ctxdriver

import (
	"net/http"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/network/request"
)

type TableCell[M core.Model] struct {
	*Column
	Model *M
	Value string
	// Driver is kept untyped here to avoid a driver <-> context import cycle.
	// Consumers that require it must assert driver.IDriver[M].
	Driver any
}

// GetRequest returns the request of the cell's column, or nil for a cell
// built without one, as a driver's tests build them: the column's own
// GetRequest would panic on it.
func (c *TableCell[M]) GetRequest() *http.Request {
	if c == nil || c.Column == nil {
		return nil
	}
	return c.Column.GetRequest()
}

func NewTableCellContext[M core.Model](r *http.Request, w http.ResponseWriter, tableRequest request.TableRequest, model *M, value string) *TableCell[M] {
	return &TableCell[M]{
		Column: NewColumnContext(r, w, tableRequest),
		Model:  model,
		Value:  value,
	}
}
