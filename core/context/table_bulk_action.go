package context

import "github.com/iridiumgo/iridium/core"

type TableBulkActionContext[T core.Model] struct {
	Context
	Models []T
}
