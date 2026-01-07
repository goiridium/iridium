package context

import "github.com/iridiumgo/iridium/core"

type TableBulkAction[T core.Model] struct {
	Context
	Models []T
}
