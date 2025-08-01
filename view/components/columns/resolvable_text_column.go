package columns

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/util"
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
		ResolvableColumn: *table.NewResolvableColumn[M, string](key),
	}
}

func (tc *ResolvableTextColumn[M]) Resolve(context *context.ColumnContext) table.Column {
	return &TextColumn{
		ConcreteColumn: tc.ResolvableColumn.Resolve(context),
	}
}

func (c *ResolvableTextColumn[M]) SetState(stateFunc func(ctx *context.TableCellContext[M, string]) string) *ResolvableTextColumn[M] {
	c.StateFunc = stateFunc
	c.WrapStateFunction()
	return c
}

func (c *ResolvableTextColumn[M]) SetSortable(sortable any) *ResolvableTextColumn[M] {
	util.SetFieldValue(&c.Sortable, sortable)
	return c
}

func (c *ResolvableTextColumn[M]) SetSearchable(searchable any) *ResolvableTextColumn[M] {
	util.SetFieldValue(&c.Searchable, searchable)
	return c
}
