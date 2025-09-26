package context

import (
	"github.com/iridiumgo/iridium/network/request"
	"net/http"
)

type TableCellContext[M any, T any] struct {
	ColumnContext
	Model M
	Value T
}

func NewTableCellContext[M any, T any](r *http.Request, w http.ResponseWriter, tableRequest request.TableRequest, model M, value T) *TableCellContext[M, T] {
	return &TableCellContext[M, T]{
		ColumnContext: *NewColumnContext(r, w, tableRequest),
		Model:         model,
		Value:         value,
	}
}
