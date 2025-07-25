package context

type TableCellContext[M any] struct {
	ColumnContext
	Model M
	Value any
}
