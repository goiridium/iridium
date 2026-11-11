package ctxDriver

import "github.com/goiridium/iridium/core"

type TableRow[M core.Model] struct {
	Column
	Model *M
}
