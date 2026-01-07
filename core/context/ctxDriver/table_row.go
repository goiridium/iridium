package ctxDriver

import "github.com/iridiumgo/iridium/core"

type TableRow[M core.Model] struct {
	Column
	Model *M
}
