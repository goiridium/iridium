package ctxDriver

import "github.com/goiridium/iridium/core"

type TypedColumn[M core.Model] struct {
	Column
	Model *M
}
