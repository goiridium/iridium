package context

type TableRowContext[M any] struct {
	ColumnContext
	Model *M
}
