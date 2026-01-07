package ctxDriver

import "github.com/iridiumgo/iridium/core"

type TypedColumn[M core.Model] struct {
	Column
	Model *M
}
