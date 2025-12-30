package ctxDriver

import (
	"net/http"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/network/request"
)

type TableCellContext[M core.Model] struct {
	*ColumnContext
	Model *M
	Value string
}

func NewTableCellContext[M core.Model](r *http.Request, w http.ResponseWriter, tableRequest request.TableRequest, model *M, value string) *TableCellContext[M] {
	return &TableCellContext[M]{
		ColumnContext: NewColumnContext(r, w, tableRequest),
		Model:         model,
		Value:         value,
	}
}
