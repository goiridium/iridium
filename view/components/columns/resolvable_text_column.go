package columns

import (
	"iridium/core/context"
	"iridium/core/table"
)

type ResolvableTextColumn[M any] struct {
	table.ResolvableColumn[M, string]
}

//func (tc *ResolvableTextColumn[M]) SetState(state any) *ResolvableTextColumn[M] {
//	util.SetFieldValue(&tc.ResolvableColumn.Cell.State, state)
//	return tc
//}

func NewTextColumn[M any](key string) *ResolvableTextColumn[M] {
	return &ResolvableTextColumn[M]{
		ResolvableColumn: table.ResolvableColumn[M, string]{
			Key: key,
		},
	}
}

func (tc *ResolvableTextColumn[M]) Resolve(context *context.ColumnContext) table.Column {
	return &TextColumn{
		ConcreteColumn: tc.ResolvableColumn.Resolve(context),
	}
}

func (c *ResolvableTextColumn[M]) SetState(stateFunc func(ctx *context.TableCellContext[M, string]) string) *ResolvableTextColumn[M] {
	// Store the user's typed callback in the private field
	c.StateFunc = stateFunc
	return c // Return self for method chaining
}
