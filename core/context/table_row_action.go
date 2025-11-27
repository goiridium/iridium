package context

import "github.com/iridiumgo/iridium/core"

type TableRowActionContext[T core.Model] struct {
	Context
	//Model is your underlying model. Note: Can be null! Please check.
	Model *T
	// RowIndex is the index of the row in the table's data slice shown to the user
	RowIndex int
}
