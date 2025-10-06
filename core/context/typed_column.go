package context

type TypedColumnContext[M any] struct {
	ColumnContext
	Model M
}
