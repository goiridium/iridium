package columns

import (
	"iridium/core/context"
	"iridium/core/table"
	"iridium/core/util"
)

type ResolvableTextColumn[M any, T any] struct {
	table.ResolvableColumn[M, T]
}

func (tc *ResolvableTextColumn[M, T]) Resolve(context *context.ColumnContext[M]) *TextColumn {
	return &TextColumn{
		ConcreteColumn: tc.ResolvableColumn.Resolve(context),
	}
}

func (tc *ResolvableTextColumn[M, T]) SetState(state any) *ResolvableTextColumn[M, T] {
	util.SetFieldValue(&tc.Cell.State, state)
	return tc
}
