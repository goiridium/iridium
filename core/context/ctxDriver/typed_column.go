package ctxDriver

import "github.com/iridiumgo/iridium/core"

type TypedColumnContext[M core.Model] struct {
	ColumnContext
	Model *M
}
