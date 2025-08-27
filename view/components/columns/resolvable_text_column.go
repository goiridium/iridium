package columns

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/table/column"
	"github.com/asosick/iridium/core/util"
)

type ResolvableTextColumn[M any] struct {
	column.ResolvableColumn[M, string]
}

//func (tc *ResolvableTextColumn[M]) State(state any) *ResolvableTextColumn[M] {
//	util.SetFieldValue(&tc.ResolvableColumn.Cell.State, state)
//	return tc
//}

func NewTextColumn[M any](key string) *ResolvableTextColumn[M] {
	return &ResolvableTextColumn[M]{
		ResolvableColumn: *column.NewResolvableColumn[M, string](key),
	}
}

func (tc *ResolvableTextColumn[M]) Resolve(context *context.ColumnContext) column.Column {
	return &TextColumn{
		ConcreteColumn: tc.ResolvableColumn.Resolve(context),
	}
}

func (c *ResolvableTextColumn[M]) State(stateFunc func(ctx *context.TableCellContext[M, string]) string) *ResolvableTextColumn[M] {
	c.StateFn = stateFunc
	c.WrapStateFunction()
	return c
}

func (c *ResolvableTextColumn[M]) Sortable() *ResolvableTextColumn[M] {
	util.SetFieldValue(&c.SortableBool, true)
	return c
}

func (c *ResolvableTextColumn[M]) SortableFn(fn func(ctx *context.TableCellContext[M, string]) string) *ResolvableTextColumn[M] {
	util.SetFieldValue(&c.SortableBool, fn)
	return c
}

func (c *ResolvableTextColumn[M]) Searchable() *ResolvableTextColumn[M] {
	util.SetFieldValue(&c.SearchableBool, true)
	return c
}

func (c *ResolvableTextColumn[M]) SearchableFn(fn func(ctx *context.TableCellContext[M, bool]) bool) *ResolvableTextColumn[M] {
	util.SetFieldValue(&c.SearchableBool, fn)
	return c
}
