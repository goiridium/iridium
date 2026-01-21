package ctxTable

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type TableBulkAction[T core.Model] struct {
	context.Context
	Models []T
}

func (a *TableBulkAction[T]) HasModels() bool {
	return a.Models != nil && len(a.Models) > 0
}

func (a *TableBulkAction[T]) GetModels() []T {
	return a.Models
}
