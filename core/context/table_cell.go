package context

type TableCellContext[M any, T any] struct {
	ColumnContext
	Model M
	Value T
}
