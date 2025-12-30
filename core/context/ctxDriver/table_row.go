package ctxDriver

import "github.com/iridiumgo/iridium/core"

type TableRowContext[M core.Model] struct {
	ColumnContext
	Model *M
}
