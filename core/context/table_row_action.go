package context

type TableRowActionContext[T any] struct {
	Context
	Model *T
}
